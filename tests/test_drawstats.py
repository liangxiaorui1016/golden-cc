import math

import pytest

from jcc_cli import drawstats
from jcc_cli.drawstats import StatsError


def test_chi_square_survival_known_values():
    assert math.isclose(drawstats.chi2_sf(3.841458820694124, 1), 0.05, abs_tol=1e-6)
    assert math.isclose(drawstats.chi2_sf(9.487729036781154, 4), 0.05, abs_tol=1e-6)
    assert drawstats.chi2_sf(0.0, 3) == 1.0
    with pytest.raises(StatsError):
        drawstats.chi2_sf(1.0, 0)


def test_noncentral_chi_square_power_and_sample_size():
    low = drawstats.chi_square_power(500, 0.05, 4)
    high = drawstats.chi_square_power(5000, 0.05, 4)
    assert low < high
    needed = drawstats.required_slots_chi_square(0.05, 4, power=0.8)
    assert drawstats.chi_square_power(needed, 0.05, 4) >= 0.8
    assert drawstats.chi_square_power(needed - 1, 0.05, 4) < 0.8


def test_wilson_and_difference_intervals():
    interval = drawstats.wilson_interval(50, 100)
    assert interval["point"] == 0.5
    assert 0.39 < interval["low"] < 0.41
    assert 0.59 < interval["high"] < 0.61
    empty = drawstats.wilson_interval(0, 0)
    assert empty["low"] is None

    diff = drawstats.difference_interval(10, 20, 5, 20)
    assert diff["difference"] == pytest.approx(0.25)
    assert diff["low"] <= diff["difference"] <= diff["high"]
    with pytest.raises(StatsError):
        drawstats.wilson_interval(5, 4)


def test_fisher_exact_known_example():
    result = drawstats.fisher_exact_2x2([[8, 2], [1, 5]])
    assert math.isclose(result["pValue"], 0.03496503496503497, abs_tol=1e-12)
    assert result["oddsRatio"] == pytest.approx(20.0)


def test_holm_adjust_and_order():
    assert drawstats.holm_adjust([0.01, 0.04, 0.03]) == pytest.approx([0.03, 0.06, 0.06])
    assert drawstats.holm_adjust([]) == []
    assert drawstats.holm_adjust([0.5, 0.5]) == pytest.approx([1.0, 1.0])


def test_runs_test_detects_alternation():
    alternating = [1, 0, 1, 0, 1, 0, 1, 0]
    result = drawstats.runs_test([alternating])
    assert result["testable"]
    assert result["z"] > 2
    assert result["pValue"] < 0.05
    flat = [1, 1, 1, 1, 0, 0, 0, 0]
    assert drawstats.runs_test([flat])["z"] < 0
    assert not drawstats.runs_test([[1, 1, 1]])["testable"]


def test_cochran_armitage_trend_increasing_hazard():
    groups = [(0, 100, 10), (1, 100, 20), (2, 100, 30)]
    result = drawstats.cochran_armitage_trend(groups)
    assert result["testable"]
    assert result["z"] > 3
    assert result["pValue"] < 0.001
    flat = drawstats.cochran_armitage_trend([(0, 100, 50), (1, 100, 50)])
    assert flat["testable"]
    assert flat["z"] == pytest.approx(0.0)


def test_goodness_merges_sparse_categories():
    # 等级 3：75/25/0/0/0，后三类应合并。
    observed = [75.0, 20.0, 3.0, 2.0, 0.0]
    expected = [75.0, 25.0, 0.0, 0.0, 0.0]
    result = drawstats.chi_square_goodness(observed, expected, labels=["1", "2", "3", "4", "5"])
    assert result["testable"]
    assert result["df"] == 1
    assert len(result["categories"]) == 2
    # 单一结果（等级 1）没有可检验的变异。
    flat = drawstats.chi_square_goodness([100, 0, 0, 0, 0], [100, 0, 0, 0, 0])
    assert flat["testable"] is False


def test_contingency_validity_flag():
    table = [[10, 2], [3, 8]]
    result = drawstats.chi_square_contingency(table)
    assert result["df"] == 1
    assert result["pValue"] < 0.05
    sparse = drawstats.chi_square_contingency([[1, 0], [0, 1]])
    assert sparse["validApproximation"] is False


def test_correlation_and_sample_size_helpers():
    pairs = [(1, 2), (2, 4), (3, 6), (4, 8)]
    result = drawstats.pearson_correlation(pairs)
    assert result["testable"]
    assert result["r"] == pytest.approx(1.0)
    assert result["nPairs"] == 4
    assert not drawstats.pearson_correlation([(1, 1), (2, 2)])["testable"]

    assert drawstats.required_slots_proportion_ci(0.15, 0.02) > drawstats.required_slots_proportion_ci(0.15, 0.03)
    assert drawstats.required_per_group_two_proportions(0.5, 0.6) > 100
    assert drawstats.required_pairs_for_correlation(0.2) > drawstats.required_pairs_for_correlation(0.4)
    with pytest.raises(StatsError):
        drawstats.required_per_group_two_proportions(0.5, 0.5)
