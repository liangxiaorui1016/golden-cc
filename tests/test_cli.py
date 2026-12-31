import json

from click.testing import CliRunner

from jcc_cli import service
from jcc_cli.cli import cli
from jcc_cli.errors import UpstreamError


def test_cli_help_lists_commands():
    result = CliRunner().invoke(cli, ["--help"])
    assert result.exit_code == 0
    for name in ("comps", "comp", "hero", "explorer", "official", "maomi", "mcp", "changes"):
        assert name in result.output


def test_cli_json_info():
    result = CliRunner().invoke(cli, ["--json", "info"])
    assert result.exit_code == 0
    data = json.loads(result.output)
    assert data["ok"] is True
    assert data["name"] == "jcc-cli"


def test_cli_json_error_envelope(monkeypatch):
    def boom(*args, **kwargs):
        raise UpstreamError("上游挂了")

    monkeypatch.setattr(service, "comps", boom)
    result = CliRunner().invoke(cli, ["--json", "comps"])
    assert result.exit_code == 1
    data = json.loads(result.output)
    assert data == {"ok": False, "error": "上游挂了"}


def test_cli_text_error_goes_to_stderr(monkeypatch):
    def boom(*args, **kwargs):
        raise UpstreamError("上游挂了")

    monkeypatch.setattr(service, "comps", boom)
    result = CliRunner().invoke(cli, ["comps"])
    assert result.exit_code == 1
    assert "上游挂了" in result.output


def test_cli_hero_passes_options(monkeypatch):
    captured = {}

    def fake_stats(cache, kind, **kwargs):
        captured["kind"] = kind
        captured.update(kwargs)
        return {
            "source": "dataj",
            "kind": kind,
            "setId": 19,
            "gameVersion": "19.2d",
            "total": 1,
            "count": 1,
            "rows": [
                {
                    "name": "娑娜",
                    "avgPlacement": 3.5,
                    "top4Rate": 60,
                    "topRate": 20,
                    "playRate": 1.2,
                    "sampleCount": 100,
                    "price": 5,
                    "recommendedEquips": [],
                }
            ],
        }

    monkeypatch.setattr(service, "stats", fake_stats)
    result = CliRunner().invoke(cli, ["--json", "hero", "娑娜", "--limit", "5", "--sort", "sampleCount"])
    assert result.exit_code == 0
    assert captured["kind"] == "hero"
    assert captured["search"] == "娑娜"
    assert captured["limit"] == 5
    assert captured["sort"] == "sampleCount"
    data = json.loads(result.output)
    assert data["rows"][0]["name"] == "娑娜"


def test_cli_explorer_multiple_options(monkeypatch):
    captured = {}

    def fake_explorer(cache, **kwargs):
        captured.update(kwargs)
        return {
            "source": "dataj",
            "setId": 19,
            "gameVersion": "19.2d",
            "filter": None,
            "overview": {"battleCount": 0},
            "comps": [],
            "heroes": [],
            "traits": [],
            "equips": [],
            "hexes": [],
        }

    monkeypatch.setattr(service, "explorer", fake_explorer)
    result = CliRunner().invoke(
        cli, ["--json", "explorer", "--hero", "娑娜", "--hero", "盖伦", "--equip", "无尽之刃"]
    )
    assert result.exit_code == 0
    assert captured["heroes"] == ("娑娜", "盖伦")
    assert captured["equips"] == ("无尽之刃",)
    assert json.loads(result.output)["ok"] is True


def test_cli_changes_passes_options(monkeypatch):
    captured = {}

    def fake_changes(cache, **kwargs):
        captured.update(kwargs)
        return {
            "source": "official",
            "from": {"version": "19.19.3"},
            "to": {"version": "19.19.4"},
            "items": [],
            "groups": {},
            "summary": {"total": 0},
            "warnings": [],
            "notes": [],
        }

    monkeypatch.setattr(service, "changes", fake_changes)
    result = CliRunner().invoke(
        cli,
        [
            "--json",
            "changes",
            "19.19.3",
            "19.19.4",
            "--category",
            "hero",
            "--category",
            "equip",
            "--keyword",
            "安妮",
            "--only",
            "nerf",
        ],
    )
    assert result.exit_code == 0
    assert captured["from_version"] == "19.19.3"
    assert captured["to_version"] == "19.19.4"
    assert captured["categories"] == ("hero", "equip")
    assert captured["keyword"] == "安妮"
    assert captured["only"] == "nerf"
    assert json.loads(result.output)["ok"] is True


def test_cli_changes_single_argument_is_to(monkeypatch):
    captured = {}

    def fake_changes(cache, **kwargs):
        captured.update(kwargs)
        return {
            "source": "official",
            "from": {"version": "19.19.3"},
            "to": {"version": "19.19.4"},
            "items": [],
            "groups": {},
            "summary": {"total": 0},
            "warnings": [],
            "notes": [],
        }

    monkeypatch.setattr(service, "changes", fake_changes)
    result = CliRunner().invoke(cli, ["--json", "changes", "19.2d"])
    assert result.exit_code == 0
    assert captured["from_version"] is None
    assert captured["to_version"] == "19.2d"
