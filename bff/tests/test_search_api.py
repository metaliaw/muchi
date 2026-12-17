"""Contrato HTTP, Autenticación y Estados de la API, sin Red."""
from decimal import Decimal
from unittest.mock import Mock

import pytest
import requests

from muchi.api.client import SearchProvider
from muchi.api.settings import load_api_settings
from muchi.mtg.models import Order
from muchi.mtg.ports import QueryFailed, SearchExpired, SearchInvalid


def search_reply(status="running"):
    return dict(id="search-1", game="pokemon", status=status, total=1, processed=0, found=0, errors=0)


def offer_reply():
    return dict(id="offer-1", card_name="Sol Ring", store="Store", price_amount="1.69",
                price_currency="USD", url="https://example.com/card", source="scryfall",
                stock_status="unknown", suspicious=True, suspicious_reason="gap")


def result_reply():
    return {"items": [dict(id="item-1", game="pokemon", position=0, sequence=1,
                           original_name="Sol Ring", quantity=2,
                           status="found", offers=[offer_reply()])],
            "cursor": 1, "has_more": False}


def make_provider(reply, status=200):
    response = Mock(status_code=status)
    response.json.return_value = reply
    response.__enter__ = Mock(return_value=response)
    response.__exit__ = Mock(return_value=False)
    session = Mock()
    session.request.return_value = response
    return SearchProvider("https://example.com/v1", "private-code", session=session)


def test_creates_authenticated_search():
    provider = make_provider(search_reply(), 202)
    state = provider.create_search(
        [Order(2, "Sol Ring")], True, "stable-key", "pokemon",
    )
    assert state.id == "search-1"
    assert state.game == "pokemon"
    args, kwargs = provider.session.request.call_args
    assert args == ("POST", "https://example.com/v1/searches")
    assert kwargs["headers"]["Authorization"] == "Bearer private-code"
    assert kwargs["headers"]["Idempotency-Key"] == "stable-key"
    assert kwargs["json"] == {"game": "pokemon",
                              "cards": [{"name": "Sol Ring", "quantity": 2}],
                              "options": {"verify_stock": True, "match": "exact",
                                          "kind": "single"}}
    assert kwargs["allow_redirects"] is False
    assert "private-code" not in repr(provider)


def test_reads_card_metadata_for_the_selected_game():
    provider = make_provider({"name": "Pikachu", "image": "https://images.example/pikachu.jpg"})
    metadata = provider.read_card_metadata("pokemon", "Pikachu")
    assert metadata["image"] == "https://images.example/pikachu.jpg"
    _, kwargs = provider.session.request.call_args
    assert kwargs["params"]["game"] == "pokemon"


def test_autocompletes_cards_for_the_selected_game():
    provider = make_provider({"suggestions": ["Pikachu", "Pikachu VMAX"]})
    assert provider.autocomplete_cards("pokemon", "Pika") == ["Pikachu", "Pikachu VMAX"]
    _, kwargs = provider.session.request.call_args
    assert kwargs["params"]["game"] == "pokemon"


def test_resolves_a_card_name_in_the_chosen_language():
    provider = make_provider({"canonical_name": "Sol Ring"})

    assert provider.resolve_card_name("magic", "Anillo Solar", "es") == "Sol Ring"

    args, kwargs = provider.session.request.call_args
    assert args == ("GET", "https://example.com/v1/cards/canonical-name")
    assert kwargs["params"] == {"game": "magic", "name": "Anillo Solar", "language": "es"}


def test_an_unknown_card_is_an_answer_not_a_failure():
    """Nulo es «no Existe»; un Catálogo caído, en cambio, Viaja como Fallo."""
    assert make_provider({}, 404).resolve_card_name("magic", "zzzz") is None
    with pytest.raises(QueryFailed):
        make_provider({}, 503).resolve_card_name("magic", "Anillo Solar")


@pytest.mark.parametrize("status", [404, 410])
def test_a_missing_search_is_reported_as_expired(status):
    with pytest.raises(SearchExpired, match="ya venció"):
        make_provider({}, status).read_search("search-1")


def test_bad_request_answers_search_invalid_and_missing_metadata_returns_none():
    with pytest.raises(SearchInvalid):
        make_provider({}, 400).read_search("a/b")
    with pytest.raises(SearchInvalid):
        make_provider({}, 400).read_card_metadata("magic", "<script>")
    assert make_provider({}, 404).read_card_metadata("magic", "Sol (") is None


def test_reads_the_expiration_from_the_search_contract():
    expires_at = "2026-10-25T12:00:00Z"
    state = make_provider({**search_reply(), "expires_at": expires_at}).read_search("search-1")

    assert state.expires_at == expires_at


def test_offer_keeps_embedded_card_metadata():
    reply = result_reply()
    reply["items"][0]["offers"][0]["metadata"] = {
        "image": "https://images.example/pikachu.jpg", "game": "pokemon",
        "set_id": "sv03", "set_code": "OBF",
    }
    provider = make_provider(reply)
    provider.session.request.return_value.status_code = 200

    offer = provider.read_results("search-1").items[0].offers[0]

    assert offer.metadata["image"] == "https://images.example/pikachu.jpg"
    assert offer.edition == "OBF"


def test_offer_keeps_the_name_the_api_gave_it():
    """Sin el Id de la API, nadie puede volver a preguntar por esta Oferta."""
    offer = make_provider(result_reply()).read_results("search-1").items[0].offers[0]

    assert offer.offer_id == "offer-1"
    assert offer.stock_quantity is None


def test_checking_stock_asks_the_api_for_those_offers():
    """La Visita a la Tienda es de la API: el BFF solo Dice por quién preguntar."""
    provider = make_provider({"offers": [
        {"id": "offer-1", "stock_status": "unavailable", "stock_quantity": 0},
        {"id": "offer-2", "stock_status": "available", "stock_quantity": 3},
    ]})

    checks = provider.check_stock("search 1", ("offer-1", "offer-2"))

    args, kwargs = provider.session.request.call_args
    assert args == ("POST", "https://example.com/v1/searches/search%201/stock")
    assert kwargs["json"] == {"offers": ["offer-1", "offer-2"]}
    assert [check.available for check in checks] == [False, True]
    assert checks[1].stock_quantity == 3


def test_checking_no_offers_visits_no_store():
    """Una Lista vacía de Candidatas no es una Consulta: es nada que preguntar."""
    provider = make_provider({"offers": []})

    assert provider.check_stock("search-1", ()) == ()
    assert provider.session.request.call_args is None


def test_an_unknown_stock_is_not_a_denial():
    """La Tienda que no Declara Stock no Negó: sigue compitiendo por la Corona."""
    provider = make_provider({"offers": [{"id": "offer-1", "stock_status": "unknown"}]})

    check, = provider.check_stock("search-1", ("offer-1",))

    assert check.stock_quantity is None and check.available


def test_offer_keeps_pickup_locations():
    reply = result_reply()
    reply["items"][0]["offers"][0]["locations"] = [
        "Puerto Montt - Shuffle Store", "Osorno - Argama Cards",
    ]

    offer = make_provider(reply).read_results("search-1").items[0].offers[0]

    assert offer.locations == (
        "Puerto Montt - Shuffle Store", "Osorno - Argama Cards",
    )


def test_retry_keeps_idempotency():
    provider = make_provider(search_reply(), 202)
    provider.session.request.side_effect = requests.Timeout("private-code")
    with pytest.raises(QueryFailed) as caught:
        provider.create_search([Order(1, "Card")], True, "same-key")
    assert "private-code" not in str(caught.value)
    provider.session.request.side_effect = None
    provider.create_search([Order(1, "Card")], True, "same-key")
    assert [call.kwargs["headers"]["Idempotency-Key"]
            for call in provider.session.request.call_args_list] == ["same-key", "same-key"]


@pytest.mark.parametrize("status", [401, 403, 404, 409, 429, 500, 302])
def test_maps_http_errors(status):
    provider = make_provider({}, status)
    with pytest.raises(QueryFailed):
        provider.read_search("search-1")


def test_orders_offers_by_price_within_each_currency():
    reply = result_reply()
    prices = [("9000", "CLP"), ("12.50", "USD"), ("1500", "CLP"), ("3.00", "USD")]
    reply["items"][0]["offers"] = [
        dict(offer_reply(), price_amount=amount, price_currency=currency)
        for amount, currency in prices
    ]
    item, = make_provider(reply).read_results("search-1").items
    assert [(str(offer.amount), offer.currency) for offer in item.offers] == [
        ("1500", "CLP"), ("9000", "CLP"), ("3.00", "USD"), ("12.50", "USD"),
    ]


def test_reads_treatment_fields_and_tolerates_nulls():
    reply = result_reply()
    reply["items"][0]["offers"][0].update(
        finish=None, language="Inglés", condition=None,
        metadata={"variant": "Near Mint Foil", "title": "Sol Ring [SLD]"},
    )
    item, = make_provider(reply).read_results("search-1").items
    offer = item.offers[0]
    assert (offer.finish, offer.condition) == ("", "")
    assert offer.language == "Inglés"
    assert offer.variant == "Near Mint Foil"
    assert offer.title == "Sol Ring [SLD]"


def test_missing_metadata_leaves_treatment_empty():
    reply = result_reply()
    reply["items"][0]["offers"][0]["metadata"] = None
    item, = make_provider(reply).read_results("search-1").items
    assert (item.offers[0].variant, item.offers[0].title) == ("", "")


def test_reads_partial_results():
    provider = make_provider(result_reply())
    result = provider.read_results("search-1", 7)
    item, = result.items
    assert item.quantity == 2
    assert item.offers[0].amount == Decimal("1.69")
    assert item.offers[0].currency == "USD"
    assert item.offers[0].suspicious
    assert item.offers[0].stock_status == "unknown"
    assert (item.id, item.position, item.sequence) == ("item-1", 0, 1)
    assert (result.cursor, result.has_more) == (1, False)
    assert provider.session.request.call_args.kwargs["params"] == {"after": 7, "limit": 50}


@pytest.mark.parametrize("status", ["completed", "completed_with_errors", "failed", "cancelled"])
def test_terminal_states(status):
    assert make_provider(search_reply(status)).read_search("search-1").done


def test_cancel_authentication():
    provider = make_provider(search_reply("cancelled"))
    assert provider.cancel_search("search/1", "cancel-key").done
    args, kwargs = provider.session.request.call_args
    assert args[1].endswith("/searches/search%2F1/cancel")
    assert kwargs["headers"]["Idempotency-Key"] == "cancel-key"


@pytest.mark.parametrize("orders", [[], [Order(0, "Card")], [Order(100, "Card")],
                                     [Order(1, " ")], [Order(1, "Card")] * 501])
def test_rejects_invalid_search(orders):
    provider = make_provider({})
    with pytest.raises(QueryFailed):
        provider.create_search(orders, True, True, "key")
    provider.session.request.assert_not_called()


def test_rejects_bad_results():
    with pytest.raises(QueryFailed):
        make_provider({"items": [{}], "cursor": 0, "has_more": False}).read_results("search-1")


def test_reads_offers_and_health():
    provider = make_provider({"offers": [offer_reply()]})
    assert provider.find_offers("Sol Ring")[0].amount == Decimal("1.69")
    provider = make_provider({"sources": []})
    assert provider.read_sources() == []


@pytest.mark.parametrize("suffix", ["", "/", "/v1", "/v1/"])
def test_normalizes_api_url(monkeypatch, suffix):
    monkeypatch.setenv("MUCHI_ENV", "development")
    monkeypatch.setenv("MUCHI_API_URL", "https://example.com" + suffix)
    monkeypatch.setenv("MUCHI_API_TOKEN", "private-code")
    load_api_settings.cache_clear()
    try:
        settings = load_api_settings()
        assert settings.base_url == "https://example.com/v1"
        assert "private-code" not in repr(settings)
    finally:
        load_api_settings.cache_clear()


@pytest.mark.parametrize("failure, message", [
    (requests.ConnectionError("private-code"), "No se pudo conectar"),
    (requests.Timeout("private-code"), "Tiempo de Espera"),
])
def test_connection_failure_explains_recovery_without_credentials(failure, message):
    provider = make_provider(search_reply())
    provider.session.request.side_effect = failure
    with pytest.raises(QueryFailed, match=message) as caught:
        provider.read_search("search-1")
    assert "private-code" not in str(caught.value)


def test_results_survive_the_fields_the_api_omits():
    """`sequence` en cero y un Item sin Ofertas Llegan ausentes, no vacíos."""
    from muchi.api.client import build_results

    page = build_results({
        "items": [{"id": "a", "position": 0, "original_name": "Sol Ring",
                   "quantity": 1, "status": "not_found", "offers": None}],
        "cursor": 0, "has_more": False,
    })
    assert page.items[0].sequence == 0
    assert page.items[0].offers == ()


def test_a_broken_answer_names_the_field_it_lost():
    """Un Contrato incumplido Dice cuál Campo Faltó; sin eso no se Arregla."""
    from muchi.api.client import name_contract_fault

    assert "original_name" in name_contract_fault(KeyError("original_name"))


def order_reply(status="linked", store_order=""):
    return {"id": "order-1", "search_id": "search-1", "store": "Shop", "domain": "shop.test",
            "lines": [{"offer_id": "of-1", "quantity": 1, "url": "https://shop.test/products/a"}],
            "status": status, "store_order": store_order,
            "payment_url": "https://shop.test/cart/11:1",
            "created_at": "2026-09-27T00:00:00Z", "updated_at": "2026-09-27T00:00:00Z"}


def test_link_order_posts_one_store_with_its_key():
    provider = make_provider(order_reply(), 201)
    order = provider.link_order("search/1", (("of-1", 2),), "link-key")
    assert (order.status, order.url) == ("linked", "https://shop.test/cart/11:1")
    args, kwargs = provider.session.request.call_args
    assert args[1].endswith("/searches/search%2F1/orders/links")
    assert kwargs["json"] == {"items": [{"offer_id": "of-1", "quantity": 2}]}
    assert kwargs["headers"]["Idempotency-Key"] == "link-key"


def test_link_order_falls_back_to_the_first_page():
    reply = order_reply()
    reply.pop("payment_url")
    order = make_provider(reply, 201).link_order("search-1", (("of-1", 1),), "link-key")
    assert order.url == "https://shop.test/products/a"


def test_report_order_sends_the_number():
    provider = make_provider(order_reply("reported", "#1042"))
    order = provider.report_order("search-1", "order/1", "#1042")
    assert (order.status, order.store_order) == ("reported", "#1042")
    args, kwargs = provider.session.request.call_args
    assert args[1].endswith("/searches/search-1/orders/order%2F1/report")
    assert kwargs["json"] == {"store_order": "#1042"}


def test_link_order_rejects_an_empty_pick():
    provider = make_provider({})
    with pytest.raises(QueryFailed):
        provider.link_order("search-1", (), "link-key")
    provider.session.request.assert_not_called()
