import pytest

from test_tft_fixtures import (
    ALL_DETAIL,
    DAY,
    EMPTY_DETAIL,
    STATIC_FIXTURES,
    VERSION,
    proxy_response,
)

from tft_cli import service, stat, static
from tft_cli.cache import Cache
from tft_cli.errors import AccessRestrictedError, NotFoundError, ParamError, UpstreamError


@pytest.fixture
def offline(tmp_path, monkeypatch):
    state = {"calls": [], "detail": ALL_DETAIL, "fail": None}

    def fake_request_json(url, **kwargs):
        alias = kwargs["json_body"]["req_alias"]
        state["calls"].append(alias)
        if state["fail"] == alias:
            raise UpstreamError("boom")
        if alias == "tft_lineup_all_detail":
            return state["detail"]
        return proxy_response(alias)

    monkeypatch.setattr(stat, "request_json", fake_request_json)
    for kind, payload in STATIC_FIXTURES.items():
        monkeypatch.setattr(static, "fetch_" + kind, lambda cache=None, _payload=payload: _payload)
    state["cache"] = Cache(tmp_path, ttl=600)
    return state


def test_infos_is_offline():
    data = service.infos()
    assert data["name"] == "tft-cli"
    assert data["queueId"] == "1100"
    assert {s["id"] for s in data["sources"]} == {"mlol", "gtimg"}


def test_versions_lists_newest_first(offline):
    data = service.versions(offline["cache"])
    assert data["latest"] == VERSION
    assert [v["version"] for v in data["versions"]] == [VERSION, "19.2.6179554"]


def test_status_ok_with_both_sources(offline):
    data = service.status(offline["cache"])
    assert data["ok"] is True
    sources = {s["source"]: s for s in data["sources"]}
    assert sources["mlol"]["version"] == VERSION
    assert sources["gtimg"]["version"] == "16.24"


def test_status_reports_failure(offline):
    offline["fail"] = "tft_recent_versions"
    data = service.status(offline["cache"])
    assert data["ok"] is False
    sources = {s["source"]: s for s in data["sources"]}
    assert sources["mlol"]["ok"] is False
    assert "boom" in sources["mlol"]["detail"]


def test_resolve_window_defaults_to_latest_and_today(offline):
    win = service.resolve_window(offline["cache"])
    assert win["version"] == VERSION
    assert len(win["date"]) == 10


def test_resolve_window_explicit_version_and_day(offline):
    win = service.resolve_window(offline["cache"], version="19.2.6179554", day=DAY)
    assert win["version"] == "19.2.6179554"
    assert win["date"] == DAY


def test_resolve_window_rejects_unknown_version(offline):
    with pytest.raises(ParamError) as exc:
        service.resolve_window(offline["cache"], version="9.9.9")
    assert "可用版本" in str(exc.value)


def test_resolve_window_rejects_day_outside_range(offline, monkeypatch):
    monkeypatch.setattr(
        service,
        "versions",
        lambda cache: {
            "versions": [
                {
                    "version": "19.2.1",
                    "startTime": "2026123111",
                    "endTime": "2027010119",
                    "startDate": "2026-12-31",
                    "endDate": "2027-01-01",
                }
            ],
            "latest": "19.2.1",
            "count": 1,
        },
    )
    with pytest.raises(ParamError) as exc:
        service.resolve_window(None, day="2026-12-01")
    assert "统计区间" in str(exc.value)


def _stale_versions(monkeypatch):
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
            "today": "2030-05-05",
        },
    )


def test_resolve_window_fallback_carries_note(offline, monkeypatch):
    _stale_versions(monkeypatch)
    win = service.resolve_window(None)
    assert win["version"] == "19.2.1"
    assert win["date"] == "2020-01-02"
    assert "不在任何统计版本区间内" in win["note"]
    assert "2020-01-02" in win["note"]


def test_resolve_window_explicit_args_have_no_note(offline, monkeypatch):
    _stale_versions(monkeypatch)
    assert service.resolve_window(None, version="19.2.1", day="2020-01-01")["note"] is None
    assert service.resolve_window(None, day="2020-01-01")["note"] is None


def test_overview_payload_includes_fallback_note(offline, monkeypatch):
    _stale_versions(monkeypatch)
    data = service.overview(offline["cache"])
    assert data["date"] == "2020-01-02"
    assert "不在任何统计版本区间内" in data["note"]


def test_comps_payload_has_no_note_when_in_range(offline):
    data = service.comps(offline["cache"], day=DAY)
    assert "note" not in data


def test_b_tier_accepts_only_empty(offline):
    assert service.b_tier(None) == ""
    assert service.b_tier("all") == ""
    assert service.b_tier("255") == ""
    with pytest.raises(ParamError):
        service.b_tier("2")


def test_tier_part_mapping():
    assert service.tier_part(None) == "255"
    assert service.tier_part("all") == "255"
    assert service.tier_part("2") == "2"
    assert service.tier_part("master") == "0"
    with pytest.raises(ParamError):
        service.tier_part("mythic")


def test_overview_passes_window_to_upstream(offline):
    data = service.overview(offline["cache"], day=DAY)
    assert data["version"] == VERSION
    assert data["date"] == DAY
    assert data["overview"]["totalGames"] == 350535
    assert "tft_match_overview" in offline["calls"]


def test_overview_raises_when_no_games(offline, monkeypatch):
    monkeypatch.setattr(stat, "normalize_overview", lambda data: {"totalGames": 0})
    with pytest.raises(NotFoundError):
        service.overview(offline["cache"], day=DAY)


def test_comps_names_resolved_from_static(offline):
    data = service.comps(offline["cache"], day=DAY, limit=0)
    comp = data["comps"][0]
    assert comp["lineup"]["champions"][0]["name"] == "DA_Galio19"
    assert comp["lineup"]["mainCarry"]["name"] == "烬"
    assert comp["equips"]["carry"][0]["name"] == "DA_Deathblade"
    assert comp["lineup"]["traits"][0]["name"] == "法师"
    assert comp["params"]["champion_content_id"] == "100593,100602"
    assert data["count"] == 1


def test_comps_limit_slices_top_rows(offline):
    data = service.comps(offline["cache"], day=DAY, limit=1)
    assert len(data["comps"]) == 1
    assert data["total"] == 1


def test_comps_cached_between_calls(offline):
    service.comps(offline["cache"], day=DAY)
    before = offline["calls"].count("tft_lineup_rank")
    service.comps(offline["cache"], day=DAY)
    assert offline["calls"].count("tft_lineup_rank") == before == 1


def test_comp_detail_requires_all_four_params(offline):
    with pytest.raises(ParamError) as exc:
        service.comp_detail(offline["cache"], champions="100601")
    message = str(exc.value)
    assert "--traits" in message
    assert "--carry" in message
    assert "--minors" in message


def test_comp_detail_from_comps_params(offline):
    comps = service.comps(offline["cache"], day=DAY)
    params = comps["comps"][0]["params"]
    data = service.comp_detail(
        offline["cache"],
        champions=params["champion_content_id"],
        main_traits=params["main_traits_id"],
        carry=params["mc_champion_id"],
        minors=params["minor_traits_id"],
        tier="2",
    )
    assert data["found"] is True
    assert data["params"]["tier_part"] == "2"
    assert data["params"]["champion_content_id"] == "100593,100602"
    assert data["detail"]["lineup"]["population"] == 8
    assert data["detail"]["augments"][0]["name"] == "黑客"
    assert data["position"] is None


def test_comp_detail_with_position(offline):
    data = service.comp_detail(
        offline["cache"],
        champions="100601,100602",
        main_traits="10560,4",
        carry="100602",
        minors="10516,2",
        with_position=True,
    )
    assert data["position"]["positions"][0]["spots"][0]["x"] == 1
    assert "tft_lineup_position" in offline["calls"]


def test_comp_detail_reports_missing_samples(offline):
    offline["detail"] = EMPTY_DETAIL
    data = service.comp_detail(
        offline["cache"],
        champions="100601",
        main_traits="10518,6",
        carry="100601",
        minors="10523,2",
    )
    assert data["found"] is False
    assert "无统计样本" in data["hint"]


def test_groups_truncates_by_default(offline, monkeypatch):
    many = {
        "dtstatdate": "20270101",
        "period": "20270101",
        "main_traits_data": [
            {
                "id": f"g{i}",
                "group_id": f"gid{i}",
                "main_trait_list": ["10518"],
                "score": 2.0 + i,
                "info": {"main_c_chess_id": "100601", "list": []},
            }
            for i in range(15)
        ],
        "transfer_traits_data": [],
    }
    monkeypatch.setattr(stat, "proxy", lambda alias, params, version_id="v1": many)
    data = service.groups(offline["cache"], limit=3)
    assert data["totalGroups"] == 15
    assert data["count"] == 3
    assert data["truncated"] is True
    assert "transfer" not in data


def test_groups_full_returns_everything(offline):
    data = service.groups(offline["cache"], tier="2", full=True)
    assert data["tierPart"] == "2"
    assert data["count"] == data["totalGroups"] == 1
    assert data["truncated"] is False
    assert data["transfer"][0]["mainTraitIds"] == ["10518"]
    assert data["groups"][0]["units"][0]["mainCarry"]["name"] == "烬"


def test_hero_stats_search_attaches_trend(offline):
    data = service.hero_stats(offline["cache"], day=DAY, search="蕾欧娜")
    assert data["count"] == 1
    assert data["rows"][0]["name"] == "蕾欧娜"
    assert data["rows"][0]["cost"] == 3
    assert data["trend"]["series"][0]["cycle"] == "20261231"
    assert data["trend"]["alias"] == "tft_hero_ranking"


def test_hero_stats_search_without_match(offline):
    data = service.hero_stats(offline["cache"], day=DAY, search="不存在的英雄")
    assert data["matched"] == 0
    assert data["trend"] is None


def test_equip_stats_names_and_trend(offline):
    data = service.equip_stats(offline["cache"], day=DAY, search="石像鬼")
    assert data["rows"][0]["name"] == "石像鬼石板甲"
    assert data["trend"]["series"][0]["topHero"] == "DA_Sona19"


def test_trait_stats_names(offline):
    data = service.trait_stats(offline["cache"], day=DAY, search="重装")
    assert data["rows"][0]["name"] == "重装战士"
    assert data["rows"][0]["numericId"] == "10536"


def test_augment_stats_is_access_restricted(offline):
    with pytest.raises(AccessRestrictedError):
        service.augment_stats(offline["cache"], day=DAY)


def test_static_list_kinds(offline):
    champions = service.static_list(offline["cache"], "champions", search="烬")
    assert champions["count"] == 1
    assert champions["rows"][0]["cost"] == 4
    equips = service.static_list(offline["cache"], "equips")
    assert equips["total"] == 2
    hexes = service.static_list(offline["cache"], "hexes", search="高级")
    assert hexes["rows"][0]["name"] == "高级贷款"
    traits = service.static_list(offline["cache"], "traits", limit=1)
    assert traits["count"] == 1
    assert traits["total"] == 3


def test_static_list_rejects_unknown_kind(offline):
    with pytest.raises(ParamError):
        service.static_list(offline["cache"], "dragons")
