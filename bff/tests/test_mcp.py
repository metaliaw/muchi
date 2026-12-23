"""Pruebas de contrato, espera cooperativa, progreso SSE y seguridad para `/mcp`."""
from __future__ import annotations

import asyncio
from decimal import Decimal
import json

import pytest
from fastapi.testclient import TestClient

from muchi.mtg import cast as muchi_cast
from muchi.mtg.ports import SearchInvalid
from muchi.mtg.search import SearchItem, SearchOffer, SearchResults, SearchState
from muchi.mtg.settings import RateSettings
from server import main, mcp


def build_offer(**changes) -> SearchOffer:
    values = dict(
        card_name="Sol Ring",
        store="Tienda",
        amount=Decimal("1000"),
        currency="CLP",
        url="https://tienda.cl/sol-ring",
        stock_status="available",
        suspicious=False,
        source="scry",
        variant="NM Inglés",
        finish="nonfoil",
        edition="c21",
        offer_id="off-1",
    )
    values.update(changes)
    return SearchOffer(**values)


class FakeMCPSearches:
    def __init__(self, states=None, items=()):
        self.states = list(states or [SearchState("search-mcp-1", "completed", 1, 1, 1, 0, "", "magic")])
        self.items = items
        self.reads = 0

    def create_search(self, orders, verify_stock, key, game="magic", match="exact", kind="single"):
        return self.states[0]

    def read_search(self, search_id):
        self.reads += 1
        index = min(self.reads - 1, len(self.states) - 1)
        return self.states[index]

    def read_results(self, search_id, after=0):
        remaining = tuple(item for item in self.items if item.sequence > after)
        cursor = remaining[-1].sequence if remaining else after
        return SearchResults(remaining, cursor, False)


def parse_mcp_events(raw: str) -> list[dict]:
    """Decodifica respuestas SSE (`data: ...`) o JSON plano de Streamable HTTP."""
    stripped = raw.strip()
    if stripped.startswith("{"):
        return [json.loads(stripped)]
    messages = []
    for line in raw.splitlines():
        if line.startswith("data:"):
            payload = line[5:].strip()
            if payload:
                messages.append(json.loads(payload))
    return messages


def mcp_call(
    http: TestClient,
    method: str,
    params: dict | None = None,
    req_id: int = 1,
    headers: dict | None = None,
    path: str = "/mcp/",
):
    req_headers = {"Accept": "application/json, text/event-stream"}
    if headers:
        req_headers.update(headers)
    body = {"jsonrpc": "2.0", "id": req_id, "method": method}
    if params is not None:
        body["params"] = params
    response = http.post(path, headers=req_headers, json=body, follow_redirects=False)
    events = parse_mcp_events(response.text) if response.status_code == 200 else []
    return response, events


@pytest.fixture(scope="module")
def mcp_http():
    with TestClient(main.app, base_url="http://127.0.0.1:8000") as http:
        yield http


@pytest.fixture
def mcp_client(mcp_http, monkeypatch):
    item = SearchItem(
        name="Sol Ring",
        quantity=1,
        status="found",
        sequence=1,
        offers=(
            build_offer(store="Cara", amount=Decimal("3500"), offer_id="off-2"),
            build_offer(store="Barata", amount=Decimal("1500"), offer_id="off-1"),
        ),
    )
    fake = FakeMCPSearches(items=(item,))
    bundle = type("FakeCast", (), {"searches": fake})()
    monkeypatch.setattr(muchi_cast, "build_cast", lambda: bundle)
    monkeypatch.setattr(mcp, "load_rate_settings", lambda: RateSettings(muchi_dolar=1000))
    monkeypatch.setattr(mcp, "POLL_INTERVAL_SECONDS", 0.01)
    yield mcp_http, fake


def test_mcp_initialize_and_tools_list(mcp_client):
    http, _ = mcp_client
    res, events = mcp_call(
        http,
        "initialize",
        {
            "protocolVersion": "2025-03-26",
            "capabilities": {},
            "clientInfo": {"name": "pytest", "version": "1.0"},
        },
    )
    assert res.status_code == 200
    assert events[-1]["result"]["serverInfo"]["name"] == "MUCHI"

    res, events = mcp_call(http, "tools/list", {}, req_id=2)
    assert res.status_code == 200
    tools = {tool["name"]: tool for tool in events[-1]["result"]["tools"]}
    assert set(tools.keys()) == {"search_cards", "get_search_results"}
    for tool in tools.values():
        props = tool["inputSchema"]["properties"]
        assert "wait_seconds" in props
        assert "ctx" not in props


@pytest.mark.parametrize("path", ["/mcp", "/mcp/"])
def test_mcp_answers_with_and_without_trailing_slash(mcp_client, path):
    http, _ = mcp_client
    res, events = mcp_call(http, "tools/list", {}, path=path)
    assert res.status_code == 200
    assert {tool["name"] for tool in events[-1]["result"]["tools"]} == {
        "search_cards",
        "get_search_results",
    }


def test_mcp_transport_security_blocks_foreign_host_and_origin(mcp_client):
    http, _ = mcp_client
    params = {
        "protocolVersion": "2025-03-26",
        "capabilities": {},
        "clientInfo": {"name": "pytest", "version": "1.0"},
    }

    bad_host, _ = mcp_call(http, "initialize", params, headers={"Host": "evil.example"})
    assert bad_host.status_code == 421

    bad_origin, _ = mcp_call(http, "initialize", params, headers={"Origin": "https://evil.example"})
    assert bad_origin.status_code == 403

    good_hosting, _ = mcp_call(
        http,
        "initialize",
        params,
        headers={"Host": "muchi-507614.web.app", "Origin": "https://muchi-507614.web.app"},
    )
    assert good_hosting.status_code == 200


def test_mcp_wait_seconds_polls_until_done_and_emits_progress(mcp_client):
    http, fake = mcp_client
    fake.states = [
        SearchState("search-mcp-1", "queued", 2, 0, 0, 0, "", "magic"),
        SearchState("search-mcp-1", "running", 2, 1, 1, 0, "Sol Ring", "magic"),
        SearchState("search-mcp-1", "completed", 2, 2, 2, 0, "", "magic"),
    ]

    res, events = mcp_call(
        http,
        "tools/call",
        {
            "name": "search_cards",
            "arguments": {"decklist": "1 Sol Ring\n1 Arcane Signet", "wait_seconds": 0},
        },
        req_id=3,
    )
    assert res.status_code == 200
    created = json.loads(events[-1]["result"]["content"][0]["text"])
    assert created["search_id"] == "search-mcp-1"
    assert created["state"]["done"] is False

    res, events = mcp_call(
        http,
        "tools/call",
        {
            "name": "get_search_results",
            "arguments": {"search_id": "search-mcp-1", "sort_by": "price_asc", "wait_seconds": 5},
            "_meta": {"progressToken": "tok-1"},
        },
        req_id=4,
    )
    assert res.status_code == 200
    progress_events = [ev for ev in events if ev.get("method") == "notifications/progress"]
    assert len(progress_events) >= 2
    assert progress_events[0]["params"]["progressToken"] == "tok-1"

    result = events[-1]["result"]
    assert result["isError"] is False
    payload = json.loads(result["content"][0]["text"])
    assert payload["state"]["done"] is True
    assert [offer["store"] for offer in payload["offers"]] == ["Barata", "Cara"]


def test_mcp_offers_carry_the_store_dollar(mcp_client):
    http, fake = mcp_client
    fake.items = (SearchItem(
        name="Sol Ring", quantity=1, status="found", sequence=1,
        offers=(
            build_offer(store="Cara", amount=Decimal("5000"), offer_id="a",
                        ck_usd="4.00", ck_date="2026-12-23"),
            build_offer(store="Barata", amount=Decimal("3600"), offer_id="b", ck_usd="4.00"),
            build_offer(store="Sin dato", amount=Decimal("1500"), offer_id="c"),
        ),
    ),)
    res, events = mcp_call(
        http, "tools/call",
        {"name": "get_search_results", "arguments": {"search_id": "search-mcp-1", "wait_seconds": 0}},
        req_id=9,
    )
    assert res.status_code == 200
    payload = json.loads(events[-1]["result"]["content"][0]["text"])
    rows = {offer["offer_id"]: offer for offer in payload["offers"]}
    assert (rows["a"]["ck_usd"], rows["a"]["ck_date"], rows["a"]["store_dollar"],
            rows["a"]["store_dollar_level"]) == ("4.00", "2026-12-23", 1250, "above")
    assert (rows["b"]["store_dollar"], rows["b"]["store_dollar_level"]) == (900, "below")
    assert (rows["c"]["ck_usd"], rows["c"]["store_dollar"], rows["c"]["store_dollar_level"]) == (
        None, None, None)


def test_mcp_wait_timeout_returns_partial_state_without_error(mcp_client, monkeypatch):
    http, fake = mcp_client
    fake.states = [SearchState("search-mcp-1", "running", 10, 3, 2, 0, "Sol Ring", "magic")]

    clock = {"now": 0.0}

    async def fake_sleep(seconds):
        clock["now"] += seconds

    monkeypatch.setattr(mcp.time, "monotonic", lambda: clock["now"])
    monkeypatch.setattr(asyncio, "sleep", fake_sleep)

    res, events = mcp_call(
        http,
        "tools/call",
        {
            "name": "get_search_results",
            "arguments": {"search_id": "search-mcp-1", "wait_seconds": 1},
        },
        req_id=5,
    )
    assert res.status_code == 200
    payload = json.loads(events[-1]["result"]["content"][0]["text"])
    assert payload["state"]["done"] is False
    assert payload["state"]["processed"] == 3


def test_mcp_rejects_invalid_inputs_and_400_without_5xx(mcp_client, monkeypatch):
    http, fake = mcp_client

    bad_cases = [
        ("search_cards", {"decklist": "   "}),
        ("search_cards", {"decklist": "1 Sol Ring", "wait_seconds": 31}),
        ("get_search_results", {"search_id": "__reserved__", "wait_seconds": 0}),
        ("get_search_results", {"search_id": "a/b", "wait_seconds": 0}),
        ("get_search_results", {"search_id": "x" * 129, "wait_seconds": 0}),
        ("get_search_results", {"search_id": "search-mcp-1", "after": -1, "wait_seconds": 0}),
        ("get_search_results", {"search_id": "search-mcp-1", "wait_seconds": -1}),
        ("get_search_results", {"search_id": "search-mcp-1", "wait_seconds": 0, "limit": 0}),
        ("get_search_results", {"search_id": "search-mcp-1", "wait_seconds": 0, "limit": 201}),
        ("get_search_results", {"search_id": "search-mcp-1", "wait_seconds": 0, "max_store_dollar": 0}),
        ("get_search_results", {"search_id": "search-mcp-1", "wait_seconds": 0, "sort_by": "dollar_sideways"}),
    ]
    for req_id, (tool_name, args) in enumerate(bad_cases, start=10):
        res, events = mcp_call(
            http,
            "tools/call",
            {"name": tool_name, "arguments": args},
            req_id=req_id,
        )
        assert res.status_code == 200
        assert events[-1]["result"]["isError"] is True

    monkeypatch.setattr(
        fake,
        "create_search",
        lambda *a, **kw: (_ for _ in ()).throw(SearchInvalid("La API rechazó el Pedido: HTTP 400.")),
    )
    res, events = mcp_call(
        http,
        "tools/call",
        {"name": "search_cards", "arguments": {"decklist": "1 <script>"}},
        req_id=99,
    )
    assert res.status_code == 200
    assert events[-1]["result"]["isError"] is True


def read_results(http, req_id, **arguments) -> dict:
    arguments = {"search_id": "search-mcp-1", "wait_seconds": 0, **arguments}
    res, events = mcp_call(http, "tools/call",
                           {"name": "get_search_results", "arguments": arguments}, req_id=req_id)
    assert res.status_code == 200 and events[-1]["result"]["isError"] is False
    return json.loads(events[-1]["result"]["content"][0]["text"])


@pytest.fixture
def dollar_client(mcp_client):
    """Cuatro ofertas de Sol Ring: dos comparables, una jugada y una sin dato de CK."""
    http, fake = mcp_client
    fake.items = (SearchItem(
        name="Sol Ring", quantity=1, status="found", sequence=1,
        offers=(
            build_offer(store="Cara", amount=Decimal("5000"), offer_id="a", ck_usd="4.00"),
            build_offer(store="Barata", amount=Decimal("3600"), offer_id="b", ck_usd="4.00"),
            build_offer(store="Jugada", amount=Decimal("2000"), offer_id="d", ck_usd="4.00",
                        variant="MP Inglés"),
            build_offer(store="Sin dato", amount=Decimal("1500"), offer_id="c",
                        stock_status="unavailable"),
        ),
    ),)
    return http


def ids(payload) -> list[str]:
    return [offer["offer_id"] for offer in payload["offers"]]


def test_mcp_sorts_by_the_store_dollar_with_the_unknown_last(dollar_client):
    # a=1250, b=900, d=500 (jugada), c sin dato.
    assert ids(read_results(dollar_client, 20, sort_by="dollar_asc")) == ["d", "b", "a", "c"]
    assert ids(read_results(dollar_client, 21, sort_by="dollar_desc")) == ["a", "b", "d", "c"]


def test_mcp_filters_only_comparable_offers(dollar_client):
    # La jugada compara una copia que Card Kingdom no vende; la sin dato no compara nada.
    assert sorted(ids(read_results(dollar_client, 22, comparable_only=True))) == ["a", "b"]


def test_mcp_filters_by_the_highest_store_dollar(dollar_client):
    assert sorted(ids(read_results(dollar_client, 23, max_store_dollar=1000))) == ["b", "d"]


def test_mcp_filters_offers_in_stock(dollar_client):
    assert "c" not in ids(read_results(dollar_client, 24, in_stock=True))
    assert "c" in ids(read_results(dollar_client, 25))


def test_mcp_answers_compact_rows_unless_the_full_ones_are_asked_for(dollar_client):
    compact = read_results(dollar_client, 26)["offers"][0]
    assert {"store", "price_clp", "url", "ck_usd", "store_dollar", "store_dollar_caveat",
            "treatment", "stock_status", "card_label", "offer_id"} <= set(compact)
    assert not {"image", "pills", "metadata", "locations", "action"} & set(compact)
    full = read_results(dollar_client, 27, compact=False)["offers"][0]
    assert {"image", "pills", "metadata", "locations"} <= set(full)


def test_mcp_caps_the_offers_of_each_card_and_says_so(dollar_client):
    capped = read_results(dollar_client, 28, limit=2, sort_by="dollar_asc")
    assert ids(capped) == ["d", "b"]
    assert capped["summary"]["offers"] == 4
    assert capped["summary"]["returned"] == 2
    assert capped["summary"]["truncated"] is True
    whole = read_results(dollar_client, 29)
    assert whole["summary"]["returned"] == 4 and whole["summary"]["truncated"] is False


def test_mcp_summary_answers_the_store_dollar_question(dollar_client):
    summary = read_results(dollar_client, 30)["summary"]
    # Solo cuentan las comparables: a=1250 y b=900.
    assert summary["comparable_offers"] == 2
    assert summary["store_dollar_median"] == 1075
    assert summary["offers_without_ck"] == 1
    best = summary["best_store_dollar"]
    assert (best["offer_id"], best["store"], best["store_dollar"], best["amount"]) == (
        "b", "Barata", 900, "3600")
    assert best["url"] == "https://tienda.cl/sol-ring"


def test_mcp_summary_has_no_store_dollar_when_nothing_compares(mcp_client):
    http, fake = mcp_client
    summary = read_results(http, 31)["summary"]
    assert summary["comparable_offers"] == 0
    assert summary["store_dollar_median"] is None and summary["best_store_dollar"] is None
    assert summary["offers_without_ck"] == 2


def test_mcp_summary_follows_the_filters(dollar_client):
    summary = read_results(dollar_client, 32, max_store_dollar=1000)["summary"]
    assert summary["offers"] == 2
    assert summary["comparable_offers"] == 1
    assert summary["best_store_dollar"]["offer_id"] == "b"
