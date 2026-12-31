from jcc_cli import service
from jcc_cli.changes import (
    aggregate_change_directions,
    classify_direction,
    diff_version_data,
    match_announcement,
    merge_change_items,
    parse_announcement,
)

ANNOUNCEMENT = """【棱彩音乐盛典·平衡性调整】
——英雄调整
安妮
护盾值：325/375/525(法术加成) ⇒ 300/350/475(法术加成)
萨勒芬妮
伤害：520/780/1150 ⇒ 470/675/1035
额外音符伤害：20/30/45 ⇒ 18/27/40
——羁绊调整
护卫
(6)护卫的护甲和魔抗：105 ⇒ 100
——装备调整
投机者之刃
掉落金币概率：6% ⇒ 5%
顽强不屈
现在会在装备说明中标明“唯一 - 每个弈子仅限1件”
【大橘大利·平衡性调整】
——赛季内容调整
皮尔特沃夫秩序钥匙
不再提供皮尔特沃夫羁绊。
伤害增幅：20% ⇒ 30%
——卡牌调整
解锁天梯
解锁弈子获得的金币：2 ⇒ 1
大奖的金币：40 ⇒ 50
——大橘大利·周末活动
12月25日0点起，至12月27日，开启周末活动!
【优化与修复】
修复了若干已知问题。
"""


def _by_name(items):
    return {item["name"]: item for item in items}


def test_parse_announcement_sections_and_changes():
    items = parse_announcement(ANNOUNCEMENT)["items"]
    by_name = _by_name(items)
    assert set(by_name) == {
        "安妮",
        "萨勒芬妮",
        "护卫",
        "投机者之刃",
        "顽强不屈",
        "皮尔特沃夫秩序钥匙",
        "解锁天梯",
    }
    assert by_name["安妮"]["category"] == "hero"
    assert by_name["安妮"]["change"] == "adjusted"
    assert by_name["安妮"]["direction"] == "nerf"
    assert by_name["安妮"]["confidence"] == "confirmed"
    assert by_name["萨勒芬妮"]["detail"].count("⇒") == 2
    assert by_name["萨勒芬妮"]["direction"] == "nerf"
    assert by_name["护卫"]["category"] == "trait"
    assert by_name["投机者之刃"]["category"] == "equip"
    assert by_name["投机者之刃"]["direction"] == "nerf"
    assert by_name["顽强不屈"]["detail"] == "现在会在装备说明中标明“唯一 - 每个弈子仅限1件”"
    assert by_name["皮尔特沃夫秩序钥匙"]["category"] == "mechanic"
    assert by_name["皮尔特沃夫秩序钥匙"]["direction"] == "mixed"
    assert by_name["解锁天梯"]["direction"] == "mixed"
    assert all(item["sources"] == [] for item in items)


def test_parse_announcement_added_and_pending():
    text = """【大橘大利·调整】
——卡牌新增
一步到位
3-5阶段你所有的资源会被转化为一套合理的新阵容。
——卡牌调整
棱彩之选 II
阶段：4-3 ⇒ 4-1
测试英雄
生命值：100 ⇒ 120，护甲：50 ⇒ 60
——强化符文调整
【XX之环】类强化符文现在会将弈子直接送到备战席。
——大橘大利·活动
限时活动，不计入调整。
【优化与修复】
修复了若干已知问题。
"""
    parsed = parse_announcement(text)
    items = parsed["items"]
    added = [item for item in items if item["change"] == "added"]
    assert [item["name"] for item in added] == ["一步到位"]
    assert added[0]["category"] == "mechanic"
    stage = next(item for item in items if item["name"] == "棱彩之选 II")
    assert stage["direction"] == "unknown"
    multi = next(item for item in items if item["name"] == "测试英雄")
    assert multi["confidence"] == "pending"
    unnamed = [item for item in items if item["unnamed"]]
    assert len(unnamed) == 1
    assert unnamed[0]["confidence"] == "pending"
    assert all(item["name"] != "限时活动" for item in items)


def test_parse_announcement_no_adjust_section_warns():
    parsed = parse_announcement("【商品更新】\n新品上架。")
    assert parsed["items"] == []
    assert any("调整" in warning for warning in parsed["warnings"])


def test_diff_version_data_added_removed_adjusted():
    old = {
        "1": {"id": "1", "name": "甲", "skillDesc": "造成100伤害"},
        "2": {"id": "2", "name": "乙", "skillDesc": "护盾值：50"},
        "3": {"id": "3", "name": "丙", "skillDesc": "不变"},
    }
    new = {
        "1": {"id": "1", "name": "甲", "skillDesc": "造成120伤害"},
        "3": {"id": "3", "name": "丙", "skillDesc": "不变"},
        "4": {"id": "4", "name": "丁", "skillDesc": "新英雄"},
    }
    items = diff_version_data("chess", old, new)
    by_key = {(item["change"], item["name"]): item for item in items}
    assert ("added", "丁") in by_key
    assert ("removed", "乙") in by_key
    adjusted = by_key[("adjusted", "甲")]
    assert adjusted["numeric"] is True
    assert any(c["old"] == "100" and c["new"] == "120" for c in adjusted["changes"])
    # 版本数据只给字段名（如「技能描述」），没有属性语义时方向保持未知。
    assert adjusted["direction"] == "unknown"


def test_diff_version_data_name_change_and_whitespace_only_ignored():
    old = {"1": {"id": "1", "name": "旧名字", "desc": "伤害 100 点"}}
    new = {"1": {"id": "1", "name": "新名字", "desc": "伤害100点"}}
    items = diff_version_data("equip", old, new)
    assert len(items) == 1
    labels = [c["label"] for c in items[0]["changes"]]
    assert labels == ["名称"]
    assert items[0]["changes"][0]["old"] == "旧名字"
    assert items[0]["changes"][0]["new"] == "新名字"


def test_merge_announcement_and_data_sources_dedupe():
    announcement_items = parse_announcement(
        "【棱彩音乐盛典·平衡性调整】\n——羁绊调整\n护卫\n(6)护卫的护甲和魔抗：105 ⇒ 100\n"
    )["items"]
    for item in announcement_items:
        item["sources"] = [{"kind": "announcement", "announcementId": "1", "date": "2026-12-23"}]
    data_items = diff_version_data(
        "trait",
        {"1": {"id": "1", "name": "护卫", "desc2": "(6)获得105护甲"}},
        {"1": {"id": "1", "name": "护卫", "desc2": "(6)获得100护甲"}},
    )
    for item in data_items:
        item["sources"] = [{"kind": "versionData", "file": "trait.js", "url": "https://x/trait.js"}]
    merged = merge_change_items([*announcement_items, *data_items])
    assert len(merged) == 1
    item = merged[0]
    assert item["direction"] == "nerf"
    assert len(item["sources"]) == 2
    assert {source["kind"] for source in item["sources"]} == {"announcement", "versionData"}
    assert item["detail"].count("105") == 1


def test_classify_direction_and_aggregate():
    assert classify_direction("护盾值", "325", "300") == "nerf"
    assert classify_direction("伤害", "100", "120") == "buff"
    assert classify_direction("阶段", "4-3", "4-1") == "unknown"
    assert classify_direction("初始/最大法力值", "30/70", "30/65") == "buff"
    assert classify_direction("受到伤害", "100", "80") == "buff"
    assert classify_direction("解锁弈子获得的金币", "2", "1") == "nerf"
    assert (
        aggregate_change_directions(
            [
                {"label": "伤害增幅", "old": "20%", "new": "30%"},
                {"label": "", "old": "", "new": "", "text": "不再提供某羁绊。"},
            ]
        )
        == "mixed"
    )


def test_match_announcement_by_version_date():
    entry = {"version_start_time": "2026-12-23"}
    news = [
        {"id": "1", "title": "《金铲铲之战》19.2d版本 12月24日更新公告", "publishTime": "2026-12-23 19:00:00"},
        {"id": "2", "title": "《金铲铲之战》19.2e版本 12月31日更新公告", "publishTime": "2026-12-30 19:00:00"},
        {"id": "3", "title": "《金铲铲之战》12月11日更新 问题修复公告", "publishTime": "2026-12-23 10:00:00"},
    ]
    matched = match_announcement(entry, news)
    assert matched["id"] == "1"


class _FakeOfficial:
    versions = [
        {"version": "1.0", "season": "S1", "name": "测试赛季", "version_start_time": "2026-01-01"},
        {"version": "1.1", "season": "S1", "name": "测试赛季", "version_start_time": "2026-01-08"},
    ]
    news_items = [
        {"id": "doc-1.1", "title": "《金铲铲之战》1.1版本 1月9日更新公告", "publishTime": "2026-01-08 19:00:00"},
        {"id": "doc-1.0", "title": "《金铲铲之战》1.0版本 1月2日更新公告", "publishTime": "2026-01-01 19:00:00"},
    ]
    detail_text = (
        "【测试赛季·平衡性调整】\n——英雄调整\n甲\n伤害：100 ⇒ 120\n乙\n未知变化，需要确认。\n"
        "——装备调整\n某装备\n护盾值：30 ⇒ 25\n"
    )
    data = {
        "1.0": {
            "chess": {"1": {"id": "1", "name": "甲", "skillDesc": "造成100伤害"}},
            "equip": {},
            "trait": {},
            "hex": {},
        },
        "1.1": {
            "chess": {
                "1": {"id": "1", "name": "甲", "skillDesc": "造成120伤害"},
                "2": {"id": "2", "name": "丙", "skillDesc": "新英雄"},
            },
            "equip": {"9": {"id": "9", "name": "某装备", "desc": "护盾值：25"}},
            "trait": {},
            "hex": {},
        },
    }

    def __init__(self, cache=None):
        self.cache = cache

    def current_versions(self):
        return self.versions

    def news(self, start=0, limit=10):
        return {"items": self.news_items, "total": len(self.news_items)}

    def news_detail(self, doc_id):
        return {"id": doc_id, "text": self.detail_text}

    def version_data(self, entry, kind):
        return {
            "kind": kind,
            "version": entry["version"],
            "url": f"https://example.invalid/{entry['version']}/{kind}.js",
            "rows": self.data[entry["version"]][kind],
        }


def test_service_changes_filters_and_sources(monkeypatch):
    monkeypatch.setattr(service, "Official", _FakeOfficial)
    data = service.changes(None, "1.0", "1.1")
    assert data["from"]["version"] == "1.0"
    assert data["to"]["version"] == "1.1"
    assert data["to"]["announcement"]["id"] == "doc-1.1"
    assert data["warnings"] == []
    items = data["items"]
    names = {item["name"] for item in items}
    assert {"甲", "乙", "丙", "某装备"} <= names
    heros = data["groups"]["hero"]
    assert [item["name"] for item in heros["added"]] == ["丙"]
    jia = next(item for item in heros["adjusted"] if item["name"] == "甲")
    assert jia["direction"] == "buff"
    assert all(source.get("kind") for item in items for source in item["sources"])

    nerf_only = service.changes(None, "1.0", "1.1", only="nerf")
    assert {item["name"] for item in nerf_only["items"]} == {"某装备"}
    keyword = service.changes(None, "1.0", "1.1", keyword="护盾")
    assert {item["name"] for item in keyword["items"]} == {"某装备"}
    category = service.changes(None, "1.0", "1.1", categories=["mechanic"])
    assert category["items"] == []
    assert category["summary"]["total"] == 0


def test_service_changes_missing_announcement_warns(monkeypatch):
    class _NoNews(_FakeOfficial):
        news_items = []

    monkeypatch.setattr(service, "Official", _NoNews)
    data = service.changes(None, "1.0", "1.1")
    assert any("未找到版本 1.1 对应的官方更新公告" in warning for warning in data["warnings"])
    assert {item["name"] for item in data["items"]} >= {"甲", "丙", "某装备"}
    assert data["to"]["announcement"] is None


def test_service_changes_rejects_same_or_reversed_version(monkeypatch):
    monkeypatch.setattr(service, "Official", _FakeOfficial)
    for args in (("1.1", "1.1"), ("1.1", "1.0")):
        try:
            service.changes(None, *args)
        except Exception as exc:  # noqa: BLE001
            assert "版本" in str(exc) or "早于" in str(exc)
        else:  # pragma: no cover - 失败路径
            raise AssertionError(f"expected error for {args}")
