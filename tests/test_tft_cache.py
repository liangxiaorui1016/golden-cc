import json
import time

from click.testing import CliRunner

from test_tft_fixtures import DAY, VERSION

from tft_cli import service
from tft_cli.cache import Cache, cached, default_cache_dir
from tft_cli.cli import cli


def _entry_path(cache, key):
    return cache._path(key)


def _age(cache, key, seconds):
    path = _entry_path(cache, key)
    entry = json.loads(path.read_text(encoding="utf-8"))
    entry["ts"] = time.time() - seconds
    path.write_text(json.dumps(entry, ensure_ascii=False), encoding="utf-8")
    return path


def test_set_get_roundtrip(tmp_path):
    cache = Cache(tmp_path, ttl=600)
    cache.set("k", {"a": [1, 2]})
    assert cache.get("k") == {"a": [1, 2]}


def test_missing_key_returns_none(tmp_path):
    assert Cache(tmp_path, ttl=600).get("nothing") is None


def test_ttl_expiry(tmp_path):
    cache = Cache(tmp_path, ttl=600)
    cache.set("k", {"v": 1})
    assert cache.get("k") == {"v": 1}
    _age(cache, "k", 700)
    assert cache.get("k") is None


def test_per_call_ttl_is_capped_by_cache_ttl(tmp_path):
    fast = Cache(tmp_path, ttl=10)
    fast.set("k", {"v": 1})
    _age(fast, "k", 20)
    assert fast.get("k", ttl=1800) is None
    wide = Cache(tmp_path, ttl=3600)
    wide.set("k2", {"v": 2})
    _age(wide, "k2", 20)
    assert wide.get("k2", ttl=10) is None
    assert wide.get("k2", ttl=1800) == {"v": 2}


def test_zero_ttl_always_expires(tmp_path):
    cache = Cache(tmp_path, ttl=0)
    cache.set("k", {"v": 1})
    _age(cache, "k", 1)
    assert cache.get("k") is None
    assert cache.get("k", ttl=1800) is None


def test_negative_ttl_never_expires(tmp_path):
    cache = Cache(tmp_path, ttl=-1)
    cache.set("k", {"v": 1})
    _age(cache, "k", 999999)
    assert cache.get("k") == {"v": 1}


def test_refresh_ignores_existing_entry(tmp_path):
    cache = Cache(tmp_path, ttl=600)
    cache.set("k", {"v": 1})
    refreshing = Cache(tmp_path, ttl=600, refresh=True)
    assert refreshing.get("k") is None


def test_disabled_cache_neither_reads_nor_writes(tmp_path):
    cache = Cache(tmp_path, ttl=600, enabled=False)
    cache.set("k", {"v": 1})
    assert list(tmp_path.iterdir()) == []
    assert cache.get("k") is None


def test_env_no_cache_disables_cache(tmp_path, monkeypatch):
    monkeypatch.setenv("TFT_NO_CACHE", "1")
    assert Cache(tmp_path).enabled is False
    monkeypatch.setenv("TFT_NO_CACHE", "yes")
    assert Cache(tmp_path).enabled is False
    monkeypatch.setenv("TFT_NO_CACHE", "0")
    assert Cache(tmp_path).enabled is True


def test_default_cache_dir_honours_env(tmp_path, monkeypatch):
    monkeypatch.setenv("TFT_CACHE_DIR", str(tmp_path))
    assert default_cache_dir() == tmp_path
    monkeypatch.delenv("TFT_CACHE_DIR", raising=False)
    monkeypatch.setenv("LOCALAPPDATA", str(tmp_path / "local"))
    assert default_cache_dir() == tmp_path / "local" / "tft-cli" / "cache"
    monkeypatch.delenv("LOCALAPPDATA", raising=False)
    assert default_cache_dir().name == "tft-cli"


def test_cached_calls_fetcher_once(tmp_path):
    cache = Cache(tmp_path, ttl=600)
    calls = []

    def fetcher():
        calls.append(1)
        return {"n": len(calls)}

    assert cached(cache, "k", fetcher) == {"n": 1}
    assert cached(cache, "k", fetcher) == {"n": 1}
    assert len(calls) == 1


def test_cached_refetches_when_refresh(tmp_path):
    Cache(tmp_path, ttl=600).set("k", {"n": 0})
    calls = []

    def fetcher():
        calls.append(1)
        return {"n": len(calls)}

    assert cached(Cache(tmp_path, ttl=600, refresh=True), "k", fetcher) == {"n": 1}
    assert cached(Cache(tmp_path, ttl=600, refresh=True), "k", fetcher) == {"n": 2}
    assert len(calls) == 2


def test_cached_without_cache_object(tmp_path):
    calls = []

    def fetcher():
        calls.append(1)
        return "v"

    assert cached(None, "k", fetcher) == "v"
    assert cached(None, "k", fetcher) == "v"
    assert len(calls) == 2


def test_write_is_atomic_and_leaves_no_temp_files(tmp_path):
    cache = Cache(tmp_path, ttl=600)
    cache.set("k", {"v": 1})
    names = [p.name for p in tmp_path.iterdir()]
    assert len(names) == 1
    assert names[0].endswith(".json")
    assert not [n for n in names if n.endswith(".tmp")]


def test_corrupt_entry_is_ignored(tmp_path):
    cache = Cache(tmp_path, ttl=600)
    cache.set("k", {"v": 1})
    _entry_path(cache, "k").write_text("{broken", encoding="utf-8")
    assert cache.get("k") is None


def test_non_object_entry_is_ignored(tmp_path):
    cache = Cache(tmp_path, ttl=600)
    cache.set("k", {"v": 1})
    _entry_path(cache, "k").write_text("[1, 2, 3]", encoding="utf-8")
    assert cache.get("k") is None


def test_fixed_ttl_entry_respects_smaller_cache_ttl(tmp_path):
    cache = Cache(tmp_path, ttl=30)
    cache.set("k", {"v": 1})
    _age(cache, "k", 60)
    assert cache.get("k", ttl=1800) is None


def test_cli_no_cache_flag(tmp_path, monkeypatch):
    monkeypatch.setenv("TFT_CACHE_DIR", str(tmp_path))
    seen = {}

    def fake(cache, **kwargs):
        seen["cache"] = cache
        return {"source": "mlol", "version": VERSION, "date": DAY, "tier": "", "minSampleSize": 10, "total": 0, "count": 0, "comps": []}

    monkeypatch.setattr(service, "comps", fake)
    result = CliRunner().invoke(cli, ["--json", "--no-cache", "comps"])
    assert result.exit_code == 0
    assert seen["cache"].enabled is False
    assert list(tmp_path.iterdir()) == []


def test_cli_refresh_flag(tmp_path, monkeypatch):
    monkeypatch.setenv("TFT_CACHE_DIR", str(tmp_path))
    seen = {}

    def fake(cache, **kwargs):
        seen["cache"] = cache
        return {"source": "mlol", "version": VERSION, "date": DAY, "tier": "", "minSampleSize": 10, "total": 0, "count": 0, "comps": []}

    monkeypatch.setattr(service, "comps", fake)
    result = CliRunner().invoke(cli, ["--json", "--refresh", "comps"])
    assert result.exit_code == 0
    assert seen["cache"].refresh is True
    assert seen["cache"].dir == tmp_path


def test_cli_cache_ttl_flag(tmp_path, monkeypatch):
    monkeypatch.setenv("TFT_CACHE_DIR", str(tmp_path))
    seen = {}

    def fake(cache, **kwargs):
        seen["cache"] = cache
        return {"source": "mlol", "version": VERSION, "date": DAY, "tier": "", "minSampleSize": 10, "total": 0, "count": 0, "comps": []}

    monkeypatch.setattr(service, "comps", fake)
    result = CliRunner().invoke(cli, ["--json", "--cache-ttl", "60", "comps"])
    assert result.exit_code == 0
    assert seen["cache"].ttl == 60


def test_cli_help_documents_cache_ttl_cap():
    result = CliRunner().invoke(cli, ["--help"])
    assert result.exit_code == 0
    assert "较小值" in result.output
