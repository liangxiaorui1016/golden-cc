import json

import pytest
from click.testing import CliRunner

from test_tft_fixtures import DAY, VERSIONS, VERSION

from tft_cli import mcp, service, stat, static
from tft_cli.cache import Cache
from tft_cli.cli import cli
from tft_cli.errors import NotFoundError, UpstreamError
from tft_cli.mcp import TOOLS, handle_message

BASE_GAMES = 900000
KEY_COUNT = 25


def hexes_fixture(count=KEY_COUNT):
    data = {}
    for i in range(count):
        data[str(3000 + i)] = {
            "id": str(3000 + i),
            "hexId": str(7000 + i),
            "type": str(1 + i % 3),
            "name": f"测试符文{i}",
            "imgUrl": f"https://game.gtimg.cn/images/lol/act/img/tft/hex/t{i}.png",
            "augments": f"DA_Test{i:03d}",
            "isShow": "1",
            "description": f"描述{i}",
        }
    return {"version": "16.24", "data": data}


def overview_payload(total, top4, top1, avg_rank):
    return {
        "result": 0,
        "data": [
            {
                "total_games": str(total),
                "top4_cnt": str(top4),
                "top1_cnt": str(top1),
                "avg_rank": str(avg_rank),
                "avg_level": "8.0",
                "rank_dist": "[]",
                "level_dist": "[]",
            }
        ],
    }


def default_outcomes(count=KEY_COUNT):
    table = {}
    for i in range(count):
        table[f"DA_Test{i:03d}"] = {
            "aug_s": 2000 + 37 * i,
            "top4_cnt": 1000 + 10 * i,
            "top1_cnt": 100 + i,
            "avg_rank": round(4.0 + ((i * 7) % 11) * 0.1, 3),
        }
    return table


def build_env(tmp_path, monkeypatch, *, count=KEY_COUNT, outcomes=None, zero=(), ttl=600, enabled=True):
    table = default_outcomes(count) if outcomes is None else outcomes
    zero_keys = set(zero)
    env = {"calls": [], "fail_after": None, "filtered": 0}

    def fake_request_json(url, **kwargs):
        body = kwargs["json_body"]
        alias = body["req_alias"]
        params = body.get("req_params") or {}
        options = params.get("filterOptions") or ""
        if alias == "tft_recent_versions":
            env["calls"].append(("versions", params))
            return VERSIONS
        if alias != "tft_match_overview":
            raise AssertionError(alias)
        if not options:
            env["calls"].append(("baseline", params))
            return overview_payload(BASE_GAMES, BASE_GAMES // 2, BASE_GAMES // 20, 4.5)
        key = json.loads(options)[0]["key"]
        env["calls"].append(("augment", params))
        env["filtered"] += 1
        if env["fail_after"] is not None and env["filtered"] > env["fail_after"]:
            raise UpstreamError("boom")
        if key in zero_keys:
            return overview_payload(0, 0, 0, 0)
        outcome = table[key]
        return overview_payload(outcome["aug_s"], outcome["top4_cnt"], outcome["top1_cnt"], outcome["avg_rank"])

    monkeypatch.setattr(stat, "request_json", fake_request_json)
    monkeypatch.setattr(static, "fetch_hexes", lambda cache=None: hexes_fixture(count))
    env["cache"] = Cache(tmp_path, ttl=ttl, enabled=enabled)
    env["state_path"] = tmp_path / "augment" / f"{VERSION}-{DAY}.json"
    return env


def filtered(env):
    return [item for item in env["calls"] if item[0] == "augment"]


def baselines(env):
    return [item for item in env["calls"] if item[0] == "baseline"]


def test_augment_filter_options_and_params():
    options = stat.augment_filter_options("DA_AdvancedLoan")
    assert options == '[{"type":"augment","key":"DA_AdvancedLoan"}]'
    params = stat.augment_overview_params(VERSION, DAY, DAY, "DA_AdvancedLoan")
    assert params["filterOptions"] == options
    assert params["queueId"] == '["1100"]'
    assert params["version"] == VERSION
    assert params["stime"] == params["etime"] == DAY
    assert params["tier"] == ""
    assert params["level"] == ""
    assert params["threeStarCount"] == ""
    assert params["artifactCount"] == ""
    assert params["emblemCount"] == ""
    assert params["radiantCount"] == ""
    assert params["filterOptions"] == stat.augment_filter_options("DA_AdvancedLoan")


def test_augment_overview_params_without_filter_matches_plain_overview():
    plain = stat.overview_params(VERSION, DAY, DAY, "")
    filtered_params = stat.augment_overview_params(VERSION, DAY, DAY, "DA_Test000")
    assert set(plain) == set(filtered_params)
    assert filtered_params["filterOptions"] != plain["filterOptions"]


def test_static_augments_shape():
    index = static.StaticIndex(hexes=hexes_fixture(3))
    rows = index.augments()
    assert len(rows) == 3
    first = rows[0]
    assert first["key"] == "DA_Test000"
    assert first["name"] == "测试符文0"
    assert first["rarity"] == 1
    assert first["id"] == "7000"
    assert first["icon"].endswith("/t0.png")
    assert rows[1]["rarity"] == 2
    assert rows[2]["rarity"] == 3


def test_static_augments_skips_rows_without_key():
    payload = hexes_fixture(2)
    payload["data"]["9999"] = {"id": "9999", "hexId": "9998", "name": "无 key", "type": "1"}
    rows = static.StaticIndex(hexes=payload).augments()
    assert [row["key"] for row in rows] == ["DA_Test000", "DA_Test001"]


def test_augment_rank_rows_shape_and_order(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    data = service.augment_rank(env["cache"], day=DAY)
    assert data["selfComputed"] is True
    assert data["kind"] == "augment"
    assert data["alias"] == "tft_match_overview"
    assert data["version"] == VERSION
    assert data["date"] == DAY
    assert data["totalGames"] == BASE_GAMES
    assert data["scanned"] == KEY_COUNT
    assert data["resumed"] == 0
    assert data["total"] == KEY_COUNT
    assert data["count"] == KEY_COUNT
    assert len(baselines(env)) == 1
    assert len(filtered(env)) == KEY_COUNT
    rows = data["rows"]
    ranks = [row["avg_rank"] for row in rows]
    assert ranks == sorted(ranks)
    table = default_outcomes()
    expected = sorted(table, key=lambda k: (table[k]["avg_rank"], -table[k]["aug_s"], k))
    assert [row["augment_id"] for row in rows] == expected
    by_id = {row["augment_id"]: row for row in rows}
    sample = by_id["DA_Test000"]
    assert sample["name"] == "测试符文0"
    assert sample["rarity"] == 1
    assert sample["icon"].endswith("/t0.png")
    assert sample["aug_s"] == table["DA_Test000"]["aug_s"]
    assert sample["top4_rate"] == stat.rate(table["DA_Test000"]["top4_cnt"], table["DA_Test000"]["aug_s"])
    assert sample["top1_rate"] == stat.rate(table["DA_Test000"]["top1_cnt"], table["DA_Test000"]["aug_s"])
    assert sample["aug_rate"] == stat.rate(table["DA_Test000"]["aug_s"], BASE_GAMES)
    assert set(sample) == {
        "augment_id",
        "name",
        "rarity",
        "icon",
        "aug_s",
        "top4_rate",
        "top1_rate",
        "avg_rank",
        "aug_rate",
    }


def test_augment_rank_filters_zero_sample_keys(tmp_path, monkeypatch):
    zero = ("DA_Test003", "DA_Test011")
    env = build_env(tmp_path, monkeypatch, zero=zero)
    data = service.augment_rank(env["cache"], day=DAY)
    ids = {row["augment_id"] for row in data["rows"]}
    assert ids.isdisjoint(zero)
    assert data["scanned"] == KEY_COUNT
    assert data["total"] == KEY_COUNT - len(zero)
    assert len(filtered(env)) == KEY_COUNT


def test_augment_rank_limit_slices_rows(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    data = service.augment_rank(env["cache"], day=DAY, limit=3)
    assert data["count"] == 3
    assert data["total"] == KEY_COUNT
    assert len(data["rows"]) == 3
    full = service.augment_rank(env["cache"], day=DAY, limit=0)
    assert full["count"] == KEY_COUNT
    assert [row["augment_id"] for row in data["rows"]] == [row["augment_id"] for row in full["rows"][:3]]


def test_augment_rank_cached_between_calls(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    first = service.augment_rank(env["cache"], day=DAY)
    assert env["state_path"].exists()
    calls_before = len(env["calls"])
    second = service.augment_rank(env["cache"], day=DAY)
    assert len(env["calls"]) == calls_before
    assert second["resumed"] == KEY_COUNT
    assert second["rows"] == first["rows"]


def test_augment_rank_resumes_after_interruption(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    env["fail_after"] = 2
    with pytest.raises(UpstreamError):
        service.augment_rank(env["cache"], day=DAY)
    assert len(filtered(env)) == 3
    assert env["state_path"].exists()
    env["fail_after"] = None
    env["filtered"] = 0
    before = len(filtered(env))
    data = service.augment_rank(env["cache"], day=DAY)
    assert len(filtered(env)) - before == KEY_COUNT - 2
    assert data["resumed"] == 2
    assert data["total"] == KEY_COUNT
    assert len(baselines(env)) == 1


def test_augment_rank_state_expires_after_ttl(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)

    class Clock:
        def __init__(self):
            self.value = 1000000.0

        def time(self):
            return self.value

    clock = Clock()
    monkeypatch.setattr(service, "time", clock)
    service.augment_rank(env["cache"], day=DAY)
    assert len(filtered(env)) == KEY_COUNT
    clock.value += service.AUGMENT_TTL - 10
    service.augment_rank(env["cache"], day=DAY)
    assert len(filtered(env)) == KEY_COUNT
    clock.value += service.AUGMENT_TTL + 10
    data = service.augment_rank(env["cache"], day=DAY)
    assert len(filtered(env)) == KEY_COUNT * 2
    assert data["resumed"] == 0


def test_augment_rank_refresh_forces_rebuild(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    service.augment_rank(env["cache"], day=DAY)
    assert len(filtered(env)) == KEY_COUNT
    data = service.augment_rank(env["cache"], day=DAY, refresh=True)
    assert len(filtered(env)) == KEY_COUNT * 2
    assert data["resumed"] == 0
    fresh_cache = Cache(tmp_path, ttl=600, refresh=True)
    service.augment_rank(fresh_cache, day=DAY)
    assert len(filtered(env)) == KEY_COUNT * 3


def test_augment_rank_without_build_requires_cache(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    with pytest.raises(NotFoundError) as exc:
        service.augment_rank(env["cache"], day=DAY, build=False)
    message = str(exc.value)
    assert "tft augment" in message
    assert f"0/{KEY_COUNT}" in message
    assert len(filtered(env)) == 0
    service.augment_rank(env["cache"], day=DAY)
    calls_before = len(filtered(env))
    data = service.augment_rank(env["cache"], day=DAY, build=False)
    assert len(filtered(env)) == calls_before
    assert data["total"] == KEY_COUNT


def test_augment_rank_partial_state_blocks_cache_only_mode(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    env["fail_after"] = 17
    with pytest.raises(UpstreamError):
        service.augment_rank(env["cache"], day=DAY)
    with pytest.raises(NotFoundError) as exc:
        service.augment_rank(env["cache"], day=DAY, build=False)
    assert f"17/{KEY_COUNT}" in str(exc.value)


def test_augment_rank_state_written_every_persist_step(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch, count=20)
    seen = {"saves": 0}
    original = service._augment_state_save

    def counting_save(cache, state):
        seen["saves"] += 1
        original(cache, state)

    monkeypatch.setattr(service, "_augment_state_save", counting_save)
    service.augment_rank(env["cache"], day=DAY)
    assert seen["saves"] >= 2
    saved = json.loads(env["state_path"].read_text(encoding="utf-8"))
    assert saved["totalGames"] == BASE_GAMES
    assert len(saved["rows"]) == 20


def test_augment_rank_without_cache_still_returns_rows(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch, enabled=False)
    data = service.augment_rank(env["cache"], day=DAY)
    assert data["total"] == KEY_COUNT
    assert not env["state_path"].exists()


def test_augment_rank_progress_callback(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    seen = []
    service.augment_rank(env["cache"], day=DAY, progress=lambda done, total: seen.append((done, total)))
    assert seen[0] == (0, KEY_COUNT)
    assert seen[-1] == (KEY_COUNT, KEY_COUNT)
    assert [item[0] for item in seen[1:]] == [20, 25]


def test_augment_rank_no_progress_when_fully_cached(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    service.augment_rank(env["cache"], day=DAY)
    seen = []
    service.augment_rank(env["cache"], day=DAY, progress=lambda done, total: seen.append((done, total)))
    assert seen == []


def test_augment_rank_propagates_fallback_note(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch, count=1)
    monkeypatch.setattr(
        service,
        "versions",
        lambda cache: {
            "versions": [
                {
                    "version": "19.2.1",
                    "startTime": "2020010110",
                    "endTime": "2020010223",
                    "startDate": "2020-01-01",
                    "endDate": "2020-01-02",
                }
            ],
            "latest": "19.2.1",
            "count": 1,
        },
    )
    data = service.augment_rank(env["cache"])
    assert data["date"] == "2020-01-02"
    assert "不在任何统计版本区间内" in data["note"]
    assert data["rows"][0]["augment_id"] == "DA_Test000"


def test_augment_rank_rejects_empty_static_table(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    monkeypatch.setattr(static, "fetch_hexes", lambda cache=None: {"data": {}})
    with pytest.raises(NotFoundError):
        service.augment_rank(env["cache"], day=DAY)


def test_augment_rank_rejects_zero_baseline(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch, count=1)
    monkeypatch.setattr(stat, "normalize_overview", lambda data: {"totalGames": 0})
    with pytest.raises(NotFoundError):
        service.augment_rank(env["cache"], day=DAY)
    assert len(filtered(env)) == 0


def test_cli_augment_text_and_progress(tmp_path, monkeypatch):
    build_env(tmp_path, monkeypatch)
    monkeypatch.setenv("TFT_CACHE_DIR", str(tmp_path))
    result = CliRunner().invoke(cli, ["--no-cache", "augment", "--date", DAY, "--limit", "3"])
    assert result.exit_code == 0
    assert "强化符文排行（自算）" in result.output
    assert f"全量样本 {BASE_GAMES}" in result.output
    assert f"扫描 {KEY_COUNT} 个" in result.output
    assert "显示 3 个" in result.output
    assert "进度 20/25" in result.stderr
    assert "进度 25/25" in result.stderr


def test_cli_augment_json_output(tmp_path, monkeypatch):
    build_env(tmp_path, monkeypatch)
    monkeypatch.setenv("TFT_CACHE_DIR", str(tmp_path))
    result = CliRunner().invoke(cli, ["--json", "--no-cache", "augment", "--date", DAY, "--limit", "0"])
    assert result.exit_code == 0
    data = json.loads(result.stdout)
    assert data["ok"] is True
    assert data["totalGames"] == BASE_GAMES
    assert len(data["rows"]) == KEY_COUNT
    assert "进度 20/25" in result.stderr


def test_cli_augment_help_mentions_self_computed():
    result = CliRunner().invoke(cli, ["augment", "--help"])
    assert result.exit_code == 0
    assert "自算" in result.output
    assert "--limit" in result.output
    assert "--refresh" in result.output
    assert "9 分钟" in result.output


def test_cli_augment_reports_error(tmp_path, monkeypatch):
    build_env(tmp_path, monkeypatch)
    monkeypatch.setenv("TFT_CACHE_DIR", str(tmp_path))

    def boom(*args, **kwargs):
        raise UpstreamError("上游挂了")

    monkeypatch.setattr(service, "augment_rank", boom)
    result = CliRunner().invoke(cli, ["augment"])
    assert result.exit_code == 1
    assert "上游挂了" in result.output


def _call(cache, name, arguments=None):
    response = handle_message(
        {
            "jsonrpc": "2.0",
            "id": 9,
            "method": "tools/call",
            "params": {"name": name, "arguments": arguments or {}},
        },
        cache,
    )
    return response["result"]


def test_mcp_augment_schema_exposes_limit_and_refresh():
    tool = next(item for item in TOOLS if item["name"] == "tft_augment_stats")
    props = tool["inputSchema"]["properties"]
    assert set(props) == {"version", "date", "limit", "refresh"}
    assert props["refresh"]["type"] == "boolean"
    assert "自算" in tool["description"]
    assert "tft augment" in tool["description"]


def test_mcp_augment_reads_cache_and_applies_limit(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    service.augment_rank(env["cache"], day=DAY)
    calls_before = len(env["calls"])
    result = _call(env["cache"], "tft_augment_stats", {"date": DAY})
    assert result["isError"] is False
    payload = json.loads(result["content"][0]["text"])
    assert payload["ok"] is True
    assert payload["count"] == KEY_COUNT
    assert payload["totalGames"] == BASE_GAMES
    assert len(env["calls"]) == calls_before
    limited = _call(env["cache"], "tft_augment_stats", {"date": DAY, "limit": 5})
    assert json.loads(limited["content"][0]["text"])["count"] == 5


def test_mcp_augment_default_limit_is_fifty(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch, count=60)
    service.augment_rank(env["cache"], day=DAY)
    result = _call(env["cache"], "tft_augment_stats", {"date": DAY})
    payload = json.loads(result["content"][0]["text"])
    assert payload["count"] == mcp.AUGMENT_MCP_LIMIT == 50
    assert payload["total"] == 60


def test_mcp_augment_without_cache_errors_with_hint(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch)
    result = _call(env["cache"], "tft_augment_stats", {"date": DAY})
    assert result["isError"] is True
    text = result["content"][0]["text"]
    assert "tft augment" in text
    assert "尚未构建" in text
    assert len(filtered(env)) == 0


def test_mcp_augment_refresh_builds_from_scratch(tmp_path, monkeypatch):
    env = build_env(tmp_path, monkeypatch, count=3)
    result = _call(env["cache"], "tft_augment_stats", {"date": DAY, "refresh": True})
    assert result["isError"] is False
    payload = json.loads(result["content"][0]["text"])
    assert payload["total"] == 3
    assert len(filtered(env)) == 3
