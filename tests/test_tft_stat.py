import pytest

from test_tft_fixtures import (
    ALL_DETAIL,
    BAD_PARAM,
    DAY,
    EQUIP_RANK,
    EQUIP_RANKING,
    GROUP_LIST,
    HERO_RANK,
    HERO_RANKING,
    LINEUP_RANK,
    OTHER_ERROR,
    OVERVIEW,
    POSITION,
    RESTRICTED,
    TRAIT_RANK,
    VERSIONS,
    VERSION,
)

from tft_cli import stat
from tft_cli.errors import AccessRestrictedError, ParamError, UpstreamError


def test_norm_date_accepts_two_formats():
    assert stat.norm_date("2027-01-01") == "2027-01-01"
    assert stat.norm_date("20270101") == "2027-01-01"
    assert stat.norm_date(None)


def test_norm_date_rejects_garbage():
    with pytest.raises(ParamError):
        stat.norm_date("2027/01/01")


def test_version_covers_uses_yyyymmddhh_bounds():
    entry = {"start_time": "2026123111", "end_time": "2027010119"}
    assert stat.version_covers(entry, "2027-01-01")
    assert stat.version_covers(entry, "2026-12-31")
    assert not stat.version_covers(entry, "2026-12-30")
    assert not stat.version_covers(entry, "2027-01-02")
    assert not stat.version_covers({}, "2027-01-01")


def test_cube_params_defaults():
    params = stat.overview_params(VERSION, DAY, DAY)
    assert params["queueId"] == '["1100"]'
    assert params["version"] == VERSION
    assert params["stime"] == DAY
    assert params["etime"] == DAY
    assert params["tier"] == ""
    assert params["level"] == ""
    assert params["filterOptions"] == ""


def test_lineup_rank_params_adds_sample_and_limit():
    params = stat.lineup_rank_params(VERSION, DAY, DAY, min_sample=10, limit=100)
    assert params["minSampleSize"] == "10"
    assert params["limit"] == "100"


def test_a_group_param_builders():
    assert stat.hero_ranking_params() == {
        "tier_part": "255",
        "base_price": "255",
        "iqueue_id": "1100",
        "time_type": "d",
    }
    assert stat.equip_ranking_params()["itemtype"] == "-1"
    assert stat.group_list_params() == {
        "queue_id": "1100",
        "tier_part": "255",
        "time_type": "d_grouping_v5",
    }
    detail = stat.detail_params("100601,100602", "10518,6", "100601", "10523,2")
    assert detail["time_type"] == "d_grouping_v3"
    assert detail["champion_content_id"] == "100601,100602"


def test_build_detail_params_from_rank_row():
    row = LINEUP_RANK["data"][0]
    params = stat.build_detail_params(
        champions=row["champion_content_id_num"],
        main_traits=row["main_traits_num"],
        minor_traits=row["minor_traits_num"],
        carry=row["mc_champion_id_num"],
    )
    assert params == {
        "champion_content_id": "100593,100602",
        "main_traits_id": "10560,4",
        "mc_champion_id": "100602",
        "minor_traits_id": "10516,2;10529,1",
    }


def test_trait_param_accepts_strings_and_dicts():
    assert stat._trait_param(["10518,6", "10536,3"]) == "10518,6;10536,3"
    assert stat._trait_param([{"trait_id": "10518", "chess_num": "6"}]) == "10518,6"
    assert stat._trait_param([{"trait_id": "10518", "chess_num": ""}]) == "10518"
    assert stat._trait_param(None) == ""


def test_proxy_returns_data(monkeypatch):
    captured = {}

    def fake_request_json(url, **kwargs):
        captured["url"] = url
        captured["body"] = kwargs["json_body"]
        return VERSIONS

    monkeypatch.setattr(stat, "request_json", fake_request_json)
    data = stat.proxy("tft_recent_versions", {"env": "0"})
    assert data == VERSIONS["data"]
    assert captured["body"]["req_alias"] == "tft_recent_versions"
    assert captured["body"]["is_return_source"] == 0
    assert captured["body"]["version_id"] == "v1"


def test_proxy_maps_result_100_to_param_error(monkeypatch):
    monkeypatch.setattr(stat, "request_json", lambda url, **kwargs: BAD_PARAM)
    with pytest.raises(ParamError):
        stat.proxy("tft_lineup_rank", {})


def test_proxy_maps_result_101_to_access_restricted(monkeypatch):
    monkeypatch.setattr(stat, "request_json", lambda url, **kwargs: RESTRICTED)
    with pytest.raises(AccessRestrictedError) as exc:
        stat.proxy("tft_augment_rank", {})
    assert "访问受限" in str(exc.value)


def test_proxy_maps_other_result_to_upstream_error(monkeypatch):
    monkeypatch.setattr(stat, "request_json", lambda url, **kwargs: OTHER_ERROR)
    with pytest.raises(UpstreamError):
        stat.proxy("tft_hero_rank", {})


def test_proxy_rejects_non_dict_payload(monkeypatch):
    monkeypatch.setattr(stat, "request_json", lambda url, **kwargs: ["oops"])
    with pytest.raises(UpstreamError):
        stat.proxy("tft_hero_rank", {})


def test_normalize_versions_sorted_desc():
    rows = stat.normalize_versions(VERSIONS["data"])
    assert [r["version"] for r in rows] == ["19.2.6202275", "19.2.6179554"]
    assert rows[0]["startDate"] == "2020-01-01"
    assert rows[0]["endDate"] == "2099-12-31"


def test_normalize_overview_rates_and_distributions():
    row = stat.normalize_overview(OVERVIEW["data"])
    assert row["totalGames"] == 350535
    assert row["top4Rate"] == round(190247 / 350535, 4)
    assert row["top1Rate"] == round(50569 / 350535, 4)
    assert row["avgRank"] == 4.282
    assert row["rankDist"][0] == {"key": 1, "count": 50569}
    assert row["levelDist"][1] == {"key": 9, "count": 154290}


def test_normalize_overview_handles_empty():
    row = stat.normalize_overview([])
    assert row["totalGames"] == 0
    assert row["avgRank"] is None
    assert row["rankDist"] == []


def test_parse_dist_rejects_garbage():
    assert stat.parse_dist("not-json") == []
    assert stat.parse_dist(None) == []


def test_rate_guards_zero_total():
    assert stat.rate("10", "0") is None
    assert stat.rate(None, "10") is None
    assert stat.rate("5", "10") == 0.5


def test_normalize_comps_row_shape_without_index():
    rows = stat.normalize_comps(LINEUP_RANK["data"])
    assert len(rows) == 1
    comp = rows[0]
    for key in ("tier", "avgRank", "top4Rate", "top1Rate", "pickRate", "sampleCount", "total", "tag", "lineup", "equips", "params"):
        assert key in comp
    assert comp["tier"] == "A"
    assert comp["avgRank"] == 2.669
    assert comp["top4Rate"] == round(1613 / 1809, 4)
    assert comp["pickRate"] == 0.005
    assert comp["sampleCount"] == 1809
    assert comp["total"] == 350535
    assert comp["tag"] == "8级D牌"
    assert comp["lineup"]["champions"][0] == {"id": "DA_Galio19", "name": "DA_Galio19", "cost": None, "contentId": None}
    assert comp["lineup"]["traits"][0] == {"id": "DA_Arcanist19", "name": "DA_Arcanist19", "count": 2}
    assert comp["equips"]["carry"][0] == {"id": "DA_Deathblade", "name": "DA_Deathblade"}
    assert comp["params"]["main_traits_id"] == "10560,4"


def test_normalize_hero_rank_falls_back_to_id():
    rows = stat.normalize_hero_rank(HERO_RANK["data"])
    assert rows[0]["id"] == "DA_Leona19"
    assert rows[0]["name"] == "DA_Leona19"
    assert rows[0]["useRate"] == 0.383
    assert rows[0]["top4Rate"] == round(77618 / 134410, 4)
    assert rows[0]["sampleCount"] == 134410


def test_normalize_equip_rank_uses_build_fields():
    rows = stat.normalize_equip_rank(EQUIP_RANK["data"])
    assert rows[0]["useRate"] == 0.739
    assert rows[0]["sampleCount"] == 259194
    assert rows[0]["tier"] == "C"


def test_normalize_trait_rank_splits_trait_count():
    rows = stat.normalize_trait_rank(TRAIT_RANK["data"])
    assert rows[0]["traitId"] == "DA_Frontman19"
    assert rows[0]["count"] == 2
    assert rows[0]["id"] == "DA_Frontman19,2"
    assert rows[0]["useRate"] == 0.446
    assert rows[0]["numericId"] is None


def test_normalize_hero_trend_series():
    series = stat.normalize_hero_trend(HERO_RANKING["data"]["details"][0]["list"])
    assert series[0]["cycle"] == "20261231"
    assert series[0]["avgRank"] == 3.459
    assert series[0]["top4Rate"] == 0.6913


def test_normalize_equip_trend_unwraps_data_and_heroes():
    item = EQUIP_RANKING["data"]["details"][0]["list"][0]
    series = stat.normalize_equip_trend([item])
    assert series[0]["topHero"] == "DA_Sona19"
    assert series[0]["heroList"] == ["DA_Sona19", "DA_Rakan19"]
    assert series[0]["avgRank"] == 2.678


def test_normalize_group_list_unit_params_and_fields():
    data = stat.normalize_group_list(GROUP_LIST["data"])
    assert data["dtstatdate"] == "20270101"
    group = data["groups"][0]
    assert group["mainTraitIds"] == ["10518"]
    unit = group["units"][0]
    assert unit["rank"] == 1
    assert unit["top4Rate"] == 0.8373
    assert unit["useCount"] == 6551
    assert unit["population"] == 8
    assert unit["champions"][0]["id"] == "100601"
    assert unit["augments"][0]["id"] == "DA_SubmitToThePit"
    assert unit["starDist"][0]["threeStar"] == 0.9117
    assert unit["params"] == {
        "champion_content_id": "100601,100609",
        "main_traits_id": "10518,6;10536,3",
        "mc_champion_id": "100601",
        "minor_traits_id": "10523,2;10529,1",
    }
    assert data["transfer"][0]["rows"][0]["params"]["champion_content_id"] == "100601,100609"
    assert data["transfer"][0]["rows"][0]["unpopular"] is True


def test_normalize_detail_extracts_sections():
    detail = stat.normalize_detail(ALL_DETAIL["data"])
    assert detail["id"] == "winlineup_AAAA"
    assert detail["lineup"]["population"] == 8
    assert detail["lineup"]["top4Rate"] == 0.8373
    assert detail["lineup"]["coreChampions"][0]["id"] == "100601"
    assert detail["levels"] == [{"level": 8, "avgRank": 3.6, "useCount": 21658, "useRate": 0.4007}]
    assert detail["augments"][0]["avgRankByStreak"]["2"] == 3.099
    assert detail["keyChampions"][0]["threeStar"] == 0.9117
    assert detail["keyChampionEquips"][0]["equips"][0]["useCount"] == 1382
    assert detail["equipSets"][0]["items"][0]["champions"][0]["id"] == "100654"
    assert detail["designateEquips"][0]["equipId"] == "DA_Bodyguard19_Emblem"
    assert detail["levelChangeLineups"][0]["rows"][0]["params"]["main_traits_id"] == "10518,6"


def test_normalize_detail_handles_empty():
    detail = stat.normalize_detail({})
    assert detail["id"] == ""
    assert detail["lineup"]["population"] is None
    assert detail["levels"] == []


def test_normalize_position_sections():
    pos = stat.normalize_position(POSITION["data"])
    assert pos["positions"][0]["id"] == "100601"
    assert pos["positions"][0]["spots"][0]["x"] == 1
    assert pos["finalPositions"][0]["id"] == "100652"
    assert pos["excessive"][0]["winRate"] == 0.5152


def test_emblem_ref_resolves_trait_name():
    class Index:
        def trait(self, trait_id):
            if trait_id == "DA_Bodyguard19":
                return {"name": "护卫"}
            return None

    assert stat.emblem_ref("DA_Bodyguard19_Emblem", Index()) == {"id": "DA_Bodyguard19_Emblem", "name": "护卫", "emblem": True}
    assert stat.emblem_ref("DA_Weird_Emblem", Index()) == {"id": "DA_Weird_Emblem", "name": "DA_Weird_Emblem"}
