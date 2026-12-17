"""Shared HTTP client and assertions for MUCHI black-box QA suites."""

import json
import os
import pathlib
import sys
import urllib.error
import urllib.request


def _load_backend_dotenv():
    env_path = pathlib.Path(__file__).resolve().parents[2] / "backend" / ".env"
    if not env_path.is_file():
        return {}
    values = {}
    for line in env_path.read_text(encoding="utf-8", errors="replace").splitlines():
        stripped = line.strip()
        if not stripped or stripped.startswith("#") or "=" not in stripped:
            continue
        key, val = stripped.split("=", 1)
        values[key.strip()] = val.strip().strip('"').strip("'")
    return values


def load_config(require_token=True):
    dotenv = _load_backend_dotenv()
    base = (os.environ.get("MUCHI_API_URL") or dotenv.get("MUCHI_API_URL") or "http://127.0.0.1:8080/v1").rstrip("/")
    bff_base = (os.environ.get("MUCHI_BFF_URL") or dotenv.get("MUCHI_BFF_URL") or "https://muchi-507614.web.app").rstrip("/")
    token = (os.environ.get("MUCHI_API_TOKEN") or dotenv.get("MUCHI_API_TOKEN") or "").strip()
    admin_token = (os.environ.get("MUCHI_ADMIN_TOKEN") or dotenv.get("MUCHI_ADMIN_TOKEN") or "").strip()
    if require_token and not token:
        print("FATAL: MUCHI_API_TOKEN missing (set env var or backend/.env)", file=sys.stderr)
        sys.exit(2)
    return base, bff_base, token, admin_token


def parse_json(raw):
    try:
        return json.loads(raw), None
    except Exception as exc:
        return None, str(exc)


class Suite:
    """Collects pass/fail results against one target MUCHI API URL."""

    def __init__(self, base, token, admin_token=""):
        self.base = base
        self.token = token
        self.admin_token = admin_token
        self.results = []

    def req(self, method, path, body=None, headers=None, auth=True, timeout=30):
        hdrs = {"Accept": "application/json"}
        if auth:
            hdrs["Authorization"] = f"Bearer {self.token}"
        data = None
        if body is not None:
            if isinstance(body, (dict, list)):
                data = json.dumps(body).encode("utf-8")
                hdrs["Content-Type"] = "application/json"
            elif isinstance(body, bytes):
                data = body
                hdrs["Content-Type"] = "application/json"
            else:
                data = str(body).encode("utf-8")
                hdrs["Content-Type"] = "application/json"
        if headers:
            hdrs.update(headers)
        request = urllib.request.Request(f"{self.base}{path}", data=data, headers=hdrs, method=method)
        try:
            with urllib.request.urlopen(request, timeout=timeout) as resp:
                raw = resp.read().decode("utf-8", errors="replace")
                return resp.status, dict(resp.headers), raw
        except urllib.error.HTTPError as err:
            raw = err.read().decode("utf-8", errors="replace")
            return err.code, dict(err.headers), raw

    def check(self, name, cond, detail=""):
        self.results.append((name, bool(cond), detail))
        mark = "PASS" if cond else "FAIL"
        print(f"[{mark}] {name}" + (f" — {detail}" if detail else ""))

    def assert_error_shape(self, name, status, want_status, raw):
        allowed = want_status if isinstance(want_status, (set, tuple, list)) else {want_status}
        if status >= 500:
            self.check(name, False, f"5xx server error status={status} body={raw[:160]}")
            return
        obj, err = parse_json(raw)
        if err or not isinstance(obj, dict):
            self.check(name, False, f"status={status} non-JSON body={raw[:160]}")
            return
        req_fields = {"code", "message", "request_id"}
        missing = req_fields - set(obj.keys())
        ok = (
            status in allowed
            and not missing
            and all(isinstance(obj[k], str) and obj[k] != "" for k in req_fields)
        )
        self.check(name, ok, f"status={status} want={sorted(allowed)} code={obj.get('code')}")

    def assert_no_5xx(self, name, status, allowed_statuses, raw):
        ok = status in allowed_statuses and status < 500
        if status >= 400 and ok:
            obj, err = parse_json(raw)
            ok = err is None and isinstance(obj, dict) and {"code", "message", "request_id"} <= set(obj.keys())
        self.check(name, ok, f"status={status} allowed={sorted(allowed_statuses)}")

    def summary(self, label):
        passed = sum(1 for _, ok, _ in self.results if ok)
        failed = sum(1 for _, ok, _ in self.results if not ok)
        print(f"\n{label}: {passed} passed, {failed} failed out of {len(self.results)} checks")
        return 1 if failed else 0
