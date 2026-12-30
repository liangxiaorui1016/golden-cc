import json
import os
import subprocess
import sys
from pathlib import Path

from jcc_cli.cache import Cache
from jcc_cli.mcp import HANDLERS, TOOLS, handle_message


def _cache(tmp_path):
    return Cache(tmp_path, enabled=False)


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
    assert init["result"]["serverInfo"]["name"] == "jcc"
    listing = handle_message({"jsonrpc": "2.0", "id": 2, "method": "tools/list"}, cache)
    names = {t["name"] for t in listing["result"]["tools"]}
    assert names == set(HANDLERS)
    assert {t["name"] for t in TOOLS} == names


def test_notification_gets_no_response(tmp_path):
    cache = _cache(tmp_path)
    assert handle_message({"jsonrpc": "2.0", "method": "notifications/initialized"}, cache) is None


def test_tool_call_info(tmp_path):
    cache = _cache(tmp_path)
    resp = handle_message(
        {"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": {"name": "jcc_info", "arguments": {}}},
        cache,
    )
    result = resp["result"]
    assert result["isError"] is False
    payload = json.loads(result["content"][0]["text"])
    assert payload["ok"] is True


def test_unknown_tool_and_method(tmp_path):
    cache = _cache(tmp_path)
    resp = handle_message(
        {"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": {"name": "nope", "arguments": {}}},
        cache,
    )
    assert resp["error"]["code"] == -32602
    resp2 = handle_message({"jsonrpc": "2.0", "id": 5, "method": "no/such/method"}, cache)
    assert resp2["error"]["code"] == -32601


def test_subprocess_stdio_handshake():
    root = Path(__file__).resolve().parents[1]
    env = dict(os.environ)
    env["PYTHONPATH"] = str(root / "src") + os.pathsep + env.get("PYTHONPATH", "")
    proc = subprocess.Popen(
        [sys.executable, "-X", "utf8", "-m", "jcc_cli.mcp"],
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
    ]
    proc.stdin.write("".join(json.dumps(m) + "\n" for m in messages))
    proc.stdin.flush()
    line1 = proc.stdout.readline()
    line2 = proc.stdout.readline()
    proc.stdin.close()
    proc.wait(timeout=15)
    assert json.loads(line1)["result"]["serverInfo"]["name"] == "jcc"
    tools = json.loads(line2)["result"]["tools"]
    assert len(tools) == len(TOOLS)
