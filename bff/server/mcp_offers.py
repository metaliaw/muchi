"""La forma que toman las Ofertas al llegar a un Agente: filtradas, ordenadas, acotadas.

Un Agente paga cada Campo que lee. La Respuesta completa de una Carta corriente son
cientos de Ofertas de treinta Campos, y casi todo es lo que la Web dibuja y él no usa.
Aquí se Decide cuánto de eso viaja, y el Resumen dice lo que el Agente iba a calcular.
"""
from __future__ import annotations

from statistics import median
from typing import Any

PRICE_ASC = "price_asc"
PRICE_DESC = "price_desc"
DOLLAR_ASC = "dollar_asc"
DOLLAR_DESC = "dollar_desc"

DEFAULT_LIMIT = 20
MAX_LIMIT = 200

# Lo que decide una Compra. Lo demás (Imagen, Pastillas, Metadatos, Ubicaciones) es de la Web.
COMPACT_FIELDS = (
    "offer_id", "card_label", "card_type", "item_position", "best",
    "store", "amount", "currency", "price_clp", "url",
    "treatment", "language", "edition", "finish",
    "stock_status", "stock_quantity",
    "ck_usd", "ck_date", "store_dollar", "store_dollar_level", "store_dollar_caveat",
)


def validate_shaping(limit: int, max_store_dollar: int | None) -> None:
    if not 1 <= limit <= MAX_LIMIT:
        raise ValueError(f"El límite debe estar entre 1 y {MAX_LIMIT}.")
    if max_store_dollar is not None and max_store_dollar <= 0:
        raise ValueError("El dólar de tienda máximo debe ser mayor que cero.")


def is_comparable(row: dict) -> bool:
    """Compara lo mismo que Card Kingdom: tiene dólar de tienda y no lleva salvedad."""
    return row.get("store_dollar") is not None and not row.get("store_dollar_caveat")


def in_stock(row: dict) -> bool:
    return row.get("stock_status") == "available" and row.get("stock_quantity") != 0


def sort_rows(rows: list[dict], sort_by: str) -> list[dict]:
    """Ordena dentro de cada Tipo de Carta; lo que no tiene el Dato va al Final."""
    groups: dict[str, list[dict]] = {}
    for row in rows:
        groups.setdefault(row["card_type"], []).append(row)

    by_dollar = sort_by in (DOLLAR_ASC, DOLLAR_DESC)
    key = "store_dollar" if by_dollar else "price_clp"
    reverse = sort_by in (PRICE_DESC, DOLLAR_DESC)
    ordered: list[dict] = []
    for group in groups.values():
        known = [row for row in group if row[key] is not None]
        unknown = [row for row in group if row[key] is None]
        known.sort(key=lambda row: (row[key], row["price_clp"] is None, row["price_clp"] or 0),
                   reverse=reverse)
        if by_dollar:
            unknown.sort(key=lambda row: (row["price_clp"] is None, row["price_clp"] or 0))
        ordered.extend(known + unknown)
    return ordered


def cap_rows(rows: list[dict], limit: int) -> list[dict]:
    """Las primeras `limit` Ofertas de cada Tipo de Carta, en el Orden recibido."""
    taken: dict[str, int] = {}
    kept = []
    for row in rows:
        taken[row["card_type"]] = taken.get(row["card_type"], 0) + 1
        if taken[row["card_type"]] <= limit:
            kept.append(row)
    return kept


def summarize(rows: list[dict], returned: int) -> dict[str, Any]:
    prices = [row["price_clp"] for row in rows if row["price_clp"] is not None]
    comparable = [row for row in rows if is_comparable(row)]
    best = min(comparable, key=lambda row: (row["store_dollar"], row["price_clp"] or 0), default=None)
    values = [row["store_dollar"] for row in comparable]
    return {
        "lowest_clp": None if not prices else float(round(min(prices))),
        "offers": len(rows),
        "stores": len({row["store"] for row in rows}),
        "returned": returned,
        "truncated": returned < len(rows),
        "comparable_offers": len(comparable),
        "store_dollar_median": None if not values else int(median(values) + 0.5),
        "best_store_dollar": None if best is None else {
            "offer_id": best["offer_id"], "store": best["store"],
            "card_label": best["card_label"], "store_dollar": best["store_dollar"],
            "amount": best["amount"], "currency": best["currency"], "url": best["url"],
        },
        "offers_without_ck": sum(1 for row in rows if row.get("store_dollar") is None),
    }


def shape_results(page: dict, *, sort_by: str, compact: bool, limit: int,
                  comparable_only: bool, max_store_dollar: int | None,
                  only_in_stock: bool) -> dict:
    """Filtra, ordena y acota las Ofertas de una Página, y rehace su Resumen."""
    rows = page["offers"]
    if comparable_only:
        rows = [row for row in rows if is_comparable(row)]
    if max_store_dollar is not None:
        rows = [row for row in rows
                if row.get("store_dollar") is not None and row["store_dollar"] <= max_store_dollar]
    if only_in_stock:
        rows = [row for row in rows if in_stock(row)]
    rows = sort_rows(rows, sort_by)
    shown = cap_rows(rows, limit)
    if compact:
        shown = [{field: row.get(field) for field in COMPACT_FIELDS} for row in shown]
    return {**page, "offers": shown, "summary": summarize(rows, len(shown))}
