"""El BFF real de MUCHI con una API falsa detrás, para las pruebas E2E.

Las rutas, la validación y el presenter son los de producción: lo único falso
es el servicio de búsquedas, que responde siempre lo mismo. Así Playwright
prueba el contrato verdadero entre el front y el BFF sin tocar tiendas reales.

    MUCHI_ENV=development MUCHI_API_URL=http://127.0.0.1:9 MUCHI_API_TOKEN=e2e \
        PYTHONPATH=bff python frontend/e2e/fake_bff.py
"""
from decimal import Decimal

import uvicorn

from muchi.mtg.search import SearchItem, SearchOffer, SearchResults, SearchState
from server import main

GAMES = [
    {"name": "Digimon Card Game", "reference_key": "digimon",
     "singles": True, "sealed": False},
    {"name": "Magic: The Gathering", "reference_key": "magic",
     "singles": True, "sealed": True},
]


def offer(store: str, amount: str, offer_id: str) -> SearchOffer:
    return SearchOffer(
        card_name="Agumon", store=store, amount=Decimal(amount), currency="CLP",
        url=f"https://{offer_id}.example/agumon", stock_status="available",
        suspicious=False, source="e2e", variant="NM", finish="normal",
        edition="BT1", offer_id=offer_id,
    )


ITEMS = (
    SearchItem("Agumon", 1, "found", (
        offer("Tienda Norte", "1500", "of-norte"),
        offer("Tienda Sur", "900", "of-sur"),
    ), id="item-1", position=0, sequence=1, game="digimon"),
    SearchItem("Carta Inexistente", 1, "not_found", (),
               id="item-2", position=1, sequence=2, game="digimon"),
)


class FakeSearches:
    """Una búsqueda que termina al primer ciclo, con resultados fijos."""

    def state(self, search_id: str = "e2e-search") -> SearchState:
        return SearchState(search_id, "completed", 2, 2, 1, 0, "", "digimon")

    def create_search(self, orders, verify_stock, key, game="magic",
                      match="exact", kind="single"):
        return self.state()

    def read_search(self, search_id):
        return self.state(search_id)

    def read_results(self, search_id, after=0):
        remaining = tuple(item for item in ITEMS if item.sequence > after)
        cursor = remaining[-1].sequence if remaining else after
        return SearchResults(remaining, cursor, False)

    def read_offer(self, offer_id):
        return next((o for item in ITEMS for o in item.offers
                     if o.offer_id == offer_id), None)

    def read_supported_games(self, kind=""):
        return [g for g in GAMES if kind != "sealed" or g["sealed"]]

    def read_sources(self):
        return [{"source": "e2e", "status": "ok"}]

    def read_card_metadata(self, game, name, language="", edition="", foil=False):
        return {"name": name, "edition": edition, "image": ""}

    def autocomplete_cards(self, game, name, language=""):
        return []

    def resolve_card_name(self, game, name, language=""):
        return name


SEARCHES = FakeSearches()
main.build_muchi = lambda: type("Cast", (), {"searches": SEARCHES})()

if __name__ == "__main__":
    uvicorn.run(main.app, host="127.0.0.1", port=8000, log_level="warning")
