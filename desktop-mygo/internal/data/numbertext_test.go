package data

import (
	"encoding/json"
	"math"
	"testing"
)

func TestJSNumberString(t *testing.T) {
	oneTenth, twoTenths := 0.1, 0.2
	cases := []struct {
		value float64
		want  string
	}{
		{value: 0, want: "0"},
		{value: math.Copysign(0, -1), want: "0"},
		{value: 1, want: "1"},
		{value: -1, want: "-1"},
		{value: 7, want: "7"},
		{value: 12, want: "12"},
		{value: 12.5, want: "12.5"},
		{value: -0.25, want: "-0.25"},
		{value: 0.1, want: "0.1"},
		{value: 0.5, want: "0.5"},
		{value: 3.14, want: "3.14"},
		{value: 100, want: "100"},
		{value: 1000, want: "1000"},
		{value: 1234.5678, want: "1234.5678"},
		{value: 84670101, want: "84670101"},
		{value: 999999999, want: "999999999"},
		{value: 1000000000, want: "1000000000"},
		{value: 1e6, want: "1000000"},
		{value: 1e-4, want: "0.0001"},
		{value: 1e-5, want: "0.00001"},
		{value: 1e-6, want: "0.000001"},
		{value: 1e-7, want: "1e-7"},
		{value: 1e-21, want: "1e-21"},
		{value: 2.5e-10, want: "2.5e-10"},
		{value: 1e20, want: "100000000000000000000"},
		{value: 1e21, want: "1e+21"},
		{value: -1e21, want: "-1e+21"},
		{value: 123456789012345678901, want: "123456789012345680000"},
		{value: 9007199254740992, want: "9007199254740992"},
		{value: 9007199254740994, want: "9007199254740994"},
		{value: oneTenth + twoTenths, want: "0.30000000000000004"},
		{value: 1.0 / 3.0, want: "0.3333333333333333"},
		{value: 1.7976931348623157e308, want: "1.7976931348623157e+308"},
		{value: 5e-324, want: "5e-324"},
		{value: math.NaN(), want: "NaN"},
		{value: math.Inf(1), want: "Infinity"},
		{value: math.Inf(-1), want: "-Infinity"},
	}
	for _, item := range cases {
		if got := jsNumberString(item.value); got != item.want {
			t.Fatalf("jsNumberString(%v) = %q, want %q", item.value, got, item.want)
		}
	}
}

func TestNumberJSONMatchesJSNumberString(t *testing.T) {
	cases := []struct {
		payload string
		want    string
	}{
		{payload: `84670101`, want: `84670101`},
		{payload: `20629`, want: `20629`},
		{payload: `1`, want: `1`},
		{payload: `0`, want: `0`},
		{payload: `1.5`, want: `1.5`},
		{payload: `-3`, want: `-3`},
		{payload: `1e21`, want: `1e+21`},
		{payload: `null`, want: `null`},
		{payload: `"12"`, want: `null`},
	}
	for _, item := range cases {
		var value Number
		if err := json.Unmarshal([]byte(item.payload), &value); err != nil {
			t.Fatalf("解析 %s 失败：%v", item.payload, err)
		}
		out, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("序列化 %s 失败：%v", item.payload, err)
		}
		if string(out) != item.want {
			t.Fatalf("Number(%s) 序列化为 %s, want %s", item.payload, out, item.want)
		}
	}
}

func TestFlexIDNumberText(t *testing.T) {
	cases := []struct {
		payload string
		want    string
	}{
		{payload: `84670101`, want: `84670101`},
		{payload: `"84670101"`, want: `84670101`},
		{payload: `1234567890`, want: `1234567890`},
		{payload: `1e21`, want: `1e+21`},
		{payload: `1.5`, want: `1.5`},
		{payload: `null`, want: ``},
	}
	for _, item := range cases {
		var value FlexID
		if err := json.Unmarshal([]byte(item.payload), &value); err != nil {
			t.Fatalf("解析 %s 失败：%v", item.payload, err)
		}
		if string(value) != item.want {
			t.Fatalf("FlexID(%s) = %q, want %q", item.payload, value, item.want)
		}
	}
}

func TestRawValueKeepsSource(t *testing.T) {
	cases := []struct {
		payload string
		want    string
		out     string
		number  float64
	}{
		{payload: `"12"`, want: "12", out: `"12"`, number: 12},
		{payload: `12`, want: "12", out: `12`, number: 12},
		{payload: `"844"`, want: "844", out: `"844"`, number: 844},
		{payload: `0`, want: "0", out: `0`, number: 0},
		{payload: `null`, want: "", out: `null`, number: 0},
		{payload: `"赞"`, want: "赞", out: `"赞"`, number: 0},
	}
	for _, item := range cases {
		var value RawValue
		if err := json.Unmarshal([]byte(item.payload), &value); err != nil {
			t.Fatalf("解析 %s 失败：%v", item.payload, err)
		}
		if value.String() != item.want {
			t.Fatalf("RawValue(%s).String() = %q, want %q", item.payload, value.String(), item.want)
		}
		if value.Float() != item.number {
			t.Fatalf("RawValue(%s).Float() = %v, want %v", item.payload, value.Float(), item.number)
		}
		out, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("序列化 %s 失败：%v", item.payload, err)
		}
		if string(out) != item.out {
			t.Fatalf("RawValue(%s) 序列化为 %s, want %s", item.payload, out, item.out)
		}
	}
	var zero RawValue
	if zero.Valid || zero.String() != "" || zero.Float() != 0 {
		t.Fatalf("零值 RawValue 行为错误：%+v", zero)
	}
	out, err := json.Marshal(zero)
	if err != nil || string(out) != "null" {
		t.Fatalf("零值 RawValue 应序列化为 null：%s %v", out, err)
	}
}

func TestTraitMapKeyFromNumericID(t *testing.T) {
	rows := []map[string]any{
		{"id": float64(84670101), "name": "怒翼龙"},
		{"id": "20629", "name": "神谕者"},
	}
	entries := toEntryMap(rows)
	if _, ok := entries["84670101"]; !ok {
		t.Fatalf("数字 id 应转成纯数字键：%v", entries)
	}
	if got := entries["84670101"].Str("id"); got != "84670101" {
		t.Fatalf("entry.id 应为 84670101，实际 %q", got)
	}
	if _, ok := entries["20629"]; !ok {
		t.Fatalf("字符串 id 应原样成键：%v", entries)
	}
	season := &OfficialSeason{Traits: entries}
	if entry := SeasonEntry(season, SeasonKindTrait, "84670101"); entry == nil {
		t.Fatalf("SeasonEntry 用 84670101 查不到 Traits")
	}
	if entry := SeasonEntry(season, SeasonKindTrait, 84670101); entry == nil || entry.Name() != "怒翼龙" {
		t.Fatalf("SeasonEntry 用数字 84670101 查不到 Traits：%+v", entry)
	}
}
