import hashlib
import json

from jcc_cli.sources.maomi import parse_comp_index, parse_updates_index
from jcc_cli.sources.official import news_sign, parse_basic_config


def test_parse_basic_config():
    text = """
    var mode = '19' // mode
    var season = 'S20' // season
    var id = 'Mode19_S20'
    var channel = '11'
    lineup_url:{
      'Mode19_S20':`https://game.gtimg.cn/images/lol/act/jkzlkauto/json/lineupJson/m20/${channel}/19/lineup_detail_total.json`,
      'other':`https://example.com/x.json`,
    }
    """
    cfg = parse_basic_config(text)
    assert cfg["mode"] == "19"
    assert cfg["season"] == "S20"
    assert cfg["id"] == "Mode19_S20"
    assert cfg["channel"] == "11"
    assert "Mode19_S20" in cfg["lineup_urls"]
    assert "lineupJson" in cfg["lineup_urls"]["Mode19_S20"]


def test_news_sign_matches_formula():
    ts = 1700000000
    expected = hashlib.md5(f"JK_gwJK_gw283{ts}".encode("utf-8")).hexdigest()
    assert news_sign(ts) == expected
    assert len(news_sign(ts)) == 32


def test_parse_maomi_comp_table():
    html = """
    <table>
      <tr><th>梯队</th><th>阵容名称</th><th>平均排名</th><th>前四率</th><th>登顶率</th><th>登场占比</th><th>核心弈子</th></tr>
      <tr><td><span class="badge t0">T0</span></td>
          <td><a href="https://maomitft.com/jcc/comp/sona-smeech-1.html"><b>九五·娑娜&amp;史密奇</b></a></td>
          <td><b>3.68</b></td><td>60.2%</td><td>40.9%</td><td>2.91%</td><td>娑娜、史密奇、蕾欧娜</td></tr>
    </table>
    """
    rows = parse_comp_index(html)
    assert len(rows) == 1
    row = rows[0]
    assert row["tier"] == "T0"
    assert row["name"] == "九五·娑娜&史密奇"
    assert row["slug"] == "sona-smeech-1"
    assert row["avgPlacement"] == 3.68
    assert row["top4Rate"] == 60.2
    assert row["core"] == "娑娜、史密奇、蕾欧娜"


def test_parse_maomi_updates_index():
    html = """
    <a href="https://maomitft.com/jcc/updates/19-2d.html">19.2d 公告</a>
    <a href="https://maomitft.com/jcc/updates/index.html">索引</a>
    <a href="https://maomitft.com/jcc/updates/19-2d.html">重复</a>
    <a href="https://maomitft.com/jcc/updates/19-1.html">19.1 公告</a>
    """
    items = parse_updates_index(html)
    assert [i["slug"] for i in items] == ["19-2d", "19-1"]
    assert items[0]["title"] == "19.2d 公告"
