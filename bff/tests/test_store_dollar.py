"""El dólar de la tienda: el Precio de la Oferta dividido por el de Card Kingdom."""
from __future__ import annotations

from decimal import Decimal

import pytest

from muchi.mtg.search import SearchItem, SearchOffer
from server import presenter


def make_offer(amount="4000", currency="CLP", ck_usd="4.00", ck_date="2026-12-23",
               **changes) -> SearchOffer:
    return SearchOffer(
        "Sol Ring", "Tienda", Decimal(amount), currency, "https://tienda.cl/sol-ring",
        "available", False, "scry", ck_usd=ck_usd, ck_date=ck_date, **changes)


@pytest.mark.parametrize("amount, expected", [
    ("4000", (1000, "equal")),
    ("5000", (1250, "above")),
    ("3600", (900, "below")),
])
def test_the_level_compares_the_store_dollar_with_the_muchi_dollar(amount, expected):
    assert presenter.read_store_dollar(make_offer(amount), 1000) == expected


def test_the_level_follows_the_muchi_dollar_without_touching_the_offer():
    offer = make_offer("4000")
    assert presenter.read_store_dollar(offer, 800) == (1000, "above")
    assert presenter.read_store_dollar(offer, 1300) == (1000, "below")


@pytest.mark.parametrize("amount, expected", [("4001", 1000), ("4002", 1001), ("4000.5", 1000)])
def test_the_store_dollar_rounds_half_up_to_whole_pesos(amount, expected):
    assert presenter.read_store_dollar(make_offer(amount), 1000)[0] == expected


def test_the_level_compares_the_rounded_value_the_user_sees():
    # 3998 / 4.00 = 999.5 shows as 1000, so it must not read as below 1000.
    assert presenter.read_store_dollar(make_offer("3998"), 1000) == (1000, "equal")


@pytest.mark.parametrize("changes", [
    {"currency": "USD"},
    {"ck_usd": ""},
    {"ck_usd": "0"},
    {"ck_usd": "0.00"},
    {"ck_usd": "abc"},
    {"ck_usd": "-3.99"},
    {"ck_usd": "NaN"},
    {"ck_usd": "Infinity"},
])
def test_no_store_dollar_without_a_trustworthy_clp_offer_and_ck_price(changes):
    assert presenter.read_store_dollar(make_offer(**changes), 1000) == (None, None)


def test_the_offer_row_carries_the_card_kingdom_fields():
    row = presenter.build_offer(make_offer("5000"), 1000)
    assert (row["ck_usd"], row["ck_date"], row["store_dollar"], row["store_dollar_level"]) == (
        "4.00", "2026-12-23", 1250, "above")


def test_the_offer_row_without_data_has_null_fields_not_missing_ones():
    row = presenter.build_offer(make_offer(ck_usd="", ck_date=""), 1000)
    assert (row["ck_usd"], row["ck_date"], row["store_dollar"], row["store_dollar_level"]) == (
        None, None, None, None)


def test_results_carry_the_level_of_the_current_muchi_dollar():
    item = SearchItem(name="Sol Ring", quantity=1, status="found", sequence=1,
                      offers=(make_offer("5000", offer_id="a"), make_offer("900", ck_usd="", offer_id="b")))
    rows = {row["offer_id"]: row for row in presenter.build_results((item,), 1000)["offers"]}
    assert rows["a"]["store_dollar_level"] == "above" and rows["b"]["store_dollar"] is None
    rows = {row["offer_id"]: row for row in presenter.build_results((item,), 2000)["offers"]}
    assert rows["a"]["store_dollar_level"] == "below"


def test_the_api_row_fills_the_card_kingdom_fields():
    from muchi.api.client import build_offer

    row = {"card_name": "Sol Ring", "store": "Tienda", "price_amount": "4000", "price_currency": "CLP",
           "url": "https://tienda.cl/x", "stock_status": "available", "suspicious": False,
           "source": "scry", "ck_usd": "4.00", "ck_date": "2026-12-23"}
    offer = build_offer(row)
    assert (offer.ck_usd, offer.ck_date) == ("4.00", "2026-12-23")
    assert build_offer({**row, "ck_usd": None, "ck_date": None}).ck_usd == ""


@pytest.mark.parametrize("changes, caveat", [
    ({}, None),
    ({"condition": "NM", "language": "en"}, None),
    ({"variant": "Near Mint"}, None),
    ({"title": "Sol Ring [C21] #263 - Inglés"}, None),
    ({"variant": "Lightly Played"}, "condition"),
    ({"condition": "MP"}, "condition"),
    ({"variant": "Slightly Played"}, "condition"),
    ({"variant": "Near Mint Spanish"}, "language"),
    ({"language": "es"}, "language"),
    ({"variant": "Moderately Played Spanish"}, "both"),
])
def test_the_caveat_says_why_the_price_is_not_a_like_for_like_comparison(changes, caveat):
    # Card Kingdom's price is Near Mint and in English: a played or Spanish copy sells
    # for less, so its store dollar reads lower than the store's real markup.
    assert presenter.read_store_dollar_caveat(make_offer(**changes)) == caveat


def test_the_offer_row_carries_the_caveat_and_nulls_it_without_data():
    played = presenter.build_offer(make_offer(variant="Lightly Played"), 1000)
    assert played["store_dollar_caveat"] == "condition"
    clean = presenter.build_offer(make_offer(), 1000)
    assert clean["store_dollar_caveat"] is None
    bare = presenter.build_offer(make_offer(ck_usd="", ck_date="", variant="Lightly Played"), 1000)
    assert bare["store_dollar"] is None and bare["store_dollar_caveat"] is None
