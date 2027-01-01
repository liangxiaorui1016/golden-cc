from test_tft_fixtures import CHESS, EQUIPS, HEXES, JOBS, RACES, STATIC_FIXTURES, VERSIONCONFIG

from tft_cli import static
from tft_cli.cache import Cache


def make_index():
    return static.StaticIndex(
        chess=CHESS,
        equips=EQUIPS,
        hexes=HEXES,
        jobs=JOBS,
        races=RACES,
        versionconfig=VERSIONCONFIG,
    )


def test_hero_lookup_by_key_content_id_and_name():
    index = make_index()
    by_key = index.hero("DA_Jhin19")
    assert by_key["name"] == "烬"
    assert by_key["cost"] == 4
    assert by_key["traits"] == ["爵士乐", "枪手"]
    assert by_key["contentId"] == "100601"
    assert index.hero("100601")["name"] == "烬"
    assert index.hero("da_jhin19.png")["name"] == "烬"
    assert index.hero("DA_Leona19")["name"] == "蕾欧娜"


def test_hero_lookup_unknown_falls_back_to_raw_id():
    info = make_index().hero("DA_NotAChampion")
    assert info["name"] is None
    assert info["cost"] is None
    assert info["traits"] == []


def test_equip_lookup_variants():
    index = make_index()
    assert index.equip("DA_ChaliceOfPower")["name"] == "能量圣杯"
    assert index.equip("DA_ChaliceOfPower")["type"] == 9
    assert index.equip("93683")["name"] == "石像鬼石板甲"
    assert index.equip("TFT_Emblem_CHANGEME")["name"] is None


def test_trait_lookup_by_character_id_and_numeric():
    index = make_index()
    job = index.trait("DA_Frontman19")
    assert job["name"] == "重装战士"
    assert job["traitId"] == "10536"
    assert job["kind"] == "job"
    race = index.trait("10518")
    assert race["name"] == "爵士乐"
    assert race["kind"] == "race"
    assert index.trait("DA_Frontman19,2")["name"] == "重装战士"
    assert index.trait("DA_Unknown") is None
    assert index.trait("") is None


def test_augment_lookup_decodes_unicode_escapes():
    index = make_index()
    info = index.augment("DA_AdvancedLoan")
    assert info["name"] == "高级贷款"
    assert info["tier"] == 2
    assert index.augment("95837")["name"] == "高级贷款"
    assert index.augment("DA_Nope")["name"] is None


def test_hex_description_is_decoded_and_stripped():
    rows = make_index().hexes()
    assert rows[0]["name"] == "高级贷款"
    assert rows[0]["description"] == "获得24金币"
    assert rows[0]["id"] == "95837"
    assert rows[0]["key"] == "DA_AdvancedLoan"


def test_champion_and_equip_and_trait_lists():
    index = make_index()
    champions = index.champions()
    assert len(champions) == 2
    assert champions[0]["id"] == "100601"
    assert champions[0]["name"] == "烬"
    assert champions[0]["traits"] == ["爵士乐", "枪手"]
    equips = index.equips()
    assert [e["name"] for e in equips] == ["能量圣杯", "石像鬼石板甲"]
    traits = index.traits()
    assert {t["kind"] for t in traits} == {"job", "race"}
    assert {t["name"] for t in traits} == {"法师", "重装战士", "爵士乐"}
    assert next(t for t in traits if t["name"] == "爵士乐")["levels"] == ["3", "5"]


def test_trait_introduce_strips_html_tags():
    index = make_index()
    job = next(t for t in index.traits() if t["name"] == "法师")
    assert "<br>" not in job["introduce"]
    assert job["introduce"] == "你的队伍获得法术加成 【法师】获得更多"


def test_version_config_rows():
    rows = make_index().version_config()
    assert rows == [{"season": "s19", "name": "棱彩音乐盛典", "versions": ["16.24"], "preVersion": False}]


def test_static_fetches_are_cached_on_disk(tmp_path, monkeypatch):
    calls = []

    def fake_request_json(url, **kwargs):
        calls.append(url)
        return CHESS

    monkeypatch.setattr(static, "request_json", fake_request_json)
    cache = Cache(tmp_path, ttl=60)
    assert static.StaticIndex(cache).hero("DA_Jhin19")["name"] == "烬"
    assert len(calls) == 1
    assert static.StaticIndex(cache).hero("DA_Jhin19")["name"] == "烬"
    assert len(calls) == 1
    assert list(tmp_path.iterdir())


def test_static_index_passes_injected_payload_shape():
    index = static.StaticIndex(chess={"data": CHESS["data"]})
    assert index.hero("DA_Jhin19")["name"] == "烬"


def test_all_static_kinds_available():
    assert set(STATIC_FIXTURES) == {"chess", "equips", "hexes", "jobs", "races", "versionconfig"}
