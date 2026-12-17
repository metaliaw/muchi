"""Black-box contract, fuzzing, and OWASP QA checks for MUCHI BFF (muchi-web)."""

import os
import time
import urllib.parse
import uuid

from http_client import parse_json


def _has_security_headers(hdrs, require_no_store=True):
    lower = {k.lower(): v for k, v in hdrs.items()}
    ok = (
        lower.get("x-content-type-options") == "nosniff"
        and lower.get("x-frame-options") == "DENY"
        and lower.get("referrer-policy") == "no-referrer"
    )
    if require_no_store:
        ok = ok and lower.get("cache-control") == "no-store"
    return ok


def run(suite, expect_production=None):
    if expect_production is None:
        expect_production = not suite.base.startswith(("http://127.0.0.1", "http://localhost"))

    # 1. SPA root HTML & security headers
    st, hdrs, raw = suite.req("GET", "/", auth=False, headers={"Accept": "text/html"})
    suite.check(
        "BFF GET / returns HTML with security headers",
        st == 200 and "<html" in raw.lower() and _has_security_headers(hdrs, require_no_store=False),
        f"status={st}",
    )

    # 2. Health, Config & secret non-exposure
    st, hdrs, raw = suite.req("GET", "/api/health", auth=False)
    obj, _ = parse_json(raw)
    suite.check(
        "BFF GET /api/health returns 200 & security headers",
        st == 200 and obj == {"status": "ok"} and _has_security_headers(hdrs),
        f"status={st}",
    )

    st, _, raw = suite.req("GET", "/api/config", auth=False)
    obj, _ = parse_json(raw)
    ok_cfg = (
        st == 200
        and isinstance(obj, dict)
        and {"limits", "poll_seconds", "muchi_dolar", "socials"} <= set(obj.keys())
        and "token" not in raw.lower()
    )
    suite.check("BFF GET /api/config returns settings without tokens", ok_cfg, f"status={st}")

    # 3. Docs exposure in production & sensitive path traversal
    for doc_path in ("/api/docs", "/api/openapi.json"):
        st, _, _ = suite.req("GET", doc_path, auth=False)
        want = 404 if expect_production else 200
        suite.check(f"BFF {doc_path} status={want} (prod={expect_production})", st == want, f"status={st}")

    for leak_path in ("/bff/.env", "/../.env", "/config/stores.yaml"):
        st, _, raw = suite.req("GET", leak_path, auth=False)
        suite.check(
            f"BFF {leak_path} never leaks secrets",
            st < 500 and "MUCHI_API_TOKEN" not in raw,
            f"status={st}",
        )

    # 4. Catalogue endpoints
    st, _, raw = suite.req("GET", "/api/supported-games", auth=False)
    obj, _ = parse_json(raw)
    suite.check("BFF GET /api/supported-games returns games", st == 200 and isinstance(obj, dict) and len(obj.get("games", [])) > 0, f"status={st}")

    st, _, _ = suite.req("GET", "/api/supported-games?kind=bogus", auth=False)
    suite.check("BFF GET /api/supported-games?kind=bogus rejects 422", st == 422, f"status={st}")

    st, _, raw = suite.req("GET", "/api/sources", auth=False)
    obj, _ = parse_json(raw)
    suite.check("BFF GET /api/sources returns sources", st == 200 and isinstance(obj, dict) and len(obj.get("sources", [])) > 0, f"status={st}")

    # 5. Cards & aligned 400 / 404 mapping + injection fuzz
    st, _, raw = suite.req("GET", "/api/card/autocomplete?game=magic&name=Sol", auth=False)
    obj, _ = parse_json(raw)
    suite.check("BFF GET /api/card/autocomplete?name=Sol returns suggestions", st == 200 and isinstance(obj, dict) and len(obj.get("suggestions", [])) > 0, f"status={st}")

    st, _, raw = suite.req("GET", "/api/card/metadata?game=magic&name=Sol+Ring", auth=False)
    obj, _ = parse_json(raw)
    suite.check("BFF GET /api/card/metadata?name=Sol+Ring returns metadata", st == 200 and isinstance(obj, dict) and bool(obj.get("name")), f"status={st}")

    st, _, _ = suite.req("GET", "/api/card/metadata?game=magic&name=" + urllib.parse.quote("Sol ("), auth=False)
    suite.check("BFF GET /api/card/metadata unknown/ambiguous card returns 404", st == 404, f"status={st}")

    st, _, raw = suite.req("GET", "/api/card?game=magic&name=Anillo+Solar&language=es", auth=False)
    obj, _ = parse_json(raw)
    suite.check("BFF GET /api/card translates Spanish card name", st == 200 and isinstance(obj, dict) and obj.get("canonical_name") == "Sol Ring", f"status={st}")

    st, _, _ = suite.req("GET", "/api/card?game=magic&name=zzzzunknowncardqa999", auth=False)
    suite.check("BFF GET /api/card unknown card returns 404", st == 404, f"status={st}")

    for ep in ("/api/card", "/api/card/metadata", "/api/card/autocomplete"):
        st, _, _ = suite.req("GET", f"{ep}?game=magic&name=" + urllib.parse.quote("<script>alert(1)</script>"), auth=False)
        suite.check(f"BFF FUZZ {ep} <script> returns 400 (never 5xx/409)", st == 400, f"status={st}")

        st, _, _ = suite.req("GET", f"{ep}?game=magic&name=" + urllib.parse.quote("' OR '1'='1"), auth=False)
        suite.check(f"BFF FUZZ {ep} SQLi payload returns 400", st == 400, f"status={st}")

        st, _, _ = suite.req("GET", f"{ep}?game=magic&name=" + ("x" * 201), auth=False)
        suite.check(f"BFF FUZZ {ep} >200 chars returns 422", st == 422, f"status={st}")

    # 6. Strict body validation (extra="forbid") & path ID validation
    st, _, _ = suite.req(
        "POST",
        "/api/decklist",
        body={"text": "1 Sol Ring", "key": "qa-deck-key-123", "extra": 1},
        auth=False,
    )
    suite.check("BFF POST /api/decklist rejects extra field (422)", st == 422, f"status={st}")

    st, _, _ = suite.req(
        "POST",
        "/api/searches",
        body={"text": "1 Sol Ring", "key": "qa-search-key-123", "extra": 1},
        auth=False,
    )
    suite.check("BFF POST /api/searches rejects extra field (422)", st == 422, f"status={st}")

    for label, seg, allowed in [
        ("reserved", "__reserved__", {400}),
        ("space", "%20", {400}),
        ("long", "x" * 129, {400}),
        ("slash", "a%2Fb", {400, 404}),
        ("unknown", "nonexistent-search-qa", {410}),
    ]:
        st, _, _ = suite.req("GET", f"/api/searches/{seg}", auth=False)
        suite.check(f"BFF GET /api/searches/{label} -> {sorted(allowed)}", st in allowed, f"status={st}")

    # 7. Chained live search + cart through BFF (non-destructive)
    idem = f"qa-bff-{uuid.uuid4().hex[:10]}"
    st, _, raw = suite.req(
        "POST",
        "/api/searches",
        body={"text": "1 Sol Ring", "game": "magic", "match": "exact", "kind": "single", "key": idem},
        auth=False,
    )
    obj, _ = parse_json(raw)
    sid = obj.get("state", {}).get("id") if isinstance(obj, dict) else None
    suite.check("BFF POST /api/searches creates search", st == 200 and bool(sid), f"status={st} id={sid}")

    if sid:
        polled = {}
        deadline = time.time() + 60
        while time.time() < deadline and not polled.get("state", {}).get("done"):
            time.sleep(2)
            pst, _, praw = suite.req("GET", f"/api/searches/{sid}", auth=False)
            pobj, _ = parse_json(praw)
            if pst == 200 and isinstance(pobj, dict):
                polled = pobj
        suite.check("BFF polls search until done=true", bool(polled.get("state", {}).get("done")), f"state={polled.get('state')}")

        cst, _, craw = suite.req("GET", f"/api/searches/{sid}/cart?shipping=4000", auth=False)
        cobj, _ = parse_json(craw)
        suite.check("BFF GET /api/searches/{id}/cart builds cart plan", cst == 200 and isinstance(cobj, dict) and "stores" in cobj, f"status={cst}")

        xst, _, _ = suite.req("POST", f"/api/searches/{sid}/cancel", body={"key": f"cancel-{idem}"}, auth=False)
        suite.check("BFF POST /api/searches/{completed_id}/cancel returns 409 (no 5xx)", xst in {200, 409} and xst < 500, f"status={xst}")

    # 8. Order links / report extra-field boundaries (non-mutating)
    st, _, _ = suite.req("POST", "/api/searches/abc/orders/links", body={"items": [], "key": "qa-order-key-123"}, auth=False)
    suite.check("BFF POST /orders/links empty items rejected (422)", st == 422, f"status={st}")

    st, _, _ = suite.req("POST", "/api/searches/abc/orders/order-1/report", body={"store_order": ""}, auth=False)
    suite.check("BFF POST /orders/{id}/report blank store_order rejected (422)", st == 422, f"status={st}")

    return suite.summary("BFF QA SUMMARY")
