"""Non-destructive OWASP API security probes for MUCHI."""

import urllib.parse


def run(suite):
    protected = [
        ("GET", "/health/sources"),
        ("GET", "/supported-games"),
        ("GET", "/stores"),
        ("POST", "/stores/x/inventory/refresh"),
        ("GET", "/cards/metadata?name=Sol+Ring"),
        ("GET", "/cards/autocomplete?name=Sol"),
        ("GET", "/cards/canonical-name?name=Sol+Ring"),
        ("GET", "/cards/offers?name=Sol+Ring"),
        ("POST", "/searches"),
        ("GET", "/searches/search_fake"),
        ("GET", "/searches/search_fake/results"),
        ("POST", "/searches/search_fake/stock"),
        ("POST", "/searches/search_fake/checkout"),
        ("POST", "/searches/search_fake/orders"),
        ("GET", "/searches/search_fake/orders/ord_fake"),
        ("POST", "/searches/search_fake/orders/links"),
        ("POST", "/searches/search_fake/orders/ord_fake/report"),
        ("POST", "/searches/search_fake/cancel"),
        ("GET", "/offers/offer_fake"),
    ]
    unauth_ok = 0
    for method, path in protected:
        st, _, _ = suite.req(method, path, auth=False)
        if st == 401:
            unauth_ok += 1
    suite.check("OWASP API2 unauthenticated routes reject with 401", unauth_ok == len(protected), f"{unauth_ok}/{len(protected)}")

    for label, hdr in [
        ("bare Bearer", {"Authorization": "Bearer "}),
        ("lowercase bearer", {"Authorization": f"bearer {suite.token}"}),
        ("Token scheme", {"Authorization": f"Token {suite.token}"}),
        ("leading space", {"Authorization": f"Bearer  {suite.token}"}),
        ("null byte prefix", {"Authorization": f"Bearer \x00{suite.token}"}),
    ]:
        st, _, _ = suite.req("GET", "/supported-games", headers=hdr, auth=False)
        suite.check(f"OWASP API2 rejects malformed auth ({label})", st in {400, 401}, f"status={st}")

    for label, method, path, auth, hdr in [
        ("health", "GET", "/health", False, {}),
        ("supported-games", "GET", "/supported-games", True, {}),
        ("unauthorized", "GET", "/supported-games", False, {}),
        ("cors-preflight", "OPTIONS", "/searches", False, {"Origin": "https://evil.example", "Access-Control-Request-Method": "POST"}),
    ]:
        st, hdrs, _ = suite.req(method, path, auth=auth, headers=hdr)
        lower = {k.lower(): v for k, v in hdrs.items()}
        ok = (
            lower.get("x-content-type-options") == "nosniff"
            and lower.get("x-frame-options") == "DENY"
            and lower.get("cache-control") == "no-store"
            and lower.get("access-control-allow-origin") is None
        )
        suite.check(f"OWASP API8 defensive headers & no CORS leak ({label})", ok, f"status={st}")

    st, hdrs, _ = suite.req("GET", "/supported-games", headers={"X-Request-ID": "<script>alert(1)</script>"})
    lower = {k.lower(): v for k, v in hdrs.items()}
    rid = lower.get("x-request-id", "")
    suite.check("OWASP API8 sanitizes unsafe X-Request-ID", st == 200 and rid.startswith("req_") and "<script>" not in rid, f"x-request-id={rid!r}")

    st, _, raw = suite.req("GET", "/cards/offers?name=" + urllib.parse.quote("<img src=x onerror=alert(1)>"))
    suite.assert_error_shape("OWASP Injection/API4 rejects XSS card name immediately with 400", st, 400, raw)

    big_json = ('{"cards":[{"name":"' + ("A" * (1200 * 1024)) + '","quantity":1}],"options":{"verify_stock":false}}').encode("utf-8")
    st, _, raw = suite.req("POST", "/searches", body=big_json, headers={"Idempotency-Key": "owasp-big-1"})
    suite.assert_error_shape("OWASP API4 rejects >1MiB search body with 400", st, 400, raw)

    big_wh = ("x" * (1200 * 1024)).encode("utf-8")
    st, _, _ = suite.req("POST", "/webhooks/woocommerce/example.com/orders", body=big_wh, headers={"X-WC-Webhook-Signature": "bad"}, auth=False)
    suite.check("OWASP API4 rejects >1MiB webhook body without 5xx", st == 401, f"status={st}")

    st, _, raw = suite.req("POST", "/searches/search_fake/stock", body={"offers": ["http://169.254.169.254/latest/meta-data/"]})
    suite.assert_error_shape("OWASP API7 SSRF URL in /stock rejected cleanly", st, 404, raw)

    st, _, raw = suite.req("POST", "/searches/search_fake/checkout", body={"items": [{"offer_id": "http://127.0.0.1:8080/internal", "quantity": 1}]})
    suite.assert_error_shape("OWASP API7 SSRF URL in /checkout rejected cleanly", st, 404, raw)

    for path in ["/.env", "/config/stores.yaml", "/openapi.yaml", "/v1/../openapi.yaml"]:
        st, _, _ = suite.req("GET", path)
        suite.check(f"OWASP API8 config path inaccessible ({path})", st in {400, 404}, f"status={st}")

    st, _, raw = suite.req("POST", "/stores/nonexistent.example/inventory/refresh")
    suite.assert_error_shape("OWASP API5 BFLA admin refresh rejects ordinary caller token with 401", st, 401, raw)
    if suite.admin_token:
        st, _, raw = suite.req("POST", "/stores/nonexistent.example/inventory/refresh", headers={"Authorization": f"Bearer {suite.admin_token}"})
        suite.assert_error_shape("OWASP API5 accepts MUCHI_ADMIN_TOKEN on admin refresh", st, 404, raw)

    return suite.summary("OWASP SUMMARY")
