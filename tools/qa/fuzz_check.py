"""Reproducible seeded contract fuzzing for MUCHI API."""

import random
import urllib.parse
import uuid


def _rand_str(rng, length):
    alphabet = "abcXYZ0129 !@#$%^&*()[]{}/\\<>\"'áéíóúñ"
    return "".join(rng.choice(alphabet) for _ in range(length))


def run(suite, seed=20261217):
    rng = random.Random(seed)

    bad_bodies = [
        ("empty body", ""),
        ("truncated json", '{"cards":[{"name":"Sol Ring"'),
        ("trailing json", '{"cards":[{"name":"Sol Ring","quantity":1}],"options":{"verify_stock":false}}{}'),
        ("null root", "null"),
        ("array root", "[]"),
        ("empty cards", {"cards": [], "options": {"verify_stock": False}}),
        ("501 cards (>maxItems 500)", {"cards": [{"name": "Sol Ring", "quantity": 1}] * 501, "options": {"verify_stock": False}}),
        ("blank card name", {"cards": [{"name": "   ", "quantity": 1}], "options": {"verify_stock": False}}),
        ("qty 0", {"cards": [{"name": "Sol Ring", "quantity": 0}], "options": {"verify_stock": False}}),
        ("qty -1", {"cards": [{"name": "Sol Ring", "quantity": -1}], "options": {"verify_stock": False}}),
        ("qty 100 (>99)", {"cards": [{"name": "Sol Ring", "quantity": 100}], "options": {"verify_stock": False}}),
        ("qty float", '{"cards":[{"name":"Sol Ring","quantity":1.5}],"options":{"verify_stock":false}}'),
        ("qty string", '{"cards":[{"name":"Sol Ring","quantity":"1"}],"options":{"verify_stock":false}}'),
        ("unknown game", {"game": "MAGIC", "cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False}}),
        ("unknown match", {"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False, "match": "regex"}}),
        ("unknown kind", {"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False, "kind": "booster"}}),
        ("extra root field", {"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False}, "extra": 1}),
        ("extra card field", {"cards": [{"name": "Sol Ring", "quantity": 1, "foil": True}], "options": {"verify_stock": False}}),
        ("extra option field", {"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False, "fast": True}}),
        ("verify_stock string", '{"cards":[{"name":"Sol Ring","quantity":1}],"options":{"verify_stock":"false"}}'),
    ]
    for label, body in bad_bodies:
        st, _, raw = suite.req("POST", "/searches", body=body, headers={"Idempotency-Key": f"fuzz-{uuid.uuid4().hex[:10]}"})
        suite.assert_error_shape(f"FUZZ POST /searches ({label})", st, 400, raw)

    for label, hdr in [("whitespace key", "   \t  "), ("129-char key (>128)", "k" * 129)]:
        st, _, raw = suite.req(
            "POST",
            "/searches",
            body={"cards": [{"name": "Sol Ring", "quantity": 1}], "options": {"verify_stock": False}},
            headers={"Idempotency-Key": hdr},
        )
        suite.assert_error_shape(f"FUZZ POST /searches Idempotency-Key ({label})", st, 400, raw)

    fuzz_strings = [
        "Sol (",
        "a/b/c",
        ".*+?^${}()|[]\\",
        "Pokémon 🔥 Ñandú",
        "x" * 300,
        "' OR '1'='1",
        "<script>alert(1)</script>",
        "   ",
    ]
    for val in fuzz_strings:
        q = urllib.parse.urlencode({"name": val})
        st, _, raw = suite.req("GET", f"/cards/autocomplete?{q}")
        suite.assert_no_5xx(f"FUZZ GET /cards/autocomplete name={val[:24]!r}", st, {200, 400}, raw)

        st, _, raw = suite.req("GET", f"/cards/canonical-name?{q}")
        suite.assert_no_5xx(f"FUZZ GET /cards/canonical-name name={val[:24]!r}", st, {200, 400, 404}, raw)

        st, _, raw = suite.req("GET", f"/cards/metadata?{q}")
        suite.assert_no_5xx(f"FUZZ GET /cards/metadata name={val[:24]!r}", st, {200, 400, 404}, raw)

    for label, path, allowed in [
        ("metadata invalid foil", "/cards/metadata?name=Sol+Ring&foil=maybe", {200}),
        ("metadata unknown game", "/cards/metadata?game=bogus&name=Sol", {400, 404}),
        ("autocomplete unknown game", "/cards/autocomplete?game=bogus&name=Sol", {400, 404}),
        ("canonical-name unknown game", "/cards/canonical-name?game=bogus&name=Sol", {400, 404}),
        ("offers unknown game", "/cards/offers?game=bogus&name=Sol", {400}),
        ("offers invalid kind", "/cards/offers?name=Sol&kind=box", {400}),
        ("supported-games uppercase kind", "/supported-games?kind=SEALED", {400}),
        ("results negative after", "/searches/search_fake/results?after=-1", {400}),
        ("results non-int after", "/searches/search_fake/results?after=abc", {400}),
        ("results limit 0", "/searches/search_fake/results?limit=0", {400}),
        ("results limit 101", "/searches/search_fake/results?limit=101", {400}),
        ("results limit non-int", "/searches/search_fake/results?limit=NaN", {400}),
    ]:
        st, _, raw = suite.req("GET", path)
        suite.assert_no_5xx(f"FUZZ GET {label}", st, allowed, raw)

    for label, path, body, hdrs in [
        ("stock empty offers", "/searches/search_fake/stock", {"offers": []}, None),
        ("stock 51 offers", "/searches/search_fake/stock", {"offers": ["id"] * 51}, None),
        ("stock extra field", "/searches/search_fake/stock", {"offers": ["id"], "x": 1}, None),
        ("stock broken json", "/searches/search_fake/stock", "{bad", None),
        ("checkout empty items", "/searches/search_fake/checkout", {"items": []}, None),
        ("checkout qty 0", "/searches/search_fake/checkout", {"items": [{"offer_id": "x", "quantity": 0}]}, None),
        ("checkout qty 100", "/searches/search_fake/checkout", {"items": [{"offer_id": "x", "quantity": 100}]}, None),
        ("checkout shipping missing country", "/searches/search_fake/checkout", {"items": [{"offer_id": "x", "quantity": 1}], "shipping": {}}, None),
        ("checkout extra shipping field", "/searches/search_fake/checkout", {"items": [{"offer_id": "x", "quantity": 1}], "shipping": {"country": "CL", "zip": "1"}}, None),
        ("orders missing idempotency", "/searches/search_fake/orders", {"items": [{"offer_id": "x", "quantity": 1}], "shipping": {"country": "CL"}}, None),
        ("orders empty items", "/searches/search_fake/orders", {"items": [], "shipping": {"country": "CL"}}, {"Idempotency-Key": "k1"}),
        ("orders links empty items", "/searches/search_fake/orders/links", {"items": []}, {"Idempotency-Key": "k2"}),
        ("report empty store_order", "/searches/search_fake/orders/ord_1/report", {"store_order": "  "}, None),
        ("report 65-char store_order", "/searches/search_fake/orders/ord_1/report", {"store_order": "x" * 65}, None),
        ("report non-string store_order", "/searches/search_fake/orders/ord_1/report", '{"store_order":123}', None),
    ]:
        st, _, raw = suite.req("POST", path, body=body, headers=hdrs)
        suite.assert_error_shape(f"FUZZ POST {label}", st, 400, raw)

    for label, seg in [("dotdot", ".."), ("slash", "a%2Fb"), ("space", "unknown%20id"), ("long", "x" * 200)]:
        st, _, raw = suite.req("GET", f"/offers/{seg}")
        if seg == "..":
            suite.check(f"FUZZ GET /offers/{label}", st in {400, 404} and st < 500, f"status={st}")
        else:
            suite.assert_error_shape(f"FUZZ GET /offers/{label}", st, 404, raw)

        st, _, raw = suite.req("GET", f"/searches/{seg}")
        if seg == "..":
            suite.check(f"FUZZ GET /searches/{label}", st in {400, 404} and st < 500, f"status={st}")
        elif seg == "a%2Fb":
            suite.assert_error_shape(f"FUZZ GET /searches/{label}", st, 400, raw)
        else:
            suite.assert_error_shape(f"FUZZ GET /searches/{label}", st, 404, raw)

    for i in range(25):
        choice = i % 3
        if choice == 0:
            mutated = rng.choice([
                {"cards": rng.choice([None, 123, "Sol", [{"name": _rand_str(rng, 8), "quantity": rng.randint(-50, 0)}]]), "options": {"verify_stock": rng.choice([True, False, "yes"])}},
                {"game": _rand_str(rng, 6), "cards": [{"name": "Sol", "quantity": 1}], "options": {"verify_stock": False}},
                _rand_str(rng, 30),
            ])
            st, _, raw = suite.req("POST", "/searches", body=mutated, headers={"Idempotency-Key": f"rfuzz-{i}-{seed}"})
            suite.assert_error_shape(f"FUZZ RANDOM #{i} POST /searches", st, 400, raw)
        elif choice == 1:
            q = urllib.parse.urlencode({"game": rng.choice(["magic", _rand_str(rng, 5)]), "name": _rand_str(rng, rng.randint(1, 24)), "language": rng.choice(["", "es", "en", _rand_str(rng, 4)])})
            st, _, raw = suite.req("GET", f"/cards/autocomplete?{q}")
            suite.assert_no_5xx(f"FUZZ RANDOM #{i} GET /cards/autocomplete", st, {200, 400, 404}, raw)
        else:
            st, _, raw = suite.req(
                "POST",
                f"/webhooks/woocommerce/{urllib.parse.quote(_rand_str(rng, 8), safe='')}/orders",
                body=_rand_str(rng, 40),
                headers={"X-WC-Webhook-Signature": _rand_str(rng, 24)},
                auth=False,
            )
            suite.check(f"FUZZ RANDOM #{i} POST webhook", st in {400, 401, 503} and st < 500, f"status={st}")

    return suite.summary(f"FUZZ SUMMARY (seed={seed})")
