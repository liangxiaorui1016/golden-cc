import json

import pytest

from jcc_cli import service
from jcc_cli.errors import NotFoundError, UpstreamError
from jcc_cli.sources.dataj import DataJ, extract_initial_rows


def _script(flight: str) -> str:
    return (
        "<html><body>"
        f"<script>self.__next_f.push({json.dumps([1, flight], ensure_ascii=False)})</script>"
        "</body></html>"
    )


def test_extract_initial_rows_multiple_chunks():
    html = _script('prefix"initialRows":[{"name":"甲","n":1},')
    html += _script('{"name":"乙","n":2}]suffix')
    rows = extract_initial_rows(html)
    assert [r["name"] for r in rows] == ["甲", "乙"]


def test_extract_initial_rows_missing_raises():
    with pytest.raises(UpstreamError):
        extract_initial_rows("<html>no payload</html>")


def test_extract_initial_rows_non_list_raises():
    with pytest.raises(UpstreamError):
        extract_initial_rows(_script('"initialRows":{"a":1}'))


def test_resolve_version_picks_latest(monkeypatch):
    dj = DataJ(cache=None)
    monkeypatch.setattr(
        dj,
        "versions",
        lambda set_id: [
            {"gameVersion": "19.1", "startTime": "2026-12-02T22:00:00.000Z"},
            {"gameVersion": "19.2d", "startTime": "2026-12-24T01:00:00.000Z"},
            {"gameVersion": "19.2", "startTime": "2026-12-17T01:00:00.000Z"},
        ],
    )
    assert dj.resolve_version(19) == "19.2d"
    assert dj.resolve_version(19, "19.1") == "19.1"


class _FakeDataJ:
    def __init__(self, cache=None):
        pass

    def resolve_version(self, set_id, version=None):
        return version or "19.2d"

    def comp_rank(self, set_id, version):
        return [
            {"compId": "1", "name": "甲", "tier": "S", "avgPlacement": 4.2},
            {"compId": "2", "name": "乙", "tier": "A", "avgPlacement": 4.5},
            {"compId": "3", "name": "丙", "tier": "S", "avgPlacement": 4.0},
        ]

    def stats(self, kind, set_id, version):
        if kind == "equip":
            return [{"equipId": 9, "name": "装", "sampleCount": 1, "avgPlacement": 4.5}]
        if kind == "trait":
            return [{"traitTierId": 8, "name": "羁", "sampleCount": 1}]
        if kind == "hex":
            return [{"hexId": 7, "name": "海", "sampleCount": 1}]
        return [
            {"heroId": 1, "name": "甲", "avgPlacement": 4.5, "top4Rate": 50, "sampleCount": 10},
            {"heroId": 2, "name": "乙乙", "avgPlacement": 4.1, "top4Rate": 55, "sampleCount": 20},
            {"heroId": 3, "name": "甲", "avgPlacement": 4.95, "top4Rate": 45, "sampleCount": 500},
        ]

    def explorer(self, set_id, version, filter_obj):
        return {"overview": {"battleCount": 1}, "comps": [], "heroes": []}


def test_service_comps_filter_and_limit(monkeypatch):
    monkeypatch.setattr(service, "DataJ", _FakeDataJ)
    data = service.comps(None, tier="S", limit=1)
    assert data["total"] == 3
    assert data["matched"] == 2
    assert data["count"] == 1
    assert data["comps"][0]["compId"] == "1"
    assert data["gameVersion"] == "19.2d"


def test_service_stats_search_sort_limit(monkeypatch):
    monkeypatch.setattr(service, "DataJ", _FakeDataJ)
    data = service.stats(None, "hero", search="甲")
    assert data["total"] == 3
    assert data["count"] == 2
    # avgPlacement 升序
    assert data["rows"][0]["avgPlacement"] == 4.5
    data2 = service.stats(None, "hero", sort="sampleCount", limit=2)
    assert [r["sampleCount"] for r in data2["rows"]] == [500, 20]


def test_service_stats_unknown_kind():
    with pytest.raises(NotFoundError):
        service.stats(None, "nope")


def test_explorer_resolves_name_to_largest_sample(monkeypatch):
    monkeypatch.setattr(service, "DataJ", _FakeDataJ)
    data = service.explorer(None, heroes=["甲"])
    assert data["filter"]["rules"][0]["targetId"] == "3"
    assert data["filter"]["rules"][0]["targetName"] == "甲"
    assert data["overview"]["battleCount"] == 1


def test_explorer_numeric_id_passthrough(monkeypatch):
    monkeypatch.setattr(service, "DataJ", _FakeDataJ)
    data = service.explorer(None, heroes=["123"], equips=["装"], traits=["羁"], hexes=["海"])
    rules = data["filter"]["rules"]
    assert rules[0]["targetId"] == "123"
    assert [(r["type"], r["targetId"]) for r in rules] == [
        ("hero", "123"),
        ("equip", "9"),
        ("trait", "8"),
        ("hex", "7"),
    ]


def test_explorer_unknown_name(monkeypatch):
    monkeypatch.setattr(service, "DataJ", _FakeDataJ)
    with pytest.raises(NotFoundError):
        service.explorer(None, traits=["不存在的羁绊"])
