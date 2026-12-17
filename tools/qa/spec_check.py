"""Black-box contract verification against backend/openapi.yaml."""

import re
import time
import urllib.parse
import uuid

from http_client import parse_json


def _check_offer(offer):
    req_fields = {"id", "card_name", "store", "price_amount", "price_currency", "url", "source", "stock_status", "suspicious"}
    missing = req_fields - set(offer.keys())
    if missing:
        return f"missing fields {missing}"
    if not re.match(r"^[0-9]+(\.[0-9]{1,2})?$", str(offer["price_amount"])):
        return f"bad price_amount={offer['price_amount']!r}"
    if not re.match(r"^[A-Z]{3}$", str(offer["price_currency"])):
        return f"bad price_currency={offer['price_currency']!r}"
    if offer["stock_status"] not in {"available", "unavailable", "unknown"}:
        return f"bad stock_status={offer['stock_status']!r}"
    if not isinstance(offer["suspicious"], bool):
        return f"bad suspicious={offer['suspicious']!r}"
    if "stock_quantity" in offer and (not isinstance(offer["stock_quantity"], int) or offer["stock_quantity"] < 0):
        return f"bad stock_quantity={offer['stock_quantity']!r}"
    return ""


def run(suite):
    st, _, raw = suite.req("GET", "/health", auth=False)
    obj, _ = parse_json(raw)
    suite.check("GET /health without auth returns 200", st == 200 and obj == {"status": "ok"}, f"status={st}")

    st, _, raw = suite.req("GET", "/supported-games", auth=False)
    suite.assert_error_shape("GET /supported-games without auth returns 401 Error", st, 401, raw)

    st, _, raw = suite.req("GET", "/health/sources")
    obj, _ = parse_json(raw)
    sources = obj.get("sources", []) if isinstance(obj, dict) else []
    ok = st == 200 and len(sources) > 0 and all("source" in s and "consecutive_failures" in s for s in sources)
    suite.check("GET /health/sources matches SourceHealth schema", ok, f"status={st} count={len(sources)}")

    st, _, raw = suite.req("GET", "/supported-games")
    obj, _ = parse_json(raw)
    games = obj.get("games", []) if isinstance(obj, dict) else []
    ok = st == 200 and len(games) > 0 and all({"name", "reference_key", "singles", "sealed"} <= set(g.keys()) for g in games)
    suite.check("GET /supported-games returns SupportedGame objects", ok, f"status={st} count={len(games)}")

    st, _, raw = suite.req("GET", "/supported-games?kind=sealed")
    obj_sealed, _ = parse_json(raw)
    sealed_games = obj_sealed.get("games", []) if isinstance(obj_sealed, dict) else []
    suite.check(
        "GET /supported-games?kind=sealed filters to sealed=true",
        st == 200 and len(sealed_games) > 0 and all(g.get("sealed") is True for g in sealed_games),
        f"status={st} count={len(sealed_games)}",
    )

    st, _, raw = suite.req("GET", "/supported-games?kind=bogus")
    suite.assert_error_shape("GET /supported-games?kind=bogus returns 400 Error", st, 400, raw)

    st, _, raw = suite.req("GET", "/stores")
    obj, _ = parse_json(raw)
    stores = obj.get("stores", []) if isinstance(obj, dict) else []
    ok = st == 200 and len(stores) > 0 and all({"id", "platform", "games", "locations"} <= set(s.keys()) for s in stores)
    suite.check("GET /stores matches Store schema", ok, f"status={st} count={len(stores)}")

    st, _, raw = suite.req("POST", "/stores/nonexistent-store-qa/inventory/refresh")
    suite.assert_error_shape("POST /stores/{unknown}/inventory/refresh with caller token returns 401 Error", st, 401, raw)

    if suite.admin_token:
        st, _, raw = suite.req(
            "POST",
            "/stores/nonexistent-store-qa/inventory/refresh",
            headers={"Authorization": f"Bearer {suite.admin_token}"},
        )
        suite.assert_error_shape("POST /stores/{unknown}/inventory/refresh with admin token returns 404 Error", st, 404, raw)

    st, _, raw = suite.req("GET", "/cards/metadata?name=Sol+Ring")
    obj, _ = parse_json(raw)
    suite.check("GET /cards/metadata?name=Sol+Ring (default game=magic)", st == 200 and isinstance(obj, dict) and bool(obj.get("name")), f"status={st}")

    st, _, raw = suite.req("GET", "/cards/metadata")
    suite.assert_error_shape("GET /cards/metadata without name returns 400 Error", st, 400, raw)

    st, _, raw = suite.req("GET", "/cards/metadata?game=magic&name=Sol+Ring&language=ja")
    suite.assert_error_shape("GET /cards/metadata undeclared language returns 400 Error", st, 400, raw)

    st, _, raw = suite.req("GET", "/cards/autocomplete?name=Sol")
    obj, _ = parse_json(raw)
    suite.check("GET /cards/autocomplete?name=Sol returns suggestions", st == 200 and isinstance(obj, dict) and isinstance(obj.get("suggestions"), list) and len(obj["suggestions"]) > 0, f"status={st}")

    st, _, raw = suite.req("GET", "/cards/autocomplete?game=magic&name=Sol&language=ja")
    suite.assert_error_shape("GET /cards/autocomplete undeclared language returns 400 Error", st, 400, raw)

    st, _, raw = suite.req("GET", "/cards/canonical-name?name=Anillo+Solar&language=es")
    obj, _ = parse_json(raw)
    suite.check("GET /cards/canonical-name Spanish -> canonical Sol Ring", st == 200 and isinstance(obj, dict) and obj.get("canonical_name") == "Sol Ring", f"status={st}")

    st, _, raw = suite.req("GET", "/cards/canonical-name?game=magic&name=Sol+Ring&language=ja")
    suite.assert_error_shape("GET /cards/canonical-name undeclared language returns 400 Error", st, 400, raw)

    st, _, raw = suite.req("GET", "/cards/canonical-name?name=zzzznonexistentcardqa9999")
    suite.assert_error_shape("GET /cards/canonical-name unknown card returns 404 Error", st, 404, raw)

    st, _, raw = suite.req("GET", "/cards/offers?name=Sol+Ring", timeout=50)
    obj, _ = parse_json(raw)
    offers = obj.get("offers", []) if isinstance(obj, dict) else []
    offer_err = _check_offer(offers[0]) if isinstance(obj, dict) and offers else ""
    ok = (
        st == 200
        and isinstance(obj, dict)
        and {"name", "match", "kind", "offers", "faults"} <= set(obj.keys())
        and obj.get("match") == "exact"
        and obj.get("kind") == "single"
        and isinstance(obj.get("faults"), list)
        and offer_err == ""
    )
    suite.check("GET /cards/offers?name=Sol+Ring matches spec & Offer schema", ok, f"status={st} offers={len(offers)}")

    st, _, raw = suite.req("GET", "/cards/offers?name=Sol+Ring&match=bogus")
    suite.assert_error_shape("GET /cards/offers invalid match returns 400 Error", st, 400, raw)

    st, _, raw = suite.req("POST", "/searches", body={"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False}})
    suite.assert_error_shape("POST /searches without Idempotency-Key returns 400 Error", st, 400, raw)

    idem_key = f"qa-spec-{uuid.uuid4().hex[:12]}"
    st, _, raw = suite.req(
        "POST",
        "/searches",
        body={"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False}, "extra_field": True},
        headers={"Idempotency-Key": idem_key},
    )
    suite.assert_error_shape("POST /searches unknown field (additionalProperties:false) returns 400 Error", st, 400, raw)

    payload = {"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False}}
    st1, _, raw1 = suite.req("POST", "/searches", body=payload, headers={"Idempotency-Key": idem_key})
    s1, _ = parse_json(raw1)
    req_search = {"id", "status", "total", "processed", "found", "not_found", "errors", "created_at", "updated_at"}
    ok1 = st1 == 202 and isinstance(s1, dict) and req_search <= set(s1.keys()) and s1.get("total") == 1
    suite.check("POST /searches returns 202 Search", ok1, f"status={st1} id={s1.get('id') if isinstance(s1, dict) else None}")

    st2, _, raw2 = suite.req("POST", "/searches", body=payload, headers={"Idempotency-Key": idem_key})
    s2, _ = parse_json(raw2)
    suite.check("POST /searches idempotent replay returns same search id", st2 == 202 and isinstance(s2, dict) and s2.get("id") == (s1 or {}).get("id"), f"status={st2}")

    st3, _, raw3 = suite.req(
        "POST",
        "/searches",
        body={"cards": [{"name": "Black Lotus", "quantity": 1}], "options": {"verify_stock": False}},
        headers={"Idempotency-Key": idem_key},
    )
    suite.assert_error_shape("POST /searches same Idempotency-Key different body returns 409 Conflict", st3, 409, raw3)

    search_id = (s1 or {}).get("id")
    if search_id:
        terminal = {"completed", "completed_with_errors", "failed", "cancelled"}
        polled = s1
        deadline = time.time() + 60
        while time.time() < deadline and polled.get("status") not in terminal:
            time.sleep(2)
            pst, _, praw = suite.req("GET", f"/searches/{search_id}")
            pobj, _ = parse_json(praw)
            if pst == 200 and isinstance(pobj, dict):
                polled = pobj
        suite.check("Worker completes queued search end-to-end", polled.get("status") in terminal and polled.get("processed") == 1, f"status={polled.get('status')}")

        rst, _, rraw = suite.req("GET", f"/searches/{search_id}/results?after=0&limit=50")
        robj, _ = parse_json(rraw)
        items = robj.get("items", []) if isinstance(robj, dict) else []
        item_req = {"id", "search_id", "game", "position", "sequence", "original_name", "normalized_name", "quantity", "status", "attempts", "offers"}
        ok_res = (
            rst == 200
            and isinstance(robj, dict)
            and {"search_id", "items", "cursor", "has_more"} <= set(robj.keys())
            and len(items) == 1
            and item_req <= set(items[0].keys())
            and items[0].get("sequence", 0) >= 1
        )
        suite.check("GET /searches/{id}/results matches SearchResults & SearchItem schema", ok_res, f"status={rst} offers={len(items[0].get('offers', [])) if items else 0}")

        item_offers = items[0].get("offers", []) if items else []
        if item_offers:
            oid = item_offers[0]["id"]
            ost, _, oraw = suite.req("GET", f"/offers/{urllib.parse.quote(oid, safe='')}")
            oobj, _ = parse_json(oraw)
            oerr = _check_offer(oobj) if isinstance(oobj, dict) else "not object"
            suite.check("GET /offers/{offer_id} returns cached Offer snapshot", ost == 200 and oerr == "", f"status={ost} {oerr}")

            sst, _, sraw = suite.req("POST", f"/searches/{search_id}/stock", body={"offers": [oid]}, timeout=45)
            sobj, _ = parse_json(sraw)
            soffers = sobj.get("offers", []) if isinstance(sobj, dict) else []
            ok_stock = sst == 200 and len(soffers) == 1 and {"id", "stock_status"} <= set(soffers[0].keys())
            suite.check("POST /searches/{id}/stock returns OfferStock reading", ok_stock, f"status={sst}")

            cst, _, craw = suite.req("POST", f"/searches/{search_id}/checkout", body={"items": [{"offer_id": oid, "quantity": 1}]})
            cobj, _ = parse_json(craw)
            cstores = cobj.get("stores", []) if isinstance(cobj, dict) else []
            ok_chk = cst == 200 and len(cstores) == 1 and {"store", "domain", "mode", "lines"} <= set(cstores[0].keys()) and cstores[0].get("mode") in {"cart", "product_pages"}
            suite.check("POST /searches/{id}/checkout (links only) matches StoreCheckout schema", ok_chk, f"status={cst}")

        xst, _, xraw = suite.req("POST", f"/searches/{search_id}/cancel", headers={"Idempotency-Key": f"qa-cancel-{uuid.uuid4().hex[:8]}"})
        suite.assert_error_shape("POST /searches/{completed_id}/cancel returns 409 Conflict", xst, 409, xraw)

    st, _, raw = suite.req("GET", "/searches/nonexistent-search-qa")
    suite.assert_error_shape("GET /searches/{unknown} returns 404 Error", st, 404, raw)

    st, _, raw = suite.req(
        "POST",
        "/webhooks/woocommerce/example.com/orders",
        body={"id": 999999, "status": "processing"},
        headers={"X-WC-Webhook-Signature": "invalid-signature"},
        auth=False,
    )
    suite.check("POST /webhooks/woocommerce/{domain}/orders rejects bad signature with 401", st == 401 and raw.strip() == "Invalid signature", f"status={st}")
    return suite.summary("SPEC SUMMARY")
