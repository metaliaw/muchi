"""Herramientas MCP para buscar y leer Ofertas de MUCHI."""
from __future__ import annotations

import asyncio
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
import os
import time
from typing import Any, Literal
from uuid import uuid4

from mcp.server.mcpserver import Context, MCPServer
from mcp.server.transport_security import TransportSecuritySettings
from mcp.types import ToolAnnotations

from muchi.mtg import cast as muchi_cast
from muchi.mtg import decklist
from muchi.mtg.models import Order
from muchi.mtg.search import SearchState, is_valid_resource_id
from muchi.mtg.settings import load_rate_settings
from server import mcp_offers, presenter
from server.spike_arrest import default_spike_arrest

MAX_CARDS = 100
MAX_QUANTITY = 99
MAX_SEARCH_LENGTH = 20_000
MAX_WAIT_SECONDS = 30
DEFAULT_WAIT_SECONDS = 15
POLL_INTERVAL_SECONDS = 1.5
MATCH_EXACT = "exact"
KIND_SINGLE = "single"
PRICE_ASC = mcp_offers.PRICE_ASC
VERIFY_STOCK = os.getenv("MUCHI_VERIFY_STOCK", "0").strip() in {
    "1", "true", "si", "yes",
}

MCP_HOSTS = [
    "muchitcg.cl", "muchitcg.cl:*",
    "www.muchitcg.cl", "www.muchitcg.cl:*",
    "muchi-507614.web.app", "muchi-507614.firebaseapp.com",
    # Firebase Hosting reescribe la Petición y Cloud Run recibe su Host de Servicio.
    "muchi-web-c2ce6c7oga-rj.a.run.app",
    "muchi-web-c2ce6c7oga-rj.a.run.app:*",
    "localhost:*", "127.0.0.1:*",
]
MCP_ORIGINS = [
    "https://muchitcg.cl", "https://www.muchitcg.cl",
    "https://muchi-507614.web.app", "https://muchi-507614.firebaseapp.com",
    "http://localhost:8000", "http://127.0.0.1:8000",
]

mcp = MCPServer("MUCHI")


def render_search_state(state: SearchState) -> dict[str, Any]:
    """Devuelve el avance en una Forma útil para un Agente."""
    return {
        "id": state.id,
        "status": state.status,
        "total": state.total,
        "processed": state.processed,
        "found": state.found,
        "errors": state.errors,
        "current_card": state.current_card,
        "done": state.done,
        "game": state.game,
    }


def validate_decklist(text: str, kind: str) -> list[Order]:
    """Interpreta la Lista y aplica los mismos Topes que el Sitio."""
    if not text.strip() or len(text) > MAX_SEARCH_LENGTH:
        raise ValueError(f"La Lista debe tener entre 1 y {MAX_SEARCH_LENGTH} caracteres.")
    orders, ignored = decklist.parse_decklist(text, sealed=kind == "sealed")
    if ignored:
        raise ValueError("Revisa las líneas ignoradas: " + ", ".join(ignored))
    if not 1 <= len(orders) <= MAX_CARDS:
        raise ValueError(f"La Lista debe tener entre 1 y {MAX_CARDS} entradas.")
    if any(not 1 <= order.quantity <= MAX_QUANTITY for order in orders):
        raise ValueError(f"Cada cantidad debe estar entre 1 y {MAX_QUANTITY}.")
    return orders


def create_search(text: str, game: str, match: str, kind: str) -> SearchState:
    """Crea una Búsqueda persistida en la API de MUCHI."""
    if not 1 <= len(game) <= 50:
        raise ValueError("El juego debe tener entre 1 y 50 caracteres.")
    orders = validate_decklist(text, kind)
    return muchi_cast.build_cast().searches.create_search(
        orders=orders,
        verify_stock=VERIFY_STOCK,
        key=uuid4().hex,
        game=game,
        match=match,
        kind=kind,
    )


def validate_wait_seconds(wait_seconds: int) -> None:
    """Acota la espera cooperativa para evitar timeouts en clientes MCP y Cloud Run."""
    if (
        isinstance(wait_seconds, bool)
        or not isinstance(wait_seconds, int)
        or not 0 <= wait_seconds <= MAX_WAIT_SECONDS
    ):
        raise ValueError(f"La espera debe estar entre 0 y {MAX_WAIT_SECONDS} segundos.")


async def wait_until_done(
    searches,
    search_id: str,
    wait_seconds: int,
    ctx: Context | None = None,
    initial_state: SearchState | None = None,
) -> SearchState:
    """Espera de forma acotada hasta que termine la Búsqueda o venza el plazo."""
    state = (
        initial_state
        if initial_state is not None
        else await asyncio.to_thread(searches.read_search, search_id)
    )
    if state.done or wait_seconds <= 0:
        return state

    deadline = time.monotonic() + wait_seconds
    last_progress = -1
    while not state.done:
        if ctx is not None and state.processed != last_progress:
            last_progress = state.processed
            message = state.current_card or state.status
            await ctx.report_progress(state.processed, state.total or None, message)
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            break
        await asyncio.sleep(min(POLL_INTERVAL_SECONDS, remaining))
        state = await asyncio.to_thread(searches.read_search, search_id)

    if ctx is not None and state.processed != last_progress:
        message = state.current_card or state.status
        await ctx.report_progress(state.processed, state.total or None, message)
    return state


def read_search_page(
    search_id: str,
    after: int,
    match: str,
    state: SearchState | None = None,
    searches=None,
) -> dict[str, Any]:
    """Lee el Estado y una Página de Ofertas de la Búsqueda."""
    searches = searches or muchi_cast.build_cast().searches
    resolved_state = state if state is not None else searches.read_search(search_id)
    page = searches.read_results(search_id, after)
    results = presenter.build_results(
        page.items,
        load_rate_settings().muchi_dolar,
        verified=VERIFY_STOCK,
        match=match,
    )
    return {
        "state": render_search_state(resolved_state),
        **results,
        "cursor": page.cursor,
        "has_more": page.has_more,
    }


@mcp.tool(annotations=ToolAnnotations(open_world_hint=True))
async def search_cards(
    decklist: str,
    game: str = "magic",
    match: Literal["exact", "includes"] = MATCH_EXACT,
    kind: Literal["single", "sealed"] = KIND_SINGLE,
    wait_seconds: int = 0,
    ctx: Context | None = None,
) -> dict[str, Any]:
    """Inicia una Búsqueda de Cartas o Productos Sellados en MUCHI.

    Args:
        decklist: Lista con Cantidades opcionales, una Entrada por Línea.
        game: Clave de un Juego que soporta MUCHI API.
        match: Modo exacto o inclusivo para hacer coincidir los Nombres.
        kind: Si se buscan Cartas sueltas o Productos Sellados.
        wait_seconds: Segundos máximos (0-30) para esperar avance antes de responder.
    """
    validate_wait_seconds(wait_seconds)
    default_spike_arrest.require_search_quota()
    state = await asyncio.to_thread(create_search, decklist, game, match, kind)
    if wait_seconds > 0 and not state.done:
        searches = await asyncio.to_thread(lambda: muchi_cast.build_cast().searches)
        state = await wait_until_done(
            searches, state.id, wait_seconds, ctx=ctx, initial_state=state
        )
    return {"search_id": state.id, "state": render_search_state(state)}


@mcp.tool(annotations=ToolAnnotations(read_only_hint=True, open_world_hint=True))
async def get_search_results(
    search_id: str,
    after: int = 0,
    match: Literal["exact", "includes"] = MATCH_EXACT,
    sort_by: Literal["price_asc", "price_desc", "dollar_asc", "dollar_desc"] = PRICE_ASC,
    comparable_only: bool = False,
    max_store_dollar: int | None = None,
    in_stock: bool = False,
    compact: bool = True,
    limit: int = mcp_offers.DEFAULT_LIMIT,
    wait_seconds: int = DEFAULT_WAIT_SECONDS,
    ctx: Context | None = None,
) -> dict[str, Any]:
    """Lee el Estado y una Página de Entradas; espera de forma acotada si sigue en curso.

    Cada Oferta de Magic en CLP puede traer el dólar de la tienda: `ck_usd` es el precio de
    Card Kingdom para la misma impresión y acabado, y `store_dollar` los pesos que la tienda
    cobra por cada dólar de Card Kingdom. `store_dollar_level` lo compara con el MUCHI Dólar.
    Card Kingdom publica la copia NM en inglés: si `store_dollar_caveat` no es nulo, la copia
    es más jugada o no está en inglés y el dólar real de la tienda es mayor.

    Args:
        search_id: Identificador devuelto por `search_cards`.
        after: Cursor de la Página anterior, o cero para empezar.
        match: El mismo Modo enviado al crear la Búsqueda.
        sort_by: Orden de las Ofertas de cada Tipo de Carta: por precio CLP (`price_*`) o por
            dólar de tienda (`dollar_*`; `dollar_asc` pone primero la que más se acerca al
            precio de Card Kingdom). Las que no tienen dato quedan al final.
        comparable_only: Solo Ofertas con dólar de tienda que comparan la misma copia que
            Card Kingdom (sin salvedad).
        max_store_dollar: Solo Ofertas con dólar de tienda igual o menor a este valor.
        in_stock: Solo Ofertas con stock disponible.
        compact: Filas con lo necesario para decidir una compra. Con `false` llegan completas.
        limit: Máximo de Ofertas por Tipo de Carta (1-200). `summary.truncated` avisa si
            quedaron más; sube `limit` o filtra para verlas.
        wait_seconds: Segundos máximos (0-30) para esperar avance antes de devolver estado parcial.
    """
    if not is_valid_resource_id(search_id):
        raise ValueError("El identificador de búsqueda no es válido.")
    if after < 0:
        raise ValueError("El cursor debe ser cero o mayor.")
    validate_wait_seconds(wait_seconds)
    mcp_offers.validate_shaping(limit, max_store_dollar)
    searches = await asyncio.to_thread(lambda: muchi_cast.build_cast().searches)
    state = await wait_until_done(searches, search_id, wait_seconds, ctx=ctx)
    page = await asyncio.to_thread(
        read_search_page, search_id, after, match, state=state, searches=searches
    )
    return mcp_offers.shape_results(
        page, sort_by=sort_by, compact=compact, limit=limit, comparable_only=comparable_only,
        max_store_dollar=max_store_dollar, only_in_stock=in_stock)


mcp_app = mcp.streamable_http_app(
    streamable_http_path="/",
    stateless_http=True,
    json_response=False,
    transport_security=TransportSecuritySettings(
        allowed_hosts=MCP_HOSTS,
        allowed_origins=MCP_ORIGINS,
    ),
)


@asynccontextmanager
async def mcp_lifespan(_app) -> AsyncIterator[None]:
    """Mantiene disponible el Administrador de Sesiones MCP."""
    async with mcp.session_manager.run():
        yield
