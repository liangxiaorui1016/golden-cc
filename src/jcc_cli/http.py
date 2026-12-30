"""基于 urllib 的极简 HTTP 封装（仅标准库）。"""

from __future__ import annotations

import gzip
import json
import socket
import time
import urllib.error
import urllib.parse
import urllib.request
from dataclasses import dataclass
from typing import Any

from .config import DEFAULT_RETRIES, DEFAULT_TIMEOUT
from .errors import NotFoundError, UpstreamError

USER_AGENT = (
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
    "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 jcc-cli/0.1"
)
RETRY_STATUS = {429, 500, 502, 503, 504}


@dataclass
class Response:
    status: int
    text: str
    url: str


def build_url(url: str, params: dict[str, Any] | None = None) -> str:
    if not params:
        return url
    clean = {k: v for k, v in params.items() if v is not None and v != ""}
    if not clean:
        return url
    sep = "&" if "?" in url else "?"
    return f"{url}{sep}{urllib.parse.urlencode(clean)}"


def request(
    url: str,
    *,
    method: str = "GET",
    headers: dict[str, str] | None = None,
    json_body: Any = None,
    timeout: float = DEFAULT_TIMEOUT,
    retries: int = DEFAULT_RETRIES,
) -> Response:
    """发请求并返回文本响应；对 429/5xx/网络错误做有限重试。"""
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
        req = urllib.request.Request(url, data=data, headers=hdrs, method=method)
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                raw = resp.read()
                if resp.headers.get("Content-Encoding", "").lower() == "gzip":
                    raw = gzip.decompress(raw)
                return Response(
                    status=resp.status,
                    text=raw.decode("utf-8", errors="replace"),
                    url=url,
                )
        except urllib.error.HTTPError as exc:
            body = ""
            try:
                body = exc.read().decode("utf-8", errors="replace")[:400]
            except Exception:  # noqa: BLE001 - 读取错误体失败不影响主错误
                pass
            if exc.code == 404:
                raise NotFoundError(f"HTTP 404: {url}") from exc
            last_error = f"HTTP {exc.code} {url} {body}"
            if exc.code in RETRY_STATUS and attempt < retries:
                time.sleep(min(2.0 * (attempt + 1), 5.0))
                continue
            raise UpstreamError(last_error) from exc
        except (urllib.error.URLError, TimeoutError, socket.timeout, ConnectionError, OSError) as exc:
            last_error = f"网络错误 {url}: {exc}"
            if attempt < retries:
                time.sleep(min(2.0 * (attempt + 1), 5.0))
                continue
    raise UpstreamError(last_error or f"请求失败: {url}")


def request_json(url: str, **kwargs: Any) -> Any:
    resp = request(url, **kwargs)
    try:
        return json.loads(resp.text)
    except json.JSONDecodeError as exc:
        raise UpstreamError(f"响应不是合法 JSON: {url}: {resp.text[:120]}") from exc
