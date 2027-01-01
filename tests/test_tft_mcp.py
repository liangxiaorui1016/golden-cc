import json
import os
import subprocess
import sys
from pathlib import Path

import pytest

from test_tft_fixtures import DAY, LINEUP_RANK, VERSIONS, VERSION

from tft_cli import mcp, service, stat
from tft_cli.cache import Cache
from tft_cli.mcp import HANDLERS, TOOLS, handle_message


def _cache(tmp_path):
    return Cache(tmp_path, enabled=False)


def _call(cache, name, arguments=None):
    return handle_message(
        {
            "jsonrpc": "2.0",
            "id": 7,
            "method": "tools/call",
            "params": {"name": name, "arguments": arguments or {}},
        },
        cache,
    )


def test_initialize_and_tools_list(tmp_path):
    cache = _cache(tmp_path)
    init = handle_message(
        {
            "jsonrpc": "2.0",
            "id": 1,
            "method": "initialize",
            "params": {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "t"}},
        },
        cache,
    )
    assert init["result"]["protocolVersion"] == "2025-06-18"
    assert init["result"]["serverInfo"]["name"] == "tft"
    listing = handle_message({"jsonrpc": "2.0", "id": 2, "method": "tools/list"}, cache)
    names = {tool["name"] for tool in listing["result"]["tools"]}
    assert names == set(HANDLERS)
    assert names == {tool["name"] for tool in TOOLS}
    assert all(name.startswith("tft_") for name in names)


def test_expected_tools_registered():
    expected = {
        "tft_info",
        "tft_status",
        "tft_versions",
        "tft_overview",
        "tft_comps",
        "tft_comp",
        "tft_groups",
        "tft_hero_stats",
        "tft_equip_stats",
        "tft_trait_stats",
        "tft_champions",
        "tft_equips",
        "tft_hexes",
        "tft_traits",
    }
    assert expected <= set(HANDLERS)


def test_notification_gets_no_response(tmp_path):
    cache = _cache(tmp_path)
    assert handle_message({"jsonrpc": "2.0", "method": "notifications/initialized"}, cache) is None


def test_tool_call_info(tmp_path):
    cache = _cache(tmp_path)
    result = _call(cache, "tft_info")["result"]
    assert result["isError"] is False
    payload = json.loads(result["content"][0]["text"])
    assert payload["ok"] is True
    assert payload["name"] == "tft-cli"


def test_tool_call_versions_uses_service(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    monkeypatch.setattr(
        service,
        "versions",
        lambda c: {"source": "mlol", "latest": VERSION, "count": 1, "versions": stat.normalize_versions(VERSIONS["data"])},
    )
    result = _call(cache, "tft_versions")["result"]
    assert result["isError"] is False
    payload = json.loads(result["content"][0]["text"])
    assert payload["latest"] == VERSION


def test_tool_call_comps_passes_arguments(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    captured = {}

    def fake_comps(c, **kwargs):
        captured.update(kwargs)
        return {
            "source": "mlol",
            "version": VERSION,
            "date": DAY,
            "tier": "",
            "total": 1,
            "count": 1,
            "comps": stat.normalize_comps(LINEUP_RANK["data"]),
        }

    monkeypatch.setattr(service, "comps", fake_comps)
    result = _call(cache, "tft_comps", {"date": DAY, "limit": 3, "min_sample": 30})["result"]
    assert result["isError"] is False
    assert captured["day"] == DAY
    assert captured["limit"] == 3
    assert captured["min_sample"] == 30
    assert json.loads(result["content"][0]["text"])["comps"][0]["tier"] == "A"


def test_tool_call_error_is_returned_as_iserror(tmp_path, monkeypatch):
    cache = _cache(tmp_path)

    def boom(c, **kwargs):
        raise RuntimeError("上游挂了")

    monkeypatch.setattr(service, "comps", boom)
    result = _call(cache, "tft_comps")["result"]
    assert result["isError"] is True
    assert "上游挂了" in result["content"][0]["text"]


def test_tool_call_comp_missing_params_is_iserror(tmp_path):
    cache = _cache(tmp_path)
    result = _call(cache, "tft_comp", {"champions": "100601"})["result"]
    assert result["isError"] is True
    text = result["content"][0]["text"]
    assert "traits" in text
    assert "carry" in text
    assert "minors" in text


def test_unknown_tool_and_method(tmp_path):
    cache = _cache(tmp_path)
    resp = _call(cache, "nope")["error"]
    assert resp["code"] == -32602
    resp2 = handle_message({"jsonrpc": "2.0", "id": 5, "method": "no/such/method"}, cache)
    assert resp2["error"]["code"] == -32601


def test_comp_schema_requires_four_params():
    tool = next(tool for tool in TOOLS if tool["name"] == "tft_comp")
    assert set(tool["inputSchema"]["required"]) == {"champions", "traits", "carry", "minors"}


def test_tool_call_rejects_wrong_argument_types(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    monkeypatch.setattr(service, "comps", lambda c, **kwargs: pytest.fail("handler must not run"))
    result = _call(cache, "tft_comps", {"limit": "five"})["result"]
    assert result["isError"] is True
    text = result["content"][0]["text"]
    assert "参数错误" in text
    assert "limit" in text and "integer" in text
    result = _call(cache, "tft_comps", {"limit": True})["result"]
    assert result["isError"] is True


def test_tool_call_rejects_non_string_for_string_param(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    monkeypatch.setattr(service, "comps", lambda c, **kwargs: pytest.fail("handler must not run"))
    result = _call(cache, "tft_comps", {"date": 20270101})["result"]
    assert result["isError"] is True
    assert "date" in result["content"][0]["text"]


def test_min_sample_zero_is_kept(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    captured = {}

    def fake_comps(c, **kwargs):
        captured.update(kwargs)
        return {"source": "mlol", "version": VERSION, "date": DAY, "tier": "", "total": 0, "count": 0, "comps": []}

    monkeypatch.setattr(service, "comps", fake_comps)
    result = _call(cache, "tft_comps", {"min_sample": 0})["result"]
    assert result["isError"] is False
    assert captured["min_sample"] == 0
    result = _call(cache, "tft_comps", {})["result"]
    assert result["isError"] is False
    assert captured["min_sample"] == 10


def test_bool_params_accept_only_explicit_true(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    captured = {}

    def fake_groups(c, **kwargs):
        captured.update(kwargs)
        return {"source": "mlol", "tierPart": "255", "groups": [], "totalGroups": 0, "count": 0, "truncated": False}

    monkeypatch.setattr(service, "groups", fake_groups)
    for word in (True, "true", "1", "yes", "on", "TRUE"):
        assert _call(cache, "tft_groups", {"full": word})["result"]["isError"] is False
        assert captured["full"] is True
    for word in (False, "false", "0", "no", "off", ""):
        assert _call(cache, "tft_groups", {"full": word})["result"]["isError"] is False
        assert captured["full"] is False
    bad = _call(cache, "tft_groups", {"full": "sure"})["result"]
    assert bad["isError"] is True
    assert "full" in bad["content"][0]["text"]


def test_comp_position_bool_is_parsed_explicitly(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    captured = {}

    def fake_detail(c, **kwargs):
        captured.update(kwargs)
        return {"source": "mlol", "params": {}, "tierPart": "255", "found": False, "detail": {}, "position": None}

    monkeypatch.setattr(service, "comp_detail", fake_detail)
    args = {"champions": "100601", "traits": "10518,6", "carry": "100601", "minors": "10523,2", "position": "yes"}
    assert _call(cache, "tft_comp", args)["result"]["isError"] is False
    assert captured["with_position"] is True
    args["position"] = False
    assert _call(cache, "tft_comp", args)["result"]["isError"] is False
    assert captured["with_position"] is False
    args["position"] = "maybe"
    assert _call(cache, "tft_comp", args)["result"]["isError"] is True


def test_missing_required_lists_every_missing_param(tmp_path):
    cache = _cache(tmp_path)
    text = _call(cache, "tft_comp", {"champions": "100601"})["result"]["content"][0]["text"]
    for name in ("traits", "carry", "minors"):
        assert name in text
    blank = _call(cache, "tft_comp", {"champions": "  ", "traits": "a", "carry": "b", "minors": "c"})
    assert blank["result"]["isError"] is True
    assert "champions" in blank["result"]["content"][0]["text"]


def test_every_tool_argument_is_declared_or_tolerated(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    for tool in TOOLS:
        schema = tool["inputSchema"]
        assert schema["type"] == "object"
        for key, spec in (schema.get("properties") or {}).items():
            assert spec["type"] in {"string", "integer", "boolean", "number"}
            assert spec.get("description")
        for key in schema.get("required") or []:
            assert key in (schema.get("properties") or {})


def test_handler_unknown_argument_is_ignored(tmp_path, monkeypatch):
    cache = _cache(tmp_path)
    monkeypatch.setattr(service, "comps", lambda c, **kwargs: {"source": "mlol", "total": 0, "count": 0, "comps": []})
    assert _call(cache, "tft_comps", {"note": "ignored"})["result"]["isError"] is False


def test_subprocess_stdio_handshake():
    root = Path(__file__).resolve().parents[1]
    env = dict(os.environ)
    env["PYTHONPATH"] = str(root / "src") + os.pathsep + env.get("PYTHONPATH", "")
    proc = subprocess.Popen(
        [sys.executable, "-X", "utf8", "-m", "tft_cli.mcp"],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        encoding="utf-8",
        env=env,
        cwd=str(root),
    )
    assert proc.stdin and proc.stdout
    messages = [
        {
            "jsonrpc": "2.0",
            "id": 1,
            "method": "initialize",
            "params": {"protocolVersion": "2024-11-05", "capabilities": {}, "clientInfo": {"name": "t"}},
        },
        {"jsonrpc": "2.0", "method": "notifications/initialized"},
        {"jsonrpc": "2.0", "id": 2, "method": "tools/list"},
        {"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": {"name": "tft_info", "arguments": {}}},
    ]
    proc.stdin.write("".join(json.dumps(item) + "\n" for item in messages))
    proc.stdin.flush()
    line1 = proc.stdout.readline()
    line2 = proc.stdout.readline()
    line3 = proc.stdout.readline()
    proc.stdin.close()
    proc.wait(timeout=20)
    assert json.loads(line1)["result"]["serverInfo"]["name"] == "tft"
    assert len(json.loads(line2)["result"]["tools"]) == len(TOOLS)
    payload = json.loads(json.loads(line3)["result"]["content"][0]["text"])
    assert payload["ok"] is True
