import time

from jcc_cli.cache import Cache, cached


def test_cache_roundtrip(tmp_path):
    cache = Cache(tmp_path, ttl=60)
    cache.set("k1", {"a": 1, "b": "中文"})
    assert cache.get("k1") == {"a": 1, "b": "中文"}
    assert cache.get("missing") is None


def test_cache_expiry_and_refresh(tmp_path):
    cache = Cache(tmp_path, ttl=0)
    cache.set("k", "v")
    time.sleep(0.01)
    assert cache.get("k") is None

    cache2 = Cache(tmp_path, ttl=60, refresh=True)
    assert cache2.get("k") is None
    cache2.set("k", "v2")
    assert cache2.get("k") is None  # refresh 模式只写不读


def test_cache_disabled(tmp_path):
    cache = Cache(tmp_path, ttl=60, enabled=False)
    cache.set("k", "v")
    assert cache.get("k") is None
    assert cached(cache, "k", lambda: "fresh") == "fresh"
    assert list(tmp_path.iterdir()) == []


def test_cached_uses_fetcher_once(tmp_path):
    cache = Cache(tmp_path, ttl=60)
    calls = {"n": 0}

    def fetch():
        calls["n"] += 1
        return [1, 2, 3]

    assert cached(cache, "key", fetch) == [1, 2, 3]
    assert cached(cache, "key", fetch) == [1, 2, 3]
    assert calls["n"] == 1
