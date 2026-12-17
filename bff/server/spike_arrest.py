"""Spike arrest en memoria (token-bucket acotado) para el BFF público y MCP."""
from __future__ import annotations

from collections import OrderedDict
import contextvars
import json
import math
import os
import threading
import time

from muchi.mtg.ports import SearchRateLimited

current_client_ip: contextvars.ContextVar[str] = contextvars.ContextVar(
    "muchi_client_ip", default="local"
)


def _read_int_env(name: str, default: int) -> int:
    raw = os.getenv(name, "").strip()
    return int(raw) if raw.isdigit() and int(raw) > 0 else default


class TokenBucketPool:
    """Conjunto acotado de cubetas token-bucket con desalojo LRU en memoria O(1)."""

    def __init__(self, max_keys: int = 4096):
        self.max_keys = max_keys
        self._lock = threading.Lock()
        self._buckets: OrderedDict[str, tuple[float, float]] = OrderedDict()

    def reset(self) -> None:
        with self._lock:
            self._buckets.clear()

    def allow(
        self,
        key: str,
        burst: int,
        per_minute: float,
        now: float | None = None,
    ) -> tuple[bool, int]:
        ts = time.monotonic() if now is None else now
        rate_per_sec = max(per_minute / 60.0, 0.001)
        with self._lock:
            entry = self._buckets.pop(key, None)
            if entry is None:
                tokens = float(burst)
            else:
                prev_tokens, prev_ts = entry
                elapsed = max(0.0, ts - prev_ts)
                tokens = min(float(burst), prev_tokens + elapsed * rate_per_sec)

            if tokens >= 1.0:
                self._buckets[key] = (tokens - 1.0, ts)
                if len(self._buckets) > self.max_keys:
                    self._buckets.popitem(last=False)
                return True, 0

            self._buckets[key] = (tokens, ts)
            if len(self._buckets) > self.max_keys:
                self._buckets.popitem(last=False)
            retry_after = max(1, math.ceil((1.0 - tokens) / rate_per_sec))
            return False, retry_after


def read_scope_ip(scope: dict) -> str:
    """Extrae la IP del cliente desde `X-Forwarded-For` o el socket ASGI."""
    for raw_name, raw_val in scope.get("headers", ()):
        if raw_name.lower() == b"x-forwarded-for":
            first = raw_val.decode("latin1", errors="ignore").split(",", 1)[0].strip()
            if first:
                return first[:64]
    client = scope.get("client")
    if client and client[0]:
        return str(client[0])[:64]
    return "local"


def is_heavy_write_route(method: str, path: str) -> bool:
    """Identifica rutas que encolan búsquedas o golpean tiendas aguas arriba."""
    if method != "POST":
        return False
    if path == "/api/searches":
        return True
    return path.startswith("/api/searches/") and (
        path.endswith("/stock") or path.endswith("/orders/links")
    )


class SpikeArrest:
    """Separa presupuesto de lecturas y presupuesto de creación/stock por IP e instancia."""

    def __init__(
        self,
        read_burst: int | None = None,
        read_rpm: int | None = None,
        read_global_burst: int | None = None,
        read_global_rpm: int | None = None,
        search_burst: int | None = None,
        search_rpm: int | None = None,
        search_global_burst: int | None = None,
        search_global_rpm: int | None = None,
        max_keys: int = 4096,
    ):
        self.read_burst = read_burst or _read_int_env("MUCHI_SPIKE_READ_BURST", 150)
        self.read_rpm = read_rpm or _read_int_env("MUCHI_SPIKE_READ_RPM", 300)
        self.read_global_burst = read_global_burst or _read_int_env("MUCHI_SPIKE_READ_GLOBAL_BURST", 400)
        self.read_global_rpm = read_global_rpm or _read_int_env("MUCHI_SPIKE_READ_GLOBAL_RPM", 900)
        self.search_burst = search_burst or _read_int_env("MUCHI_SPIKE_SEARCH_BURST", 10)
        self.search_rpm = search_rpm or _read_int_env("MUCHI_SPIKE_SEARCH_RPM", 15)
        self.search_global_burst = search_global_burst or _read_int_env("MUCHI_SPIKE_SEARCH_GLOBAL_BURST", 30)
        self.search_global_rpm = search_global_rpm or _read_int_env("MUCHI_SPIKE_SEARCH_GLOBAL_RPM", 60)
        self.pool = TokenBucketPool(max_keys=max_keys)

    def enabled(self) -> bool:
        return os.getenv("MUCHI_SPIKE_ARREST", "1").strip().lower() not in {"0", "false", "no"}

    def reset(self) -> None:
        self.pool.reset()

    def allow_request(self, ip: str, heavy: bool = False, now: float | None = None) -> tuple[bool, int]:
        if not self.enabled():
            return True, 0
        if heavy:
            ok_ip, wait_ip = self.pool.allow(f"s:{ip}", self.search_burst, self.search_rpm, now=now)
            if not ok_ip:
                return False, wait_ip
            ok_g, wait_g = self.pool.allow("s:*", self.search_global_burst, self.search_global_rpm, now=now)
            if not ok_g:
                return False, wait_g
        ok_ip, wait_ip = self.pool.allow(f"r:{ip}", self.read_burst, self.read_rpm, now=now)
        if not ok_ip:
            return False, wait_ip
        return self.pool.allow("r:*", self.read_global_burst, self.read_global_rpm, now=now)

    def require_search_quota(self, ip: str | None = None, now: float | None = None) -> None:
        """Aplica la cuota de creación de búsquedas desde herramientas MCP."""
        if not self.enabled():
            return
        resolved_ip = ip or current_client_ip.get()
        ok_ip, wait_ip = self.pool.allow(f"s:{resolved_ip}", self.search_burst, self.search_rpm, now=now)
        if not ok_ip:
            raise SearchRateLimited(
                f"Demasiadas búsquedas seguidas; reintenta en {wait_ip} s.",
                retry_after=wait_ip,
            )
        ok_g, wait_g = self.pool.allow("s:*", self.search_global_burst, self.search_global_rpm, now=now)
        if not ok_g:
            raise SearchRateLimited(
                f"Servicio con alta demanda; reintenta en {wait_g} s.",
                retry_after=wait_g,
            )


default_spike_arrest = SpikeArrest()


class SpikeArrestMiddleware:
    """Frena ráfagas abusivas en `/api/*` y `/mcp/*` antes de llegar a la API Go."""

    def __init__(self, inner, limiter: SpikeArrest = default_spike_arrest):
        self.inner = inner
        self.limiter = limiter

    async def __call__(self, scope, receive, send):
        if scope["type"] != "http":
            return await self.inner(scope, receive, send)

        path = scope.get("path", "")
        method = scope.get("method", "GET").upper()
        ip = read_scope_ip(scope)
        token = current_client_ip.set(ip)
        try:
            is_dynamic = (path.startswith("/api/") and path != "/api/health") or (
                path == "/mcp" or path.startswith("/mcp/")
            )
            if is_dynamic:
                allowed, retry_after = self.limiter.allow_request(
                    ip, heavy=is_heavy_write_route(method, path)
                )
                if not allowed:
                    payload = json.dumps(
                        {
                            "detail": "Demasiadas solicitudes; intenta de nuevo en unos segundos.",
                            "retriable": True,
                        }
                    ).encode("utf-8")
                    await send(
                        {
                            "type": "http.response.start",
                            "status": 429,
                            "headers": [
                                (b"content-type", b"application/json"),
                                (b"retry-after", str(retry_after).encode("ascii")),
                            ],
                        }
                    )
                    await send({"type": "http.response.body", "body": payload})
                    return
            await self.inner(scope, receive, send)
        finally:
            current_client_ip.reset(token)
