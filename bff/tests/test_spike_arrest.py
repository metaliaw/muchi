"""Pruebas de spike arrest por IP e instancia en BFF y MCP."""
from __future__ import annotations

from fastapi.testclient import TestClient
import pytest

from muchi.mtg import cast as muchi_cast
from muchi.mtg.ports import SearchRateLimited
from muchi.mtg.search import SearchState
from server import main
from server.spike_arrest import SpikeArrest, TokenBucketPool, default_spike_arrest


def test_token_bucket_pool_refills_and_bounds_memory():
    pool = TokenBucketPool(max_keys=3)
    assert pool.allow("ip-1", burst=2, per_minute=60, now=0.0) == (True, 0)
    assert pool.allow("ip-1", burst=2, per_minute=60, now=0.0) == (True, 0)
    ok, retry = pool.allow("ip-1", burst=2, per_minute=60, now=0.0)
    assert ok is False and retry == 1

    # Tras 1 segundo a 60/min se recarga 1 token completo.
    assert pool.allow("ip-1", burst=2, per_minute=60, now=1.0) == (True, 0)

    for idx in range(10):
        pool.allow(f"ip-flood-{idx}", burst=2, per_minute=60, now=2.0)
    assert len(pool._buckets) == 3


def test_bff_spike_arrest_throttles_burst_per_ip_and_keeps_health_open(monkeypatch):
    class DummySearches:
        def create_search(self, *args, **kwargs):
            return SearchState("s-1", "queued", 1, 0, 0, 0, "", "magic")

    bundle = type("FakeCast", (), {"searches": DummySearches()})()
    monkeypatch.setattr(muchi_cast, "build_cast", lambda: bundle)
    monkeypatch.setattr(default_spike_arrest, "search_burst", 2)
    monkeypatch.setattr(default_spike_arrest, "search_rpm", 6)

    http = TestClient(main.app)
    headers_a = {"X-Forwarded-For": "203.0.113.10, 10.0.0.1"}
    headers_b = {"X-Forwarded-For": "203.0.113.99"}

    for idx in range(2):
        res = http.post(
            "/api/searches",
            headers=headers_a,
            json={"text": "1 Sol Ring", "key": f"idem-key-a-{idx}"},
        )
        assert res.status_code == 200

    blocked = http.post(
        "/api/searches",
        headers=headers_a,
        json={"text": "1 Sol Ring", "key": "idem-key-a-blocked"},
    )
    assert blocked.status_code == 429
    assert int(blocked.headers["retry-after"]) >= 1
    assert blocked.headers["x-content-type-options"] == "nosniff"
    assert blocked.json()["retriable"] is True

    # Otra IP y /api/health siguen operativos.
    other_ip = http.post(
        "/api/searches",
        headers=headers_b,
        json={"text": "1 Sol Ring", "key": "idem-key-b-ok"},
    )
    assert other_ip.status_code == 200
    assert http.get("/api/health", headers=headers_a).status_code == 200


def test_bff_maps_upstream_429_to_http_429_with_retry_after(monkeypatch):
    class ThrottledSearches:
        def read_sources(self):
            raise SearchRateLimited("API ocupada", retry_after=7)

    bundle = type("FakeCast", (), {"searches": ThrottledSearches()})()
    monkeypatch.setattr(muchi_cast, "build_cast", lambda: bundle)

    http = TestClient(main.app)
    res = http.get("/api/sources")
    assert res.status_code == 429
    assert res.headers["retry-after"] == "7"
    assert res.json()["retriable"] is True


def test_spike_arrest_mcp_search_quota_raises_rate_limited():
    limiter = SpikeArrest(search_burst=1, search_rpm=6, search_global_burst=5, search_global_rpm=30)
    limiter.require_search_quota(ip="198.51.100.7", now=0.0)
    with pytest.raises(SearchRateLimited) as exc:
        limiter.require_search_quota(ip="198.51.100.7", now=0.0)
    assert exc.value.retry_after >= 1
