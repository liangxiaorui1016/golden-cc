from jcc_cli.formatting import display_width, fnum, fpct, html_to_text, render_table, short_text


def test_display_width_cjk():
    assert display_width("abc") == 3
    assert display_width("中文") == 4
    assert display_width("a中") == 3


def test_render_table_contains_cells_and_sep():
    text = render_table(["名", "值"], [["甲", "1"], ["乙乙", "2"]])
    lines = text.splitlines()
    assert len(lines) == 4
    assert "甲" in lines[2] and "乙乙" in lines[3]
    assert set(lines[1].replace(" ", "")) == {"-"}


def test_fnum_fpct():
    assert fnum(4.567) == "4.57"
    assert fnum(None) == "-"
    assert fpct(52.73) == "52.7%"
    assert fpct(None) == "-"


def test_html_to_text_skips_script_and_nav():
    raw = "<html><head><script>var a=1</script></head><body><nav>导航</nav><p>正文 <b>加粗</b></p><div>第二行</div></body></html>"
    text = html_to_text(raw)
    assert "var a" not in text
    assert "导航" not in text
    assert "正文" in text and "加粗" in text and "第二行" in text


def test_short_text():
    assert short_text("一" * 10, 5) == "一一一一…"
    assert short_text("abc", 5) == "abc"
