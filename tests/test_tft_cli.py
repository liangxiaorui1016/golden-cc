import json

import pytest
from click.testing import CliRunner

from test_tft_fixtures import (
    ALL_DETAIL,
    DAY,
    GROUP_LIST,
    LINEUP_RANK,
    OVERVIEW,
    POSITION,
    VERSION,
    VERSIONS,
)

from tft_cli import service, stat
from tft_cli.cli import cli
from tft_cli.errors import ParamError, UpstreamError


def test_cli_help_lists_commands():
    result = CliRunner().invoke(cli, ["--help"])
    assert result.exit_code == 0
    for name in ("status", "info", "versions", "overview", "comps", "comp", "groups", "hero", "equip", "trait", "static", "mcp", "augment"):
        assert name in result.output


def test_cli_static_subcommands_present():
    result = CliRunner().invoke(cli, ["static", "--help"])
    assert result.exit_code == 0
    for name in ("champions", "equips", "hexes", "traits"):
        assert name in result.output


def test_cli_json_info():
    result = CliRunner().invoke(cli, ["--json", "info"])
    assert result.exit_code == 0
    data = json.loads(result.output)
    assert data["ok"] is True
    assert data["name"] == "tft-cli"


def test_cli_json_error_envelope(monkeypatch):
    def boom(*args, **kwargs):
        raise UpstreamError("上游挂了")

    monkeypatch.setattr(service, "comps", boom)
    result = CliRunner().invoke(cli, ["--json", "comps"])
    assert result.exit_code == 1
    assert json.loads(result.output) == {"ok": False, "error": "上游挂了"}


def test_cli_text_error_goes_to_stderr(monkeypatch):
    def boom(*args, **kwargs):
        raise UpstreamError("上游挂了")

    monkeypatch.setattr(service, "comps", boom)
    result = CliRunner().invoke(cli, ["comps"])
    assert result.exit_code == 1
    assert "上游挂了" in result.output


def test_cli_comps_passes_options(monkeypatch):
    captured = {}

    def fake_comps(cache, **kwargs):
        captured.update(kwargs)
        return {
            "source": "mlol",
            "version": VERSION,
            "date": DAY,
            "tier": "",
            "minSampleSize": kwargs["min_sample"],
            "total": 1,
            "count": 1,
            "comps": stat.normalize_comps(LINEUP_RANK["data"]),
        }

    monkeypatch.setattr(service, "comps", fake_comps)
    result = CliRunner().invoke(cli, ["--json", "comps", "--limit", "5", "--date", DAY, "--min-sample", "20"])
    assert result.exit_code == 0
    assert captured["limit"] == 5
    assert captured["day"] == DAY
    assert captured["min_sample"] == 20
    assert json.loads(result.output)["comps"][0]["tier"] == "A"


def test_cli_comps_text_render(monkeypatch):
    monkeypatch.setattr(
        service,
        "comps",
        lambda cache, **kwargs: {
            "source": "mlol",
            "version": VERSION,
            "date": DAY,
            "tier": "",
            "minSampleSize": 10,
            "total": 1,
            "count": 1,
            "comps": stat.normalize_comps(LINEUP_RANK["data"]),
        },
    )
    result = CliRunner().invoke(cli, ["comps"])
    assert result.exit_code == 0
    assert "阵容排行" in result.output
    assert "--champions 100593,100602" in result.output


def test_cli_comp_requires_params():
    result = CliRunner().invoke(cli, ["comp", "--champions", "100601"])
    assert result.exit_code == 1
    assert "--traits" in result.output
    assert "--carry" in result.output


def test_cli_comp_passes_params(monkeypatch):
    captured = {}

    def fake_detail(cache, **kwargs):
        captured.update(kwargs)
        return {
            "source": "mlol",
            "params": {"champion_content_id": "100601,100602", "main_traits_id": "10518,6", "mc_champion_id": "100601", "minor_traits_id": "10523,2"},
            "tierPart": "2",
            "found": True,
            "detail": stat.normalize_detail(ALL_DETAIL["data"]),
            "position": None,
        }

    monkeypatch.setattr(service, "comp_detail", fake_detail)
    result = CliRunner().invoke(
        cli,
        ["--json", "comp", "--champions", "100601,100602", "--traits", "10518,6", "--carry", "100601", "--minors", "10523,2", "--tier", "2"],
    )
    assert result.exit_code == 0
    assert captured["champions"] == "100601,100602"
    assert captured["main_traits"] == "10518,6"
    assert captured["carry"] == "100601"
    assert captured["minors"] == "10523,2"
    assert captured["tier"] == "2"
    assert json.loads(result.output)["found"] is True


def test_cli_comp_text_render(monkeypatch):
    monkeypatch.setattr(
        service,
        "comp_detail",
        lambda cache, **kwargs: {
            "source": "mlol",
            "params": {"champion_content_id": "100601", "main_traits_id": "10518,6", "mc_champion_id": "100601", "minor_traits_id": "10523,2"},
            "tierPart": "255",
            "found": True,
            "detail": stat.normalize_detail(ALL_DETAIL["data"]),
            "position": stat.normalize_position(POSITION["data"]),
        },
    )
    result = CliRunner().invoke(cli, ["comp", "--position"])
    assert result.exit_code == 0
    assert "阵容 winlineup_AAAA" in result.output
    assert "核心弈子" in result.output


def test_cli_overview_text_render(monkeypatch):
    monkeypatch.setattr(
        service,
        "overview",
        lambda cache, **kwargs: {
            "source": "mlol",
            "version": VERSION,
            "date": DAY,
            "tier": "",
            "overview": stat.normalize_overview(OVERVIEW["data"]),
        },
    )
    result = CliRunner().invoke(cli, ["overview"])
    assert result.exit_code == 0
    assert "350535" in result.output
    assert "平均排名" in result.output


def test_cli_versions_text_render(monkeypatch):
    monkeypatch.setattr(
        service,
        "versions",
        lambda cache: {
            "source": "mlol",
            "today": DAY,
            "count": 2,
            "latest": VERSION,
            "versions": stat.normalize_versions(VERSIONS["data"]),
        },
    )
    result = CliRunner().invoke(cli, ["versions"])
    assert result.exit_code == 0
    assert VERSION in result.output


def test_cli_hero_passes_search_and_limit(monkeypatch):
    captured = {}

    def fake_hero(cache, **kwargs):
        captured.update(kwargs)
        return {
            "source": "mlol",
            "version": VERSION,
            "date": DAY,
            "tier": "",
            "total": 1,
            "matched": 1,
            "count": 1,
            "rows": stat.normalize_hero_rank([{"unit_id": "DA_Leona19", "tier": "A", "avg_rank": "4.064", "top4_cnt": "1", "top1_cnt": "1", "total": "10", "unit_rate": "0.3", "unit_s": "100"}]),
            "trend": None,
        }

    monkeypatch.setattr(service, "hero_stats", fake_hero)
    result = CliRunner().invoke(cli, ["hero", "蕾欧娜", "--limit", "5"])
    assert result.exit_code == 0
    assert captured["search"] == "蕾欧娜"
    assert captured["limit"] == 5
    assert "DA_Leona19" in result.output


def test_cli_groups_text_render(monkeypatch):
    monkeypatch.setattr(
        service,
        "groups",
        lambda cache, **kwargs: {
            "source": "mlol",
            "tierPart": "255",
            "tierLabel": "全部段位",
            "dtstatdate": "20270101",
            "period": "20270101",
            "full": False,
            "totalGroups": 81,
            "count": 1,
            "truncated": True,
            "groups": stat.normalize_group_list(GROUP_LIST["data"])["groups"],
        },
    )
    result = CliRunner().invoke(cli, ["groups", "--limit", "1"])
    assert result.exit_code == 0
    assert "已截断" in result.output
    assert "--champions 100601,100609" in result.output


def test_cli_static_text_render(monkeypatch):
    monkeypatch.setattr(
        service,
        "static_list",
        lambda cache, kind, **kwargs: {
            "source": "gtimg",
            "kind": kind,
            "total": 1,
            "matched": 1,
            "count": 1,
            "rows": [{"id": "100601", "name": "烬", "cost": 4, "traits": ["爵士乐"], "key": "DA_Jhin19", "skillName": "完美谢幕"}],
        },
    )
    result = CliRunner().invoke(cli, ["static", "champions"])
    assert result.exit_code == 0
    assert "烬" in result.output


def test_cli_augment_reports_restricted(monkeypatch):
    def boom(*args, **kwargs):
        raise ParamError("tft_augment_rank 访问受限（result=101）")

    monkeypatch.setattr(service, "augment_stats", boom)
    result = CliRunner().invoke(cli, ["augment"])
    assert result.exit_code == 1
    assert "访问受限" in result.output


@pytest.mark.parametrize("command", ["status", "info"])
def test_cli_offline_commands_do_not_need_network(command, monkeypatch):
    monkeypatch.setattr(
        service,
        "status",
        lambda cache: {"ok": True, "sources": [{"source": "mlol", "ok": True, "version": VERSION, "detail": "ok"}]},
    )
    result = CliRunner().invoke(cli, [command])
    assert result.exit_code == 0


def test_cli_text_prints_fallback_note(monkeypatch):
    note = "今天 2030-05-05 不在任何统计版本区间内，已回退到 2027-01-01"
    monkeypatch.setattr(
        service,
        "comps",
        lambda cache, **kwargs: {
            "source": "mlol",
            "version": VERSION,
            "date": DAY,
            "tier": "",
            "minSampleSize": 10,
            "total": 0,
            "count": 0,
            "comps": [],
            "note": note,
        },
    )
    result = CliRunner().invoke(cli, ["comps"])
    assert result.exit_code == 0
    assert result.output.splitlines()[0] == f"提示: {note}"


def test_cli_comp_help_states_required_params():
    result = CliRunner().invoke(cli, ["comp", "--help"])
    assert result.exit_code == 0
    for flag in ("--champions", "--traits", "--carry", "--minors"):
        assert flag in result.output
    assert "必须" in result.output
