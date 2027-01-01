import gzip
import io
import json
import urllib.error

import pytest

from tft_cli import http
from tft_cli.errors import UpstreamError


class FakeResponse:
    def __init__(self, body, status=200, headers=None):
        self._body = body
        self.status = status
        self.headers = headers or {}

    def read(self):
        return self._body

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        return False


@pytest.fixture(autouse=True)
def no_throttle(monkeypatch):
    monkeypatch.setenv("TFT_MIN_INTERVAL", "0")
    monkeypatch.setattr(http, "_LAST_AT", 0.0)


@pytest.fixture
def sleeps(monkeypatch):
    calls = []
    monkeypatch.setattr(http.time, "sleep", lambda seconds: calls.append(seconds))
    return calls


def test_request_posts_json_body(monkeypatch, sleeps):
    captured = {}

    def fake_urlopen(req, timeout=None):
        captured["url"] = req.full_url
        captured["method"] = req.get_method()
        captured["data"] = req.data
        captured["headers"] = dict(req.header_items())
        captured["timeout"] = timeout
        return FakeResponse(b'{"result":0}')

    monkeypatch.setattr(http.urllib.request, "urlopen", fake_urlopen)
    resp = http.request("https://example.com/api", method="POST", json_body={"a": 1}, timeout=9)
    assert resp.status == 200
    assert resp.text == '{"result":0}'
    assert captured["method"] == "POST"
    assert json.loads(captured["data"].decode("utf-8")) == {"a": 1}
    assert captured["timeout"] == 9
    assert "application/json" in captured["headers"]["Content-type"]


def test_request_retries_retryable_status_then_succeeds(monkeypatch, sleeps):
    attempts = []

    def fake_urlopen(req, timeout=None):
        attempts.append(1)
        if len(attempts) < 3:
            raise urllib.error.HTTPError(req.full_url, 503, "busy", {}, io.BytesIO(b""))
        return FakeResponse(b"ok")

    monkeypatch.setattr(http.urllib.request, "urlopen", fake_urlopen)
    resp = http.request("https://example.com/api", retries=2)
    assert resp.text == "ok"
    assert len(attempts) == 3
    assert sleeps == [2.0, 4.0]


def test_request_does_not_retry_client_error(monkeypatch, sleeps):
    attempts = []

    def fake_urlopen(req, timeout=None):
        attempts.append(1)
        raise urllib.error.HTTPError(req.full_url, 404, "nope", {}, io.BytesIO(b""))

    monkeypatch.setattr(http.urllib.request, "urlopen", fake_urlopen)
    with pytest.raises(UpstreamError) as exc:
        http.request("https://example.com/api", retries=2)
    assert "404" in str(exc.value)
    assert len(attempts) == 1
    assert sleeps == []


def test_request_exhausts_retries_on_network_error(monkeypatch, sleeps):
    attempts = []

    def fake_urlopen(req, timeout=None):
        attempts.append(1)
        raise urllib.error.URLError("dns dead")

    monkeypatch.setattr(http.urllib.request, "urlopen", fake_urlopen)
    with pytest.raises(UpstreamError) as exc:
        http.request("https://example.com/api", retries=2)
    assert "网络错误" in str(exc.value)
    assert len(attempts) == 3
    assert len(sleeps) == 2


def test_request_timeout_is_upstream_error(monkeypatch, sleeps):
    def fake_urlopen(req, timeout=None):
        raise TimeoutError("timed out")

    monkeypatch.setattr(http.urllib.request, "urlopen", fake_urlopen)
    with pytest.raises(UpstreamError) as exc:
        http.request("https://example.com/api", retries=0)
    assert "网络错误" in str(exc.value)
    assert sleeps == []


def test_request_json_rejects_non_json(monkeypatch, sleeps):
    monkeypatch.setattr(
        http.urllib.request,
        "urlopen",
        lambda req, timeout=None: FakeResponse("<html>not json</html>".encode("utf-8")),
    )
    with pytest.raises(UpstreamError) as exc:
        http.request_json("https://example.com/api")
    assert "不是合法 JSON" in str(exc.value)


def test_request_decompresses_gzip_body(monkeypatch, sleeps):
    body = gzip.compress(json.dumps({"result": 0, "data": []}).encode("utf-8"))
    monkeypatch.setattr(
        http.urllib.request,
        "urlopen",
        lambda req, timeout=None: FakeResponse(body, headers={"Content-Encoding": "gzip"}),
    )
    assert http.request_json("https://example.com/api") == {"result": 0, "data": []}


def test_throttle_sleeps_between_calls(monkeypatch, sleeps):
    monkeypatch.setenv("TFT_MIN_INTERVAL", "1.0")
    monkeypatch.setattr(http, "_LAST_AT", 0.0)
    monkeypatch.setattr(http.urllib.request, "urlopen", lambda req, timeout=None: FakeResponse(b"ok"))
    http.request("https://example.com/one")
    http.request("https://example.com/two")
    assert len(sleeps) == 1
    assert 0.0 < sleeps[0] <= 1.0


def test_throttle_skipped_when_interval_zero(monkeypatch, sleeps):
    monkeypatch.setenv("TFT_MIN_INTERVAL", "0")
    monkeypatch.setattr(http, "_LAST_AT", 0.0)
    monkeypatch.setattr(http.urllib.request, "urlopen", lambda req, timeout=None: FakeResponse(b"ok"))
    http.request("https://example.com/one")
    http.request("https://example.com/two")
    assert sleeps == []


def test_min_interval_defaults_and_bad_env(monkeypatch):
    monkeypatch.delenv("TFT_MIN_INTERVAL", raising=False)
    assert http.min_interval() == 1.0
    monkeypatch.setenv("TFT_MIN_INTERVAL", "not-a-number")
    assert http.min_interval() == 1.0
    monkeypatch.setenv("TFT_MIN_INTERVAL", "-5")
    assert http.min_interval() == 0.0
    monkeypatch.setenv("TFT_MIN_INTERVAL", "0.25")
    assert http.min_interval() == 0.25


def test_dead_build_url_is_gone():
    assert not hasattr(http, "build_url")
