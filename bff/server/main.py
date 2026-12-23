"""API interna del Front: el Navegador habla con esto, nunca con la API de Muchi.

El Código de Seguridad de la API vive solo acá. Un Front que lo llevara en el
Navegador lo estaría publicando, así que el BFF conserva el Token, valida el
Pedido con el mismo Dominio de siempre y devuelve JSON ya presentado.
"""
from __future__ import annotations

from dataclasses import replace
import os
from pathlib import Path
import re
from typing import Annotated, Literal

from dotenv import load_dotenv
from fastapi import Depends, FastAPI, HTTPException, Path as ApiPath, Query
from fastapi.responses import (FileResponse, HTMLResponse, JSONResponse,
                               PlainTextResponse, Response)
from fastapi.staticfiles import StaticFiles
from pydantic import BaseModel, ConfigDict, Field

load_dotenv()

from muchi.api.settings import load_api_settings
from muchi.mtg import cast as muchi_cast
from muchi.mtg import decklist, phrases
from muchi.mtg.ports import (QueryFailed, SearchExpired, SearchInvalid,
                             SearchRateLimited, SearchRejected)
from muchi.mtg.search import StockCheck, is_valid_resource_id
from muchi.mtg.settings import load_offer_settings, load_rate_settings
from muchi.paths import REPO
from muchi import words
from muchi.words import say

from server import links, presenter
from server.mcp import mcp_app, mcp_lifespan
from server.spike_arrest import SpikeArrestMiddleware

# La Re-verificación pega una segunda Vez por Oferta: nace Apagada, y
# MUCHI_VERIFY_STOCK=1 la Enciende el Día que la Certeza pese más que la Carga.
VERIFY_STOCK = os.getenv("MUCHI_VERIFY_STOCK", "0").strip() in {"1", "true", "si", "yes"}
# El Carrito Reparte una Lista entre Tiendas, pero todavía no Compra. Se Muestra
# igual —Comparar ya Sirve por sí solo—, con un Aviso encima que Dice en qué
# anda. MUCHI_CART_READY=1 Retira ese Aviso el Día que la Compra esté: Apagar
# una Frase no Debería Costar un Deploy de la Interfaz.
CART_READY = os.getenv("MUCHI_CART_READY", "0").strip() in {"1", "true", "si", "yes"}
WEB_DIST = REPO / "frontend" / "dist"
# El Identificador de Google en ads.txt: el mismo para toda Publicación, parte
# del Formato de la Línea y no un Valor de este Despliegue.
ADSENSE_AUTHORITY = "f08c47fec0942fa0"


def read_adsense_client() -> str:
    """Quién Publica. Sin Variable no hay Publicidad, ni acá ni en el Front."""
    return os.getenv("MUCHI_ADSENSE_CLIENT", "").strip()


# El Cliente de AdSense Entra al Servir, no al Compilar: un Despliegue con otra
# Publicación Cambia su Variable y no Recompila el Front. La Etiqueta va en el
# HTML crudo porque quien Verifica la Cuenta Lee eso, no lo que Vue Monta.
ADSENSE_HEAD = (
    '<meta name="google-adsense-account" content="{client}" />'
    '<script async crossorigin="anonymous" '
    'src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js'
    '?client={client}"></script>'
)


def write_index(page: str, client: str) -> str:
    """Sin Cliente, la Página Sale tal cual: ni Etiqueta ni Script."""
    if not re.fullmatch(r"ca-pub-\d+", client):
        return page
    return page.replace("</head>", ADSENSE_HEAD.format(client=client) + "</head>", 1)


IS_PRODUCTION = os.getenv("MUCHI_ENV", "").strip() == "production"
app = FastAPI(
    title="Muchi Front",
    docs_url=None if IS_PRODUCTION else "/api/docs",
    openapi_url=None if IS_PRODUCTION else "/api/openapi.json",
    lifespan=mcp_lifespan,
)
app.mount("/mcp", mcp_app, name="mcp")


class SecurityHeaders:
    """Añade cabeceras defensivas a HTML y JSON sin BaseHTTPMiddleware."""

    def __init__(self, inner):
        self.inner = inner

    async def __call__(self, scope, receive, send):
        if scope["type"] != "http":
            return await self.inner(scope, receive, send)
        path = scope.get("path", "")

        async def send_with_headers(message):
            if message["type"] == "http.response.start":
                headers = list(message.get("headers", []))
                names = {name.lower() for name, _ in headers}
                defaults = [
                    (b"x-content-type-options", b"nosniff"),
                    (b"x-frame-options", b"DENY"),
                    (b"referrer-policy", b"no-referrer"),
                ]
                if path.startswith("/api/"):
                    defaults.append((b"cache-control", b"no-store"))
                for name, value in defaults:
                    if name not in names:
                        headers.append((name, value))
                message = {**message, "headers": headers}
            await send(message)

        await self.inner(scope, receive, send_with_headers)


def require_resource_id(value: str) -> str:
    """Valida identificadores en ruta antes de consultar la API."""
    if not is_valid_resource_id(value):
        raise HTTPException(400, "Invalid identifier")
    return value


def read_search_id(search_id: str = ApiPath(...)) -> str:
    return require_resource_id(search_id)


def read_order_id(order_id: str = ApiPath(...)) -> str:
    return require_resource_id(order_id)


SearchID = Annotated[str, Depends(read_search_id)]
OrderID = Annotated[str, Depends(read_order_id)]


class SpeakLocale:
    """Lee el idioma del pedido una vez; todo lo que responde lo hereda.

    Es ASGI puro y no un `BaseHTTPMiddleware`: la variable de contexto se fija
    en la misma tarea que atiende el pedido, y de ahí pasa al hilo del handler.
    """

    def __init__(self, inner):
        self.inner = inner

    async def __call__(self, scope, receive, send):
        if scope["type"] != "http":
            return await self.inner(scope, receive, send)
        header = dict(scope["headers"]).get(b"accept-language", b"").decode("latin-1")
        token = words.set_locale(words.read_locale(header))
        try:
            await self.inner(scope, receive, send)
        finally:
            words.reset_locale(token)


class McpWithoutSlash:
    """Atiende `/mcp` igual que `/mcp/`, sin redirigir.

    El Mount solo reconoce `/mcp/`, y la Ruta comodín de la Página cae en un 405
    para un POST a `/mcp`. Los Clientes MCP configuran la URL sin la Barra final
    y muchos no siguen un 307 en un POST, así que se reescribe la Ruta aquí.
    """

    def __init__(self, inner):
        self.inner = inner

    async def __call__(self, scope, receive, send):
        if scope["type"] == "http" and scope.get("path") == "/mcp":
            scope = {**scope, "path": "/mcp/", "raw_path": b"/mcp/"}
        await self.inner(scope, receive, send)


app.add_middleware(SpeakLocale)
app.add_middleware(SpikeArrestMiddleware)
app.add_middleware(SecurityHeaders)
app.add_middleware(McpWithoutSlash)


class SearchRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")
    text: str = Field(min_length=1, max_length=20000)
    game: str = Field("magic", min_length=1, max_length=50)
    # `includes` Ensancha la Búsqueda a los Derivados del Nombre. Vale para una
    # Carta, no para una Lista: el Front manda solo la primera Línea.
    match: Literal["exact", "includes"] = "exact"
    # `sealed` Cambia el Catálogo, no el Modo: se Buscan Cajas sin Abrir en vez
    # de Cartas sueltas. La API lo Trata como una Opción de la Búsqueda entera.
    kind: Literal["single", "sealed"] = "single"
    # La Clave de Idempotencia la elige el Front: reintentar un Envío que no
    # supo su Suerte no debe crear una segunda Búsqueda.
    key: str = Field(min_length=8, max_length=100)


class CancelRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")
    key: str = Field(min_length=8, max_length=100)


def build_muchi():
    return muchi_cast.build_cast()


@app.exception_handler(SearchRateLimited)
def handle_rate_limited(request, error: SearchRateLimited):
    return JSONResponse(
        {"detail": str(error), "retriable": True},
        status_code=429,
        headers={"Retry-After": str(error.retry_after)},
    )


@app.exception_handler(SearchInvalid)
def handle_invalid(request, error: SearchInvalid):
    return JSONResponse({"detail": str(error), "retriable": False}, status_code=400)


@app.exception_handler(SearchRejected)
def handle_rejected(request, error: SearchRejected):
    return JSONResponse({"detail": str(error), "retriable": False}, status_code=409)


@app.exception_handler(SearchExpired)
def handle_expired_search(request, error: SearchExpired):
    return JSONResponse({"code": "search_expired", "detail": str(error),
                         "retriable": False}, status_code=410)


@app.exception_handler(QueryFailed)
def handle_failed(request, error: QueryFailed):
    return JSONResponse({"detail": str(error), "retriable": True}, status_code=502)


@app.get("/api/health")
def read_health() -> dict:
    return {"status": "ok"}


# Un Mazo de Commander tiene cien Cartas, y de ahí salen los dos Topes: 99
# copias más el Comandante. Cien Entradas cubren el Mazo entero y sobran,
# porque las Tierras básicas se repiten en una sola Línea.
#
# No se configuran: son la Forma del Formato, no una Preferencia. El Front los
# lee de /api/config, así que el Número sigue viviendo en un solo lugar.
MAX_CARDS = 100
MAX_QUANTITY = 99

# Muchi entero vive en este Repositorio: la Interfaz, el BFF y la API.
# El Front abre la Dirección del Proyecto desde esta Configuración.
REPOSITORY_URL = "https://github.com/metaliaw/muchi"


@app.get("/api/config")
def read_config() -> dict:
    """Lo que el Front necesita saber al arrancar. Nunca incluye el Token."""
    settings = load_api_settings()
    return {
        "poll_seconds": settings.poll_seconds,
        "muchi_dolar": load_rate_settings().muchi_dolar,
        "environment": os.getenv("MUCHI_ENV", ""),
        "limits": {"max_cards": MAX_CARDS, "max_quantity": MAX_QUANTITY},
        # Cuánto Vale un Stock ya confirmado. El Front lo Guarda con su Hora y
        # lo Descarta solo; el Tope lo Dice el Servidor, como todos los demás.
        "stock_fresh_seconds": load_offer_settings().stock_fresh_seconds,
        # Cuántas Tiendas Consulta el Navegador por Carta. El Tope lo Dice el
        # Servidor aunque las Visitas no Salgan de acá.
        "browser_check_limit": load_offer_settings().browser_check_limit,
        "donation_url": os.getenv("MUCHI_DONATION_URL", ""),
        "sponsor_name": os.getenv("MUCHI_SPONSOR_NAME", ""),
        "sponsor_text": os.getenv("MUCHI_SPONSOR_TEXT", ""),
        "sponsor_url": os.getenv("MUCHI_SPONSOR_URL", ""),
        "adsense_client": read_adsense_client(),
        "adsense_slot": os.getenv("MUCHI_ADSENSE_SLOT", ""),
        "cart_ready": CART_READY,
        "repository_url": REPOSITORY_URL,
        "socials": links.read_socials(),
    }


@app.get("/ads.txt", response_class=PlainTextResponse)
def read_ads_txt() -> str:
    """Declara a Google como Vendedor autorizado cuando AdSense está activo."""
    client = read_adsense_client()
    if not client.startswith("ca-pub-"):
        raise HTTPException(404, say("error.adsense_missing"))
    return f"google.com, {client.removeprefix('ca-')}, DIRECT, {ADSENSE_AUTHORITY}\n"


@app.get("/api/muchi")
def read_muchi() -> dict:
    """Las Frases del Gato: el Front las dice, el Servidor las conserva."""
    book = phrases.read_phrases(phrases.path_for(words.current_locale()))
    def rows(items):
        return [{"text": phrase.text, "state": phrase.state} for phrase in items]
    return {
        "every": book.every,
        "phrases": rows(book.phrases),
        "greetings": rows(book.greetings),
        "dark": rows(book.dark),
        "light": rows(book.light),
        "nerd": rows(book.nerd),
        "libre": rows(book.libre),
        "bargain": rows(book.bargain),
        "expired": rows(book.expired),
        "fault": {family: rows(said) for family, said in book.fault.items()},
        "help": [{"title": title, "detail": detail} for title, detail in book.help_topics],
    }


@app.post("/api/decklist")
def read_decklist(request: SearchRequest) -> dict:
    """Muestra cómo quedó leída la Lista antes de gastar una Búsqueda."""
    orders, ignored = decklist.parse_decklist(request.text,
                                              sealed=request.kind == "sealed")
    return {
        "orders": [{"name": order.name, "quantity": order.quantity} for order in orders],
        "ignored": list(ignored),
    }


@app.get("/api/supported-games")
def read_supported_games(kind: Literal["", "single", "sealed"] = "") -> dict:
    """Los Juegos disponibles los nombra la API, no el Front.

    Cada uno Dice si se Puede pedir en Cartas sueltas, en Sellado o en ambas.
    Nadie lo Declara por Juego: lo Declara cada Tienda y el Juego lo Hereda.
    Los que Declaran Idiomas los Traen, con su Etiqueta y su Ejemplo: quien
    los Lee la API, y el Front solo Anuncia lo que ella Dice.
    """
    return {"games": build_muchi().searches.read_supported_games(kind)}


@app.get("/api/card/metadata")
def read_card_metadata(game: str = Query(min_length=1, max_length=50),
                       name: str = Query(min_length=1, max_length=200),
                       language: str = Query("", max_length=20),
                       edition: str = Query("", max_length=50),
                       foil: bool = Query(False)) -> dict:
    """La Metadata visual viene del Catálogo que corresponde al Juego."""
    metadata = build_muchi().searches.read_card_metadata(game, name, language, edition, foil)
    if metadata is None:
        raise HTTPException(404, say("error.card_missing", name=name))
    return metadata


@app.get("/api/card/autocomplete")
def autocomplete_cards(game: str = Query(min_length=1, max_length=50),
                       name: str = Query(min_length=1, max_length=200),
                       language: str = Query("", max_length=20)) -> dict:
    """Los Nombres sugeridos vienen del Catálogo del Juego seleccionado."""
    return {"suggestions": build_muchi().searches.autocomplete_cards(game, name, language)}


@app.get("/api/card")
def read_card(name: str = Query(min_length=1, max_length=200),
              game: str = Query("magic", min_length=1, max_length=50),
              language: str = Query("", max_length=20)) -> dict:
    """El Nombre Canónico: el Front escribe en su Idioma, la API lo Traduce."""
    canonical = build_muchi().searches.resolve_card_name(game, name, language)
    if canonical is None:
        # El Fracaso se Nombra sin Voz: la Frase que Muchi Dice al no encontrar
        # una Carta la Elige el Front con el Catálogo que ya Tiene.
        raise HTTPException(404, say("error.card_missing", name=name))
    return {"name": name, "canonical_name": canonical, "language": language}


@app.post("/api/searches")
def create_search(request: SearchRequest) -> dict:
    orders, ignored = decklist.parse_decklist(request.text,
                                              sealed=request.kind == "sealed")
    if ignored:
        raise HTTPException(422, {"detail": say("error.lines", lines=", ".join(ignored)),
                                  "ignored": list(ignored)})
    if not 1 <= len(orders) <= MAX_CARDS or any(
            not 1 <= order.quantity <= MAX_QUANTITY for order in orders):
        raise HTTPException(422, {"detail": say("error.limits", cards=MAX_CARDS,
                                                 quantity=MAX_QUANTITY)})
    state = build_muchi().searches.create_search(
        orders=orders, verify_stock=VERIFY_STOCK,
        key=request.key, game=request.game, match=request.match,
        kind=request.kind,
    )
    return {
        "state": presenter.build_state(state),
        "label": ", ".join(order.name for order in orders),
        "items": [{"name": order.name, "quantity": order.quantity,
                   "position": position, "sequence": 0,
                   "status": "queued", "offers": 0}
                  for position, order in enumerate(orders)],
    }


@app.get("/api/searches/{search_id}")
def read_search(search_id: SearchID, after: int = Query(0, ge=0),
                match: Literal["exact", "includes"] = "exact") -> dict:
    """Estado y Ofertas en una sola Consulta: el Front pregunta una vez por Ciclo.

    `match` no Cambia lo que la API Devuelve; Cambia cómo se Agrupa. La API no
    Recuerda el Modo en el Estado, así que el Front lo Repite en cada Ciclo.
    """
    searches = build_muchi().searches
    state = searches.read_search(search_id)
    page = searches.read_results(search_id, after)
    results = presenter.build_results(page.items, load_rate_settings().muchi_dolar,
                                      verified=VERIFY_STOCK, match=match)
    return {"state": presenter.build_state(state), **results,
            "cursor": page.cursor, "has_more": page.has_more}


class BrowserCheck(BaseModel):
    """Lo que el Navegador de quien Compra vio en la Tienda, Oferta por Oferta."""
    model_config = ConfigDict(extra="forbid")
    offer_id: str = Field(min_length=1, max_length=200)
    available: bool


class StockRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")
    # Una Lista larga no Confirma más: lo que no está en el Plan se Descarta
    # igual, y el Tope Evita un Cuerpo que crezca sin Razón.
    checks: list[BrowserCheck] = Field(default_factory=list, max_length=500)
    # A quien Preguntamos nosotros, cuando la Pregunta es por unas pocas
    # Ofertas y no por la Lista entera. Vacio Significa el Plan de siempre.
    asking: list[str] = Field(default_factory=list, max_length=50)


def answer_stock(search_id: str, match: str, known: dict[str, StockCheck],
                 ask: bool = True, only: tuple[str, ...] = ()) -> dict:
    """Comprueba la más barata de cada Carta y Corona la primera que sí Tiene.

    Pregunta por Rondas: la primera Candidata de cada Tipo de Carta viaja en
    una sola Consulta, y solo los Tipos cuya Candidata no Tenía pasan a la
    siguiente. Así el Costo crece con la Mala Suerte, no con el Largo de la
    Lista, y `stock_check_limit` le pone Techo.

    Lo que el Navegador ya Averiguó entra como Sabido: esas Ofertas no se le
    Preguntan a nadie. Una Tienda que Contestó al Comprador no necesita
    Contestarnos también a nosotros.

    `only` Recorta el Plan a unas Ofertas nombradas. Es el Toque suelto sobre
    una Tienda que el Navegador no Alcanza —un Catálogo que no Sirve JSON, una
    Tienda leída de Listas—: se Pregunta por esa y por nadie más, para que un
    Toque no Desate la Ronda entera.
    """
    searches = build_muchi().searches
    items = read_all_results(searches, search_id)
    limit = load_offer_settings().stock_check_limit
    # Dos Listas, no una. `ranking` es quién Compite por la Corona: todas las
    # Ofertas en pie, de la barata a la cara. `plan` es a quién le Preguntamos
    # nosotros, y ahí sí Manda el Tope, porque cada una es una Visita nuestra.
    ranking = presenter.rank_stock_candidates(items, load_rate_settings().muchi_dolar,
                                              match=match)
    plan = {card_type: candidates[:limit] for card_type, candidates in ranking.items()}
    if only:
        plan = {card_type: [offer_id for offer_id in candidates if offer_id in only]
                for card_type, candidates in ranking.items()}
    competing = {offer_id for candidates in ranking.values() for offer_id in candidates}
    # Una Oferta que no Compite no Corona ni Descorona nada: el Navegador
    # Informa sobre esta Búsqueda, no sobre el Catálogo entero. Pero sí Vale
    # aunque esté en el Puesto nueve: Confirmarla no nos Costó una Visita.
    checks: dict[str, StockCheck] = {offer_id: check for offer_id, check in known.items()
                                     if offer_id in competing}

    def waiting() -> dict[str, list[str]]:
        """Los Tipos sin un Sí barato todavía, y a quién les Queda por preguntar.

        Un Sí puede Venir de cualquier Puesto —el Navegador Llega a Tiendas que
        el Plan no Alcanza—, pero no Cierra la Búsqueda por sí solo: si Quedan
        Dudas más baratas sin preguntar, Vale la Pena preguntarlas, porque una
        de ellas Confirmada Recomienda mejor. La Pregunta sale solo hacia el
        Plan: lo de más allá del Tope no nos Cuesta una Visita ni la Pide.
        """
        pending: dict[str, list[str]] = {}
        for card_type, candidates in ranking.items():
            said_yes = next((turn for turn, offer_id in enumerate(candidates)
                             if offer_id in checks and checks[offer_id].confirmed), None)
            cheaper = candidates if said_yes is None else candidates[:said_yes]
            asking = [offer_id for offer_id in cheaper
                      if offer_id in plan[card_type] and offer_id not in checks]
            if asking:
                pending[card_type] = asking
        return pending

    pending = waiting() if ask else {}
    for _ in range(limit):
        asking = {card_type: candidates[0] for card_type, candidates in pending.items()
                  if candidates}
        if not asking:
            break
        for check in searches.check_stock(search_id, tuple(asking.values())):
            checks[check.offer_id] = check
        # Una Duda no Cierra la Ronda: se sigue preguntando por si alguna
        # Tienda Confirma, y la Duda barata espera su turno como Reserva.
        pending = waiting()
    offers = {offer.offer_id: offer for item in items for offer in item.offers
              if offer.offer_id}
    return presenter.build_stock_answer(offers, ranking, checks,
                                        load_rate_settings().muchi_dolar)


@app.get("/api/searches/{search_id}/stock")
def check_stock(search_id: SearchID,
                match: Literal["exact", "includes"] = "exact") -> dict:
    """Comprueba el Stock preguntando solo el Servicio."""
    return answer_stock(search_id, match, {})


@app.post("/api/searches/{search_id}/stock")
def check_stock_with_browser(search_id: SearchID, request: StockRequest,
                             match: Literal["exact", "includes"] = "exact",
                             ask: bool = Query(True)) -> dict:
    """Comprueba el Stock con lo que el Navegador ya Confirmó por su cuenta.

    Una Tienda Shopify Sirve su Catálogo con CORS abierto: el Navegador lo Lee
    directo y Manda acá el Resultado. La Corona se Decide igual de este Lado —
    el Front Averigua, no Recomienda.
    """
    known = {row.offer_id: StockCheck(
        offer_id=row.offer_id,
        stock_status="available" if row.available else "unavailable",
    ) for row in request.checks}
    return answer_stock(search_id, match, known, ask=ask or bool(request.asking),
                        only=tuple(request.asking))


@app.post("/api/searches/{search_id}/cancel")
def cancel_search(search_id: SearchID, request: CancelRequest) -> dict:
    state = build_muchi().searches.cancel_search(search_id, request.key)
    return {"state": presenter.build_state(state)}


class OfferPick(BaseModel):
    """Cuantas Copias se Compran en esta Oferta."""
    model_config = ConfigDict(extra="forbid")
    offer_id: str = Field(min_length=1, max_length=200)
    units: int = Field(ge=0, le=999)


class CartRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")
    picks: list[OfferPick] = Field(default_factory=list, max_length=2000)


@app.get("/api/searches/{search_id}/cart")
def read_cart(search_id: SearchID, shipping: int = Query(4000, ge=0, le=1_000_000),
              match: Literal["exact", "includes"] = "exact") -> dict:
    """El Carrito con lo que cada Tienda Declara, que casi siempre es nada."""
    searches = build_muchi().searches
    items = read_all_results(searches, search_id)
    return presenter.build_cart(items, shipping, load_rate_settings().muchi_dolar,
                                match=match)


def refresh_cart_offers(searches, items, picks):
    """Refresca las Ofertas elegidas y conserva las que ya no pudo resolver."""
    selected = {pick.offer_id for pick in picks if pick.units > 0}
    refreshed = {}
    stale = []
    for offer_id in selected:
        offer = searches.read_offer(offer_id)
        if offer is None:
            stale.append(offer_id)
        else:
            refreshed[offer_id] = offer
    items = tuple(replace(item, offers=tuple(
        refreshed.get(offer.offer_id, offer) for offer in item.offers
    )) for item in items)
    return items, sorted(stale)


@app.post("/api/searches/{search_id}/cart")
def read_chosen_cart(search_id: SearchID, request: CartRequest,
                     shipping: int = Query(4000, ge=0, le=1_000_000),
                     match: Literal["exact", "includes"] = "exact") -> dict:
    """El Carrito que Armó quien Compra, Oferta por Oferta.

    El `GET` Devuelve la Recomendación —el Reparto que Muchi Haría— y con ella
    se Llenan los Selectores. Desde ahí Manda la Persona: esto Suma lo Elegido
    y Cuenta los Envíos, sin Volver a Optimizar por encima de su Decisión.
    """
    searches = build_muchi().searches
    items = read_all_results(searches, search_id)
    items, stale = refresh_cart_offers(searches, items, request.picks)
    plan = presenter.build_cart(items, shipping, load_rate_settings().muchi_dolar,
                                match=match,
                                picks={row.offer_id: row.units for row in request.picks})
    plan["stale_offers"] = stale
    return plan


class LinkLine(BaseModel):
    model_config = ConfigDict(extra="forbid")
    offer_id: str = Field(min_length=1, max_length=200)
    quantity: int = Field(ge=1, le=99)


class LinkRequest(BaseModel):
    """Las Líneas de una sola Tienda que la Persona va a Comprar allá."""
    model_config = ConfigDict(extra="forbid")
    items: list[LinkLine] = Field(min_length=1, max_length=50)
    key: str = Field(min_length=8, max_length=100)


class ReportRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")
    store_order: str = Field(min_length=1, max_length=64)


def present_store_order(order) -> dict:
    return {"order_id": order.order_id, "status": order.status, "store": order.store,
            "domain": order.domain, "url": order.url, "store_order": order.store_order}


@app.post("/api/searches/{search_id}/orders/links")
def link_store_order(search_id: SearchID, request: LinkRequest) -> dict:
    """Anota la Salida hacia el Carrito de una Tienda y Devuelve su Enlace.

    Muchi no Puede Comprar en la Mayoría de las Tiendas: la Persona Compra
    allá. Lo que Sí Puede es Recordar a dónde Fue, para que Vuelva y Cuente
    qué Pasó sin Rearmar nada.
    """
    order = build_muchi().searches.link_order(
        search_id, tuple((row.offer_id, row.quantity) for row in request.items), request.key)
    return present_store_order(order)


@app.post("/api/searches/{search_id}/orders/{order_id}/report")
def report_store_order(search_id: SearchID, order_id: OrderID, request: ReportRequest) -> dict:
    """El Número que la Tienda le Mostró a la Persona. Es su Palabra, no una Prueba."""
    order = build_muchi().searches.report_order(search_id, order_id, request.store_order.strip())
    return present_store_order(order)


def read_all_results(searches, search_id: str):
    items = []
    cursor = 0
    while True:
        page = searches.read_results(search_id, cursor)
        items.extend(page.items)
        if not page.has_more:
            return tuple(items)
        if page.cursor <= cursor:
            raise QueryFailed(say("error.cursor"))
        cursor = page.cursor


@app.get("/api/sources")
def read_sources() -> dict:
    return {"sources": build_muchi().searches.read_sources()}


def resolve_spa_response(path: str, web_dist: Path, adsense_client: str) -> Response:
    """Resuelve archivos del SPA sin capturar rutas `/api/*` inexistentes."""
    normalized = path.lstrip("/")
    if normalized == "api" or normalized.startswith("api/"):
        raise HTTPException(status_code=404, detail="No encontrado.")
    candidate = (web_dist / normalized).resolve()
    if normalized and candidate.is_file() and candidate.is_relative_to(web_dist.resolve()):
        return FileResponse(candidate)
    page = (web_dist / "index.html").read_text(encoding="utf-8")
    return HTMLResponse(write_index(page, adsense_client))


if WEB_DIST.is_dir():
    # El Front compilado se sirve desde el mismo Servicio: un solo Despliegue,
    # un solo Origen y ningún CORS que configurar.
    app.mount("/assets", StaticFiles(directory=WEB_DIST / "assets"), name="assets")

    @app.get("/{path:path}")
    def read_spa(path: str) -> Response:
        return resolve_spa_response(path, WEB_DIST, read_adsense_client())
