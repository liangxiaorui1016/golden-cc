import json
import random
from pathlib import Path

import pytest
from click.testing import CliRunner

from jcc_cli import drawlog
from jcc_cli.cli import cli
from jcc_cli.drawlog import DrawLogError, add_record, analyze_records, load_records


def _shop(session, seq, costs, level=7, source="synthetic"):
    return {
        "session": session,
        "seq": seq,
        "level": level,
        "source": source,
        "slots": [{"slot": i + 1, "name": "", "cost": cost} for i, cost in enumerate(costs)],
    }


def _synthetic(sessions, shops_per_session, *, bias=False, seed=1):
    rng = random.Random(seed)
    fair = [19, 30, 35, 15, 1]
    boosted = [15, 10, 30, 40, 5]
    records = []
    for s in range(sessions):
        gap = 99
        for seq in range(1, shops_per_session + 1):
            probs = boosted if bias and gap >= 2 else fair
            costs = []
            for _ in range(5):
                roll = rng.random() * 100.0
                cumulative = 0.0
                chosen = 1
                for index, probability in enumerate(probs):
                    cumulative += probability
                    if roll < cumulative:
                        chosen = index + 1
                        break
                costs.append(chosen)
            hit = any(cost >= 4 for cost in costs)
            gap = 0 if hit else gap + 1
            records.append(_shop(f"s{s}", seq, costs))
    return records


def test_parse_slots_and_events():
    slots = drawlog.parse_slots_text("娑娜:5|盖伦:1|2|4|3")
    assert [item["cost"] for item in slots] == [5, 1, 2, 4, 3]
    assert slots[0]["name"] == "娑娜"
    with pytest.raises(DrawLogError):
        drawlog.parse_slots_text("1|2|3")
    with pytest.raises(DrawLogError):
        drawlog.parse_slots_text("1|2|3|4|9")
    assert drawlog.parse_event("cost>=4")["kind"] == "costGte"
    assert drawlog.parse_event("cost:4")["value"] == 4
    assert drawlog.parse_event("name:娑娜")["kind"] == "name"
    with pytest.raises(DrawLogError):
        drawlog.parse_event("level>=7")


def test_add_record_sequence_and_duplicate(tmp_path):
    store = tmp_path / "draw.jsonl"
    first = add_record(store, session="s1", level=7, slots="A:4|B:1|C:2|D:3|E:2")
    second = add_record(store, session="s1", level=7, slots="A:1|B:1|C:2|D:3|E:2")
    assert first["seq"] == 1 and second["seq"] == 2
    assert second["source"] == "manual"
    assert second["recordedAt"]
    records = load_records(store)
    assert len(records) == 2
    assert records[0]["slots"][0]["name"] == "A"
    with pytest.raises(DrawLogError):
        add_record(store, session="s1", level=7, slots="A:1|B:1|C:2|D:3|E:2", seq=1)
    with pytest.raises(DrawLogError):
        add_record(store, session="s2", level=11, slots="1|1|1|1|1")


def test_csv_import_roundtrip_and_conflict(tmp_path):
    store = tmp_path / "draw.jsonl"
    csv_file = tmp_path / "sample.csv"
    csv_file.write_text(
        "session,seq,level,slots,source,recorded_at,notes\n"
        's1,1,7,"A:4|B:1|C:2|D:3|E:2",manual,2026-01-01T00:00:00+08:00,first\n'
        's1,2,7,"A:1|B:1|C:2|D:3|E:2",manual,2026-01-01T00:01:00+08:00,second\n',
        encoding="utf-8",
    )
    result = drawlog.import_csv(csv_file, store)
    assert result["imported"] == 2
    records = load_records(store)
    assert records[0]["importedFrom"] == str(csv_file)
    assert records[0]["source"] == "manual"
    assert records[0]["importedAt"]
    with pytest.raises(DrawLogError):
        drawlog.import_csv(csv_file, store)
    assert len(load_records(store)) == 2
    # CSV 缺 seq 时按会话从 1 递增
    csv2 = tmp_path / "sample2.csv"
    csv2.write_text(
        "session,level,slots\ns2,7,1|1|1|1|1\ns2,7,4|1|1|1|1\n", encoding="utf-8"
    )
    incoming = drawlog.read_csv_records(csv2)
    assert [item["seq"] for item in incoming] == [1, 2]
    assert incoming[0]["source"] == "csv"
    with pytest.raises(DrawLogError):
        drawlog.read_csv_records(tmp_path / "missing.csv")


def test_analyze_empty_and_observed_status():
    empty = analyze_records([])
    assert empty["evidence"]["status"] == "no-data"
    assert empty["conclusion"]["status"] == "insufficient-evidence"

    manual = [_shop("m1", 1, [4, 1, 2, 3, 2], source="manual"), _shop("m1", 2, [1, 1, 2, 3, 2], source="manual")]
    data = analyze_records(manual, permutations=30)
    assert data["evidence"]["status"] == "observed-unverified"
    assert data["evidence"]["synthetic"] is False
    assert data["conclusion"]["status"] == "inconclusive-underpowered"

    mixed = manual + [_shop("s1", 1, [4, 1, 2, 3, 2], source="synthetic")]
    data = analyze_records(mixed, permutations=30)
    assert data["evidence"]["status"] == "mixed"
    assert data["conclusion"]["status"] == "invalid-mixed-provenance"


def test_analyze_synthetic_fair_and_planted_bias():
    fair = _synthetic(30, 20, bias=False, seed=1)
    data = analyze_records(fair, permutations=100, seed=7)
    assert data["evidence"]["status"] == "synthetic-only"
    assert data["conclusion"]["status"] == "synthetic-pipeline-no-detection"
    assert data["conclusion"]["deviationDetected"] is False

    biased = _synthetic(30, 20, bias=True, seed=1)
    data = analyze_records(biased, permutations=100, seed=7)
    assert data["conclusion"]["status"] == "synthetic-pipeline-detected"
    assert data["conclusion"]["deviationDetected"] is True
    assert data["evidence"]["synthetic"] is True


def test_analysis_is_read_only(tmp_path):
    store = tmp_path / "draw.jsonl"
    records = _synthetic(4, 10, seed=3)
    drawlog.append_records(store, records)
    before = store.read_bytes()
    loaded = load_records(store)
    analyze_records(loaded, permutations=30)
    assert store.read_bytes() == before
    with pytest.raises(DrawLogError):
        analyze_records(loaded + [loaded[0]], permutations=30)


def test_cli_add_import_analyze(tmp_path):
    store = tmp_path / "draw.jsonl"
    runner = CliRunner()
    add = runner.invoke(
        cli,
        [
            "draw-log",
            "add",
            "--file",
            str(store),
            "--session",
            "s1",
            "--level",
            "7",
            "--slots",
            "A:4|B:1|C:2|D:3|E:2",
        ],
    )
    assert add.exit_code == 0, add.output
    assert "已记录 s1 #1" in add.output

    csv_file = tmp_path / "more.csv"
    csv_file.write_text(
        'session,seq,level,slots\ns1,2,7,"A:4|B:1|C:2|D:3|E:2"\ns1,3,7,"A:1|B:1|C:2|D:3|E:2"\n',
        encoding="utf-8",
    )
    imported = runner.invoke(cli, ["draw-log", "import", str(csv_file), "--file", str(store)])
    assert imported.exit_code == 0, imported.output
    assert "已导入 2 条" in imported.output

    result = runner.invoke(
        cli, ["--json", "draw-log", "analyze", "--file", str(store), "--permutations", "30"]
    )
    assert result.exit_code == 0, result.output
    data = json.loads(result.output)
    assert data["ok"] is True
    assert data["readOnly"] is True
    assert data["sample"]["shops"] == 3
    assert "不预测下一刷" in data["disclaimer"]
    assert data["evidence"]["status"] == "observed-unverified"

    text = runner.invoke(cli, ["draw-log", "analyze", "--file", str(store), "--permutations", "30"])
    assert text.exit_code == 0, text.output
    assert "证据状态" in text.output
    assert "结论[" in text.output
    assert "只做统计检验" in text.output
    # analyze 不移动/改写数据文件
    assert len(load_records(store)) == 3


def test_cli_analyze_missing_file_errors(tmp_path):
    result = CliRunner().invoke(
        cli, ["--json", "draw-log", "analyze", "--file", str(tmp_path / "nope.jsonl")]
    )
    assert result.exit_code == 1
    data = json.loads(result.output)
    assert data["ok"] is False
    assert "数据文件不存在" in data["error"]
