package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func usePlatform(t *testing.T, platform data.Platform) {
	t.Helper()
	data.SetPlatformSource(func() data.Platform { return platform })
	t.Cleanup(func() { data.SetPlatformSource(nil) })
}

func TestFormatPlayRatePlatforms(t *testing.T) {
	usePlatform(t, data.PlatformJcc)
	if got := FormatPlayRate(fp(1.36)); got != "1.36/8" {
		t.Errorf("jcc pick rate = %q", got)
	}
	if got := FormatPlayRate(fp(0.26)); got != "0.26/8" {
		t.Errorf("jcc pick rate small = %q", got)
	}
	if got := FormatPlayRate(nil); got != "—" {
		t.Errorf("jcc nil pick rate = %q", got)
	}

	usePlatform(t, data.PlatformTft)
	if got := FormatPlayRate(fp(31.04)); got != "31.0%" {
		t.Errorf("tft pick rate = %q", got)
	}
	if got := FormatPlayRate(fp(12.34)); got != "12.3%" {
		t.Errorf("tft pick rate small = %q", got)
	}
	if got := FormatPlayRate(fp(100)); got != "100.0%" {
		t.Errorf("tft pick rate full = %q", got)
	}
	if got := FormatPlayRate(nil); got != "—" {
		t.Errorf("tft nil pick rate = %q", got)
	}
}

func TestPickRateMeterPlatforms(t *testing.T) {
	usePlatform(t, data.PlatformJcc)
	if got := pickRateMeter(fp(4)); got == nil || *got != 50 {
		t.Errorf("jcc pick meter = %v", got)
	}
	if got := pickRateMeter(fp(8)); got == nil || *got != 100 {
		t.Errorf("jcc pick meter max = %v", got)
	}

	usePlatform(t, data.PlatformTft)
	if got := pickRateMeter(fp(31.04)); got == nil || *got != 31.04 {
		t.Errorf("tft pick meter = %v", got)
	}
	if got := pickRateMeter(fp(180)); got == nil || *got != 100 {
		t.Errorf("tft pick meter clamp = %v", got)
	}
	if got := pickRateMeter(nil); got != nil {
		t.Errorf("tft nil pick meter = %v", got)
	}
}
