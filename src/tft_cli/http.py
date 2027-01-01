from __future__ import annotations

import gzip
import json
import socket
import threading
import time
import urllib.error
import urllib.request
from dataclasses import dataclass
from typing import Any

from .config import DEFAULT_RETRIES, DEFAULT_TIMEOUT, USER_AGENT, min_interval
from .errors import UpstreamError

RETRY_STATUS = {429, 500, 502, 503, 504}
_LOCK = threading.Lock()
_LAST_AT = 0.0


@dataclass
class Response:
    status: int
    text: str
    url: str


def _throttle() -> None:
    global _LAST_AT
    gap = min_interval()
    if gap <= 0:
        return
    with _LOCK:
        wait = gap - (time.monotonic() - _LAST_AT)
        if wait > 0:
            time.sleep(wait)
        _LAST_AT = time.monotonic()


def request(
    url: str,
    *,
    method: str = "GET",
    headers: dict[str, str] | None = None,
    json_body: Any = None,
    timeout: float = DEFAULT_TIMEOUT,
    retries: int = DEFAULT_RETRIES,
) -> Response:
    hdrs = {
        "User-Agent": USER_AGENT,
        "Accept": "*/*",
        "Accept-Encoding": "identity",
        "Accept-Language": "zh-CN,zh;q=0.9,en;q=0.6",
    }
    if headers:
        hdrs.update(headers)
    data: bytes | None = None
    if json_body is not None:
        data = json.dumps(json_body, ensure_ascii=False).encode("utf-8")
        hdrs.setdefault("Content-Type", "application/json; charset=utf-8")

    last_error = ""
    for attempt in range(retries + 1):
        _throttle()
        req = urllib.request.Request(url, data=data, headers=hdrs, method=method)
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                raw = resp.read()
                if resp.headers.get("Content-Encoding", "").lower() == "gzip":
                    raw = gzip.decompress(raw)
                return Response(status=resp.status, text=raw.decode("utf-8", errors="replace"), url=url)
        except urllib.error.HTTPError as exc:
            if exc.code in RETRY_STATUS and attempt < retries:
                time.sleep(min(2.0 * (attempt + 1), 5.0))
                continue
            last_error = f"上游 HTTP {exc.code}"
            raise UpstreamError(last_error) from exc
        except (urllib.error.URLError, TimeoutError, socket.timeout, ConnectionError, OSError) as exc:
            last_error = f"网络错误: {exc}"
            if attempt < retries:
                time.sleep(min(2.0 * (attempt + 1), 5.0))
                continue
    raise UpstreamError(last_error or "请求失败")


def request_json(url: str, **kwargs: Any) -> Any:
    resp = request(url, **kwargs)
    try:
        return json.loads(resp.text)
    except json.JSONDecodeError as exc:
        raise UpstreamError(f"上游响应不是合法 JSON: {resp.text[:120]}") from exc
