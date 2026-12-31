"""抽牌研究用的小型统计工具（仅标准库，纯函数）。

这些函数只做描述统计与假设检验，不做任何游戏内读取，也不预测抽牌。
"""

from __future__ import annotations

import math
from statistics import NormalDist
from typing import Any, Iterable, Sequence


class StatsError(ValueError):
    """统计输入错误。"""


def normal_cdf(x: float) -> float:
    return NormalDist().cdf(x)


def normal_sf(x: float) -> float:
    # NormalDist 没有 sf(); 用对称性 P(Z > x) = P(Z < -x) 保持尾部精度。
    return NormalDist().cdf(-x)


def z_value(confidence: float = 0.95) -> float:
    if not 0 < confidence < 1:
        raise StatsError("confidence 必须在 (0, 1) 内")
    return NormalDist().inv_cdf(0.5 + confidence / 2)


def wilson_interval(successes: int, n: int, confidence: float = 0.95) -> dict[str, Any]:
    """二项比例的 Wilson 置信区间（比正态近似在边界/小样本更稳）。"""
    if n < 0 or successes < 0 or successes > n:
        raise StatsError("successes/n 不合法")
    if n == 0:
        return {"successes": successes, "n": 0, "point": None, "low": None, "high": None}
    z = z_value(confidence)
    p = successes / n
    denom = 1.0 + z * z / n
    center = (p + z * z / (2.0 * n)) / denom
    half = z * math.sqrt(p * (1.0 - p) / n + z * z / (4.0 * n * n)) / denom
    return {
        "successes": successes,
        "n": n,
        "point": p,
        "low": max(0.0, center - half),
        "high": min(1.0, center + half),
    }


def _wilson_bounds(successes: int, n: int, confidence: float) -> tuple[float, float]:
    interval = wilson_interval(successes, n, confidence)
    return float(interval["low"]), float(interval["high"])


def difference_interval(
    successes_a: int, n_a: int, successes_b: int, n_b: int, confidence: float = 0.95
) -> dict[str, Any]:
    """两比例差 a-b 的 Newcombe 混合得分置信区间。"""
    if n_a <= 0 or n_b <= 0:
        raise StatsError("n_a/n_b 必须大于 0")
    p_a = successes_a / n_a
    p_b = successes_b / n_b
    low_a, high_a = _wilson_bounds(successes_a, n_a, confidence)
    low_b, high_b = _wilson_bounds(successes_b, n_b, confidence)
    diff = p_a - p_b
    low = diff - math.sqrt((p_a - low_a) ** 2 + (high_b - p_b) ** 2)
    high = diff + math.sqrt((high_a - p_a) ** 2 + (p_b - low_b) ** 2)
    return {
        "difference": diff,
        "low": max(-1.0, low),
        "high": min(1.0, high),
        "pA": p_a,
        "pB": p_b,
        "nA": n_a,
        "nB": n_b,
    }


def _gammainc_p_series(a: float, x: float) -> float:
    if x <= 0:
        return 0.0
    ap = a
    term = 1.0 / a
    total = term
    for _ in range(1000):
        ap += 1.0
        term *= x / ap
        total += term
        if abs(term) < abs(total) * 1e-15:
            break
    return total * math.exp(-x + a * math.log(x) - math.lgamma(a))


def _gammainc_q_cf(a: float, x: float) -> float:
    tiny = 1e-300
    b = x + 1.0 - a
    c = 1.0 / tiny
    d = 1.0 / b
    h = d
    for i in range(1, 1000):
        an = -i * (i - a)
        b += 2.0
        d = an * d + b
        if abs(d) < tiny:
            d = tiny
        c = b + an / c
        if abs(c) < tiny:
            c = tiny
        d = 1.0 / d
        delta = d * c
        h *= delta
        if abs(delta - 1.0) < 1e-15:
            break
    return math.exp(-x + a * math.log(x) - math.lgamma(a)) * h


def chi2_sf(x: float, df: int) -> float:
    """卡方分布上尾概率 P(chi2_df > x)。"""
    if df <= 0:
        raise StatsError("df 必须大于 0")
    if x <= 0:
        return 1.0
    a = df / 2.0
    y = x / 2.0
    if y < a + 1.0:
        p = 1.0 - _gammainc_p_series(a, y)
    else:
        p = _gammainc_q_cf(a, y)
    return min(1.0, max(0.0, p))


def noncentral_chi2_sf(x: float, df: int, noncentrality: float) -> float:
    """非中心卡方上尾概率（Poisson 混合），用于功效/样本量估算。"""
    if df <= 0:
        raise StatsError("df 必须大于 0")
    if noncentrality <= 0:
        return chi2_sf(x, df)
    lam = float(noncentrality)
    half = lam / 2.0
    log_half = math.log(half)
    total = 0.0
    for j in range(500):
        weight = math.exp(-half + j * log_half - math.lgamma(j + 1.0))
        total += weight * chi2_sf(x, df + 2 * j)
        if j > half and weight < 1e-15:
            break
    return min(1.0, max(0.0, total))


def _merge_pairs(pairs: Sequence[tuple[str, float, float]]) -> list[tuple[str, float, float]]:
    """合并相邻期望频数过小的类别（保留顺序）。"""
    cells = list(pairs)
    while len(cells) > 1 and any(exp < 5.0 for _, _, exp in cells):
        index = min(range(len(cells)), key=lambda i: cells[i][2])
        if index == 0:
            other = 1
        elif index == len(cells) - 1:
            other = index - 1
        else:
            other = index - 1 if cells[index - 1][2] <= cells[index + 1][2] else index + 1
        left, right = sorted((index, other))
        label = f"{cells[left][0]}+{cells[right][0]}" if cells[left][0] != cells[right][0] else cells[left][0]
        merged = (label, cells[left][1] + cells[right][1], cells[left][2] + cells[right][2])
        cells[left : right + 1] = [merged]
    return cells


def chi_square_goodness(
    observed: Sequence[float], expected: Sequence[float], labels: Sequence[str] | None = None
) -> dict[str, Any]:
    """单样本卡方拟合检验；自动合并期望 < 5 的相邻类别。

    返回 testable=False 表示合并后只剩 1 类（没有可检验的变异）。
    """
    if len(observed) != len(expected):
        raise StatsError("observed/expected 长度不一致")
    if not observed:
        raise StatsError("没有类别")
    total_obs = sum(observed)
    total_exp = sum(expected)
    if total_obs <= 0 or total_exp <= 0:
        raise StatsError("总频数必须大于 0")
    labels = list(labels) if labels is not None else [str(i) for i in range(len(observed))]
    if len(labels) != len(observed):
        raise StatsError("labels 长度不一致")
    cells = [(labels[i], float(observed[i]), float(expected[i])) for i in range(len(observed))]
    cells = _merge_pairs(cells)
    if len(cells) < 2:
        return {
            "testable": False,
            "chi2": None,
            "df": None,
            "pValue": None,
            "categories": [c[0] for c in cells],
            "observed": [c[1] for c in cells],
            "expected": [c[2] for c in cells],
            "minExpected": min(c[2] for c in cells),
            "reason": "合并后只有 1 个类别（该等级没有可检验的费用变异）",
        }
    chi2 = sum((obs - exp) ** 2 / exp for _, obs, exp in cells if exp > 0)
    df = len(cells) - 1
    return {
        "testable": True,
        "chi2": chi2,
        "df": df,
        "pValue": chi2_sf(chi2, df),
        "categories": [c[0] for c in cells],
        "observed": [c[1] for c in cells],
        "expected": [c[2] for c in cells],
        "minExpected": min(c[2] for c in cells),
    }


def chi_square_contingency(table: Sequence[Sequence[float]]) -> dict[str, Any]:
    """r×c 列联表独立性卡方检验（不合并稀疏格）。"""
    rows = [list(map(float, row)) for row in table if sum(row) > 0]
    if len(rows) < 2:
        raise StatsError("至少需要 2 行")
    cols = len(rows[0])
    if any(len(row) != cols for row in rows):
        raise StatsError("各行长度不一致")
    keep = [c for c in range(cols) if sum(row[c] for row in rows) > 0]
    if len(keep) < 2:
        raise StatsError("至少需要 2 个非零列")
    rows = [[row[c] for c in keep] for row in rows]
    cols = len(keep)
    row_totals = [sum(row) for row in rows]
    col_totals = [sum(row[c] for row in rows) for c in range(cols)]
    n = sum(row_totals)
    if n <= 0:
        raise StatsError("总频数必须大于 0")
    chi2 = 0.0
    min_expected = float("inf")
    for r, row in enumerate(rows):
        for c, value in enumerate(row):
            expected = row_totals[r] * col_totals[c] / n
            if expected <= 0:
                continue
            min_expected = min(min_expected, expected)
            chi2 += (value - expected) ** 2 / expected
    df = (len(rows) - 1) * (cols - 1)
    if df <= 0:
        raise StatsError("列联表没有自由度")
    return {
        "chi2": chi2,
        "df": df,
        "pValue": chi2_sf(chi2, df),
        "minExpected": min_expected,
        "validApproximation": min_expected >= 5.0,
        "n": n,
    }


def fisher_exact_2x2(table: Sequence[Sequence[int]], two_sided: bool = True) -> dict[str, Any]:
    """2×2 Fisher 精确检验（双侧 p 为概率不高于观测表的所有表之和）。"""
    if len(table) != 2 or any(len(row) != 2 for row in table):
        raise StatsError("必须是 2×2 表")
    a, b = int(table[0][0]), int(table[0][1])
    c, d = int(table[1][0]), int(table[1][1])
    if min(a, b, c, d) < 0:
        raise StatsError("频数不能为负")
    n = a + b + c + d
    if n == 0:
        raise StatsError("总频数必须大于 0")
    row1 = a + b
    row2 = c + d
    col1 = a + c
    denom = math.comb(n, col1)
    lo = max(0, col1 - row2)
    hi = min(row1, col1)

    def probability(x: int) -> float:
        return math.comb(row1, x) * math.comb(row2, col1 - x) / denom

    p_obs = probability(a)
    if two_sided:
        p_value = sum(probability(x) for x in range(lo, hi + 1) if probability(x) <= p_obs * (1.0 + 1e-12))
    else:
        if a >= (row1 * col1) / n:
            p_value = sum(probability(x) for x in range(a, hi + 1))
        else:
            p_value = sum(probability(x) for x in range(lo, a + 1))
    odds_ratio = None
    if b * c > 0:
        odds_ratio = (a * d) / (b * c)
    return {"pValue": min(1.0, max(0.0, p_value)), "oddsRatio": odds_ratio, "table": [[a, b], [c, d]]}


def holm_adjust(p_values: Sequence[float]) -> list[float]:
    """Holm–Bonferroni 校正（控制族内 FWER）；保持输入顺序。"""
    m = len(p_values)
    if m == 0:
        return []
    order = sorted(range(m), key=lambda i: p_values[i])
    adjusted = [0.0] * m
    running = 0.0
    for rank, index in enumerate(order):
        value = (m - rank) * min(1.0, max(0.0, p_values[index]))
        running = max(running, value)
        adjusted[index] = min(1.0, running)
    return adjusted


def runs_test(sequences: Sequence[Sequence[int]]) -> dict[str, Any]:
    """各会话二值序列的 Wald–Wolfowitz 游程检验（合并各会话的计数）。"""
    runs = 0
    n1 = 0
    n0 = 0
    expected = 0.0
    variance = 0.0
    used = 0
    for sequence in sequences:
        seq = [1 if x else 0 for x in sequence]
        if len(seq) < 2:
            continue
        ones = sum(seq)
        zeros = len(seq) - ones
        if ones == 0 or zeros == 0:
            continue
        used += 1
        n1 += ones
        n0 += zeros
        runs += 1 + sum(1 for i in range(1, len(seq)) if seq[i] != seq[i - 1])
        n = len(seq)
        expected += 1.0 + 2.0 * ones * zeros / n
        variance += 2.0 * ones * zeros * (2.0 * ones * zeros - n) / (n * n * (n - 1))
    if used == 0 or variance <= 0:
        return {"testable": False, "sessions": used, "runs": runs, "z": None, "pValue": None}
    z = (runs - expected) / math.sqrt(variance)
    return {
        "testable": True,
        "sessions": used,
        "runs": runs,
        "expectedRuns": expected,
        "variance": variance,
        "z": z,
        "pValue": 2.0 * normal_sf(abs(z)),
    }


def cochran_armitage_trend(groups: Sequence[tuple[float, int, int]]) -> dict[str, Any]:
    """Cochran–Armitage 趋势检验。

    groups: [(score, n, successes)]；备择为成功率随 score 单调变化（双侧）。
    """
    usable = [(float(score), int(n), int(k)) for score, n, k in groups if n > 0]
    total_n = sum(n for _, n, _ in usable)
    total_k = sum(k for _, _, k in usable)
    if len(usable) < 2 or total_n <= 1 or total_k in (0, total_n):
        return {"testable": False, "z": None, "pValue": None, "n": total_n, "successes": total_k}
    mean_w = sum(score * n for score, n, _ in usable) / total_n
    sum_dev2 = sum(n * (score - mean_w) ** 2 for score, n, _ in usable)
    t = sum(score * (k - n * total_k / total_n) for score, n, k in usable)
    # Var(T) = p(1-p) * N/(N-1) * sum(n_i (w_i - wbar)^2)
    variance = (
        total_k * (total_n - total_k) / (total_n * (total_n - 1.0)) * sum_dev2
    )
    if variance <= 0:
        return {"testable": False, "z": None, "pValue": None, "n": total_n, "successes": total_k}
    z = t / math.sqrt(variance)
    return {
        "testable": True,
        "z": z,
        "pValue": 2.0 * normal_sf(abs(z)),
        "n": total_n,
        "successes": total_k,
        "scores": [score for score, _, _ in usable],
    }


def required_slots_proportion_ci(p: float, half_width: float, confidence: float = 0.95) -> int:
    """Wald 近似：使比例的置信区间半宽不超过 half_width 所需的观测数。"""
    if not 0 < p < 1 or half_width <= 0:
        raise StatsError("p 需在 (0,1) 内且 half_width > 0")
    z = z_value(confidence)
    return math.ceil(z * z * p * (1.0 - p) / (half_width * half_width))


def required_per_group_two_proportions(
    p1: float, p2: float, alpha: float = 0.05, power: float = 0.8
) -> int:
    """两组比例差的双侧检验：每组所需样本量（正态近似）。"""
    if not (0 < p1 < 1 and 0 < p2 < 1) or p1 == p2:
        raise StatsError("p1/p2 需在 (0,1) 内且不相等")
    if not 0 < alpha < 1 or not 0 < power < 1:
        raise StatsError("alpha/power 需在 (0,1) 内")
    z_alpha = NormalDist().inv_cdf(1.0 - alpha / 2.0)
    z_beta = NormalDist().inv_cdf(power)
    p_bar = (p1 + p2) / 2.0
    numerator = (
        z_alpha * math.sqrt(2.0 * p_bar * (1.0 - p_bar))
        + z_beta * math.sqrt(p1 * (1.0 - p1) + p2 * (1.0 - p2))
    ) ** 2
    return math.ceil(numerator / (p1 - p2) ** 2)


def required_pairs_for_correlation(
    rho: float, alpha: float = 0.05, power: float = 0.8
) -> int:
    """Fisher z 近似：检出相关系数 rho 所需的有效配对数。"""
    if not 0 < abs(rho) < 1:
        raise StatsError("|rho| 需在 (0,1) 内")
    if not 0 < alpha < 1 or not 0 < power < 1:
        raise StatsError("alpha/power 需在 (0,1) 内")
    z_alpha = NormalDist().inv_cdf(1.0 - alpha / 2.0)
    z_beta = NormalDist().inv_cdf(power)
    return math.ceil(((z_alpha + z_beta) / math.atanh(abs(rho))) ** 2 + 3.0)


def chi_square_power(n: int, effect_size: float, df: int = 4, alpha: float = 0.05) -> float:
    """卡方拟合检验在备择效应 w 下的近似功效（非中心卡方）。"""
    if n <= 0 or effect_size <= 0 or df <= 0:
        raise StatsError("n/effect_size/df 必须大于 0")
    if not 0 < alpha < 1:
        raise StatsError("alpha 需在 (0,1) 内")
    critical = _chi2_ppf(1.0 - alpha, df)
    return noncentral_chi2_sf(critical, df, n * effect_size * effect_size)


def _chi2_ppf(probability: float, df: int) -> float:
    if not 0 < probability < 1:
        raise StatsError("probability 需在 (0,1) 内")
    lo = 0.0
    hi = max(10.0, df * 3.0)
    while chi2_sf(hi, df) > 1.0 - probability:
        hi *= 2.0
    for _ in range(100):
        mid = (lo + hi) / 2.0
        if chi2_sf(mid, df) > 1.0 - probability:
            lo = mid
        else:
            hi = mid
    return (lo + hi) / 2.0


def required_slots_chi_square(
    effect_size: float, df: int = 4, alpha: float = 0.05, power: float = 0.8
) -> int:
    """卡方拟合检验：达到目标功效所需的观测数（近似）。"""
    if effect_size <= 0 or df <= 0:
        raise StatsError("effect_size/df 必须大于 0")
    if not 0 < alpha < 1 or not 0 < power < 1:
        raise StatsError("alpha/power 需在 (0,1) 内")
    lo, hi = 1, 16
    while chi_square_power(hi, effect_size, df, alpha) < power:
        hi *= 2
        if hi > 10_000_000:
            raise StatsError("样本量超过搜索上限")
    while lo < hi:
        mid = (lo + hi) // 2
        if chi_square_power(mid, effect_size, df, alpha) >= power:
            hi = mid
        else:
            lo = mid + 1
    return lo


def pearson_correlation(pairs: Iterable[tuple[float, float]]) -> dict[str, Any]:
    """Pearson 相关系数与配对数；方差为 0 时返回不可计算。"""
    items = list(pairs)
    n = len(items)
    if n < 3:
        return {"testable": False, "r": None, "nPairs": n}
    xs = [float(a) for a, _ in items]
    ys = [float(b) for _, b in items]
    mean_x = sum(xs) / n
    mean_y = sum(ys) / n
    cov = sum((x - mean_x) * (y - mean_y) for x, y in zip(xs, ys))
    var_x = sum((x - mean_x) ** 2 for x in xs)
    var_y = sum((y - mean_y) ** 2 for y in ys)
    if var_x <= 0 or var_y <= 0:
        return {"testable": False, "r": None, "nPairs": n}
    return {"testable": True, "r": cov / math.sqrt(var_x * var_y), "nPairs": n}
