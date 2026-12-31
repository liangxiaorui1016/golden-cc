import json
import math

import pytest
from click.testing import CliRunner

from jcc_cli.cli import cli
from jcc_cli.errors import JccError
from jcc_cli.mcp import HANDLERS, TOOLS, handle_message
from jcc_cli.odds import OddsError, compute_odds, monte_carlo, parse_targets


def test_parse_target_forms():
    assert parse_targets(["娑娜:5:2"]) == [{"name": "娑娜", "cost": 5, "removed": 2}]
    assert parse_targets(["5:1"]) == [{"name": "目标1", "cost": 5, "removed": 1}]
    assert parse_targets([{"cost": 4}]) == [{"name": "目标1", "cost": 4, "removed": 0}]


def test_invalid_inputs():
    with pytest.raises(OddsError):
        compute_odds(7, [])
    with pytest.raises(OddsError):
        compute_odds(11, [{"cost": 5}])
    with pytest.raises(OddsError):
        compute_odds(7, [{"cost": 6}])
    with pytest.raises(OddsError):
        compute_odds(7, [{"cost": 4}], shop_size=0)
    with pytest.raises(OddsError):
        compute_odds(7, [{"cost": 4}], rolls=0)


def test_shop_hit_formula_and_expectation():
    data = compute_odds(7, [{"cost": 4}], rolls=10)
    # 一次商店的独立随机近似：每格概率 = 15% × 10/220
    per_slot = 0.15 * 10 / 220
    approx = 1 - (1 - per_slot) ** 5
    assert math.isclose(data["shopHitProbability"], approx, abs_tol=0.001)
    assert data["levelOdds"]["4"] == 15
    assert data["targets"][0]["remaining"] == 10
    assert math.isclose(data["rollsHitProbability"], 1 - (1 - data["shopHitProbability"]) ** 10, abs_tol=1e-12)
    assert math.isclose(data["expectedRolls"], 1 / data["shopHitProbability"], abs_tol=1e-12)
    assert math.isclose(data["expectedGold"], 2 / data["shopHitProbability"], abs_tol=1e-12)
    assert data["expectedRolls"] < data["expectedGold"]


def test_monte_carlo_matches_exact_within_point_one_percent():
    targets = [{"name": "A", "cost": 4, "removed": 3}, {"name": "B", "cost": 5, "removed": 1}]
    data = compute_odds(8, targets)
    mc = monte_carlo(8, targets, trials=600_000, seed=7)
    assert abs(mc - data["shopHitProbability"]) <= 0.001


def test_targets_sharing_cost_are_summed():
    single = compute_odds(7, [{"name": "A", "cost": 4, "removed": 0}])
    double = compute_odds(7, [{"name": "A", "cost": 4, "removed": 0}, {"name": "B", "cost": 4, "removed": 0}])
    assert double["shopHitProbability"] > single["shopHitProbability"]
    assert double["perCost"][3]["targetRemaining"] == 20
    # 移除张数应从目标剩余和该费用总牌池同时扣除
    removed = compute_odds(7, [{"name": "A", "cost": 4, "removed": 4}])
    assert removed["targets"][0]["remaining"] == 6
    assert removed["perCost"][3]["costPoolRemaining"] == 216


def test_other_removed_and_custom_config():
    data = compute_odds(
        7,
        [{"cost": 4}],
        pool_base={1: 30, 2: 25, 3: 18, 4: 10, 5: 9},
        hero_counts={1: 15, 2: 18, 3: 16, 4: 22, 5: 19},
        pool_removed={4: 90},
        level_odds={7: (19, 30, 35, 15, 1)},
        gold=20,
    )
    assert data["perCost"][3]["costPoolRemaining"] == 220 - 90 - 0 - 0
    assert data["gold"] == 20
    assert data["maxRollsWithGold"] == 10
    assert 0 <= data["goldRollsHitProbability"] <= 1


def test_no_target_copies_left():
    data = compute_odds(7, [{"cost": 4, "removed": 10}], pool_base={4: 10, 1: 30, 2: 25, 3: 18, 5: 9})
    assert data["shopHitProbability"] == 0
    assert data["expectedRolls"] is None


def test_cli_json_odds():
    result = CliRunner().invoke(cli, ["--json", "odds", "--level", "7", "--target", "娑娜:5:2", "--rolls", "10"])
    assert result.exit_code == 0, result.output
    data = json.loads(result.output)
    assert data["ok"] is True
    assert data["mode"] == "static-math"
    assert data["level"] == 7
    assert data["targets"][0]["remaining"] == 7


def test_cli_text_odds():
    result = CliRunner().invoke(cli, ["odds", "--level", "7", "--target", "5:2"])
    assert result.exit_code == 0, result.output
    assert "当前商店至少出 1 张" in result.output
    assert "期望金币" in result.output
    assert "云顶 S19 参考" in result.output


def test_mcp_tool_registered_and_callable(tmp_path):
    from jcc_cli.cache import Cache

    cache = Cache(tmp_path, enabled=False)
    assert "jcc_odds" in HANDLERS
    assert {t["name"] for t in TOOLS} == set(HANDLERS)
    reply = handle_message(
        {
            "jsonrpc": "2.0",
            "id": 9,
            "method": "tools/call",
            "params": {"name": "jcc_odds", "arguments": {"level": 7, "targets": [{"cost": 5, "removed": 1}]}},
        },
        cache,
    )
    assert reply["result"]["isError"] is False
    payload = json.loads(reply["result"]["content"][0]["text"])
    assert payload["ok"] is True
    assert payload["shopHitProbability"] > 0
