"""极简文件缓存：key -> {sha1}.json，带 TTL。"""

from __future__ import annotations

import hashlib
import json
import os
import time
from pathlib import Path
from typing import Any, Callable


def default_cache_dir() -> Path:
    env = os.environ.get("JCC_CACHE_DIR", "").strip()
    if env:
        return Path(env)
    local = os.environ.get("LOCALAPPDATA")
    if local:
        return Path(local) / "jcc-cli" / "cache"
    return Path.home() / ".cache" / "jcc-cli"


class Cache:
    def __init__(
        self,
        directory: str | os.PathLike[str] | None = None,
        *,
        ttl: int = 3600,
        enabled: bool = True,
        refresh: bool = False,
    ) -> None:
        self.dir = Path(directory) if directory else default_cache_dir()
        self.ttl = int(ttl)
        no_cache_env = os.environ.get("JCC_NO_CACHE", "").strip().lower()
        self.enabled = bool(enabled) and no_cache_env not in ("1", "true", "yes", "on")
        self.refresh = bool(refresh)

    def _path(self, key: str) -> Path:
        digest = hashlib.sha1(key.encode("utf-8")).hexdigest()
        return self.dir / f"{digest}.json"

    def get(self, key: str, ttl: int | None = None) -> Any:
        if not self.enabled or self.refresh:
            return None
        path = self._path(key)
        try:
            entry = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError):
            return None
        age = time.time() - float(entry.get("ts", 0))
        limit = self.ttl if ttl is None else ttl
        if limit >= 0 and age > limit:
            return None
        return entry.get("value")

    def set(self, key: str, value: Any) -> None:
        if not self.enabled:
            return
        try:
            self.dir.mkdir(parents=True, exist_ok=True)
            payload = {"key": key, "ts": time.time(), "value": value}
            self._path(key).write_text(
                json.dumps(payload, ensure_ascii=False), encoding="utf-8"
            )
        except OSError:
            pass


def cached(
    cache: Cache | None,
    key: str,
    fetcher: Callable[[], Any],
    ttl: int | None = None,
) -> Any:
    """读缓存，没有则调用 fetcher 并写回。"""
    if cache is not None:
        value = cache.get(key, ttl=ttl)
        if value is not None:
            return value
    value = fetcher()
    if cache is not None:
        cache.set(key, value)
    return value
