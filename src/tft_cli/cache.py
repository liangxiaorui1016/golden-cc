from __future__ import annotations

import hashlib
import json
import os
import tempfile
import time
from pathlib import Path
from typing import Any, Callable


def default_cache_dir() -> Path:
    env = os.environ.get("TFT_CACHE_DIR", "").strip()
    if env:
        return Path(env)
    local = os.environ.get("LOCALAPPDATA")
    if local:
        return Path(local) / "tft-cli" / "cache"
    return Path.home() / ".cache" / "tft-cli"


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
        no_cache = os.environ.get("TFT_NO_CACHE", "").strip().lower()
        self.enabled = bool(enabled) and no_cache not in ("1", "true", "yes", "on")
        self.refresh = bool(refresh)

    def _path(self, key: str) -> Path:
        digest = hashlib.sha1(key.encode("utf-8")).hexdigest()
        return self.dir / f"{digest}.json"

    def _limit(self, ttl: int | None) -> int:
        if ttl is None:
            return self.ttl
        if self.ttl < 0:
            return int(ttl)
        return min(int(ttl), self.ttl)

    def get(self, key: str, ttl: int | None = None) -> Any:
        if not self.enabled or self.refresh:
            return None
        try:
            entry = json.loads(self._path(key).read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError):
            return None
        if not isinstance(entry, dict):
            return None
        age = time.time() - float(entry.get("ts", 0) or 0)
        limit = self._limit(ttl)
        if limit >= 0 and age > limit:
            return None
        return entry.get("value")

    def set(self, key: str, value: Any) -> None:
        if not self.enabled:
            return
        target = self._path(key)
        tmp: Path | None = None
        try:
            self.dir.mkdir(parents=True, exist_ok=True)
            payload = {"key": key, "ts": time.time(), "value": value}
            fd, name = tempfile.mkstemp(prefix=target.name + ".", suffix=".tmp", dir=str(self.dir))
            tmp = Path(name)
            with os.fdopen(fd, "w", encoding="utf-8") as handle:
                handle.write(json.dumps(payload, ensure_ascii=False))
            os.replace(tmp, target)
        except OSError:
            if tmp is not None:
                try:
                    tmp.unlink()
                except OSError:
                    pass


def cached(cache: Cache | None, key: str, fetcher: Callable[[], Any], ttl: int | None = None) -> Any:
    if cache is not None:
        value = cache.get(key, ttl=ttl)
        if value is not None:
            return value
    value = fetcher()
    if cache is not None:
        cache.set(key, value)
    return value
