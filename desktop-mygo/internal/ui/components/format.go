package components

import (
	"math"
	"strconv"
	"strings"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func digitsOr(digits []int, def int) int {
	if len(digits) > 0 && digits[0] >= 0 {
		return digits[0]
	}
	return def
}

func round(v float32) float32 {
	return float32(math.Round(float64(v)))
}

func pin(v float32, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

func FormatPercent(value *float64, digits ...int) string {
	if value == nil || math.IsNaN(*value) {
		return "—"
	}
	return strconv.FormatFloat(*value, 'f', digitsOr(digits, 1), 64) + "%"
}

func FormatPickRate(value *float64) string {
	if value == nil || math.IsNaN(*value) {
		return "—"
	}
	return strconv.FormatFloat(*value, 'f', 2, 64) + "/8"
}

func FormatPlayRate(value *float64) string {
	if data.CurrentPlatform() == data.PlatformTft {
		return FormatPercent(value)
	}
	return FormatPickRate(value)
}

func FormatNumber(value *float64, digits ...int) string {
	if value == nil || math.IsNaN(*value) {
		return "—"
	}
	return strconv.FormatFloat(*value, 'f', digitsOr(digits, 2), 64)
}

func FormatInt(value *float64) string {
	if value == nil || math.IsNaN(*value) {
		return "—"
	}
	return groupInt(strconv.FormatInt(int64(math.Round(*value)), 10))
}

func FormatCompact(value *float64) string {
	if value == nil || math.IsNaN(*value) {
		return "—"
	}
	v := *value
	if math.Abs(v) >= 10000 {
		return strconv.FormatFloat(v/10000, 'f', 1, 64) + "万"
	}
	if v == math.Trunc(v) {
		return groupInt(strconv.FormatFloat(v, 'f', 0, 64))
	}
	text := strconv.FormatFloat(v, 'f', 3, 64)
	text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	head, tail, found := strings.Cut(text, ".")
	head = groupInt(head)
	if !found {
		return head
	}
	return head + "." + tail
}

func FormatDelta(value *float64, digits ...int) string {
	if value == nil || math.IsNaN(*value) {
		return "—"
	}
	sign := ""
	if *value > 0 {
		sign = "+"
	}
	return sign + strconv.FormatFloat(*value, 'f', digitsOr(digits, 2), 64)
}

func groupInt(text string) string {
	negative := strings.HasPrefix(text, "-")
	if negative {
		text = text[1:]
	}
	if len(text) <= 3 {
		if negative {
			return "-" + text
		}
		return text
	}
	var out strings.Builder
	if negative {
		out.WriteString("-")
	}
	head := len(text) % 3
	if head == 0 {
		head = 3
	}
	out.WriteString(text[:head])
	for i := head; i < len(text); i += 3 {
		out.WriteString(",")
		out.WriteString(text[i : i+3])
	}
	return out.String()
}

func DateShort(value string) string {
	if value == "" {
		return "—"
	}
	if len(value) >= 10 {
		return value[:10]
	}
	return value
}

func TimeShort(value string) string {
	if value == "" {
		return "—"
	}
	if len(value) >= 16 {
		return value[:16]
	}
	return value
}

func FirstChar(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		return "?"
	}
	return string(runes[0])
}
