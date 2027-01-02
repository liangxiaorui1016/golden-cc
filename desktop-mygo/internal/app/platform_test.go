package app

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/preferences"
)

func platformTestApp(t *testing.T) *App {
	t.Helper()
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { _ = preferences.Delete(platformKey) })
	return New()
}

func TestPlatformDefaultsToJcc(t *testing.T) {
	a := platformTestApp(t)
	if got := a.Platform().Peek(); got != PlatformJcc {
		t.Fatalf("platform = %q, want %q", got, PlatformJcc)
	}
	if SavedPlatform() != PlatformJcc {
		t.Fatalf("saved platform = %q, want %q", SavedPlatform(), PlatformJcc)
	}
}

func TestPlatformSwitchPersistsAndRestores(t *testing.T) {
	a := platformTestApp(t)
	a.SetPlatform(PlatformTft)
	if got := a.Platform().Peek(); got != PlatformTft {
		t.Fatalf("platform = %q, want %q", got, PlatformTft)
	}
	var saved string
	if !preferences.Get(platformKey, &saved) || saved != string(PlatformTft) {
		t.Fatalf("preference %q = %q, want %q", platformKey, saved, PlatformTft)
	}
	if b := New(); b.Platform().Peek() != PlatformTft {
		t.Fatalf("new app platform = %q, want %q", b.Platform().Peek(), PlatformTft)
	}
	a.SetPlatform(PlatformJcc)
	if got := a.Platform().Peek(); got != PlatformJcc {
		t.Fatalf("platform = %q, want %q", got, PlatformJcc)
	}
	if !preferences.Get(platformKey, &saved) || saved != string(PlatformJcc) {
		t.Fatalf("preference %q = %q, want %q", platformKey, saved, PlatformJcc)
	}
}

func TestPlatformLabelsRoundTrip(t *testing.T) {
	cases := map[Platform]string{PlatformJcc: PlatformLabelJcc, PlatformTft: PlatformLabelTft}
	for p, label := range cases {
		if got := PlatformLabel(p); got != label {
			t.Errorf("label %q = %q, want %q", p, got, label)
		}
		back, ok := PlatformFromLabel(label)
		if !ok || back != p {
			t.Errorf("from label %q = %q %v, want %q", label, back, ok, p)
		}
	}
	if _, ok := PlatformFromLabel("不认识"); ok {
		t.Error("unknown label accepted")
	}
	if ParsePlatform("weird") != PlatformJcc {
		t.Error("unknown preference did not fall back to jcc")
	}
}

func TestPlatformFeatureMatrix(t *testing.T) {
	all := []PlatformFeature{
		FeatureOverview, FeatureComps, FeatureCompDetail, FeatureStatsHero, FeatureStatsEquip,
		FeatureStatsTrait, FeatureStatsHex, FeatureExplorer, FeatureOfficialLineups, FeatureChanges,
		FeatureNews, FeatureEquipQuick, FeatureFavorites, FeatureProfile, FeatureAiSkills,
		FeatureOverlay, FeatureVideos,
	}
	for _, f := range all {
		if !PlatformSupports(PlatformJcc, f) {
			t.Errorf("jcc feature %q off, want on", f)
		}
	}
	off := map[PlatformFeature]bool{FeatureChanges: true, FeatureProfile: true, FeatureVideos: true}
	for _, f := range all {
		if got := PlatformSupports(PlatformTft, f); got == off[f] {
			t.Errorf("tft feature %q = %v, want %v", f, got, !off[f])
		}
	}
	if len(PlatformFeatures(PlatformTft)) != len(all) {
		t.Errorf("tft matrix size = %d, want %d", len(PlatformFeatures(PlatformTft)), len(all))
	}
}

func TestPlatformNavGating(t *testing.T) {
	hiddenOnTft := map[string]bool{}
	for _, g := range NavGroups {
		if !NavGroupVisible(g, PlatformTft) {
			t.Errorf("group %q hides on tft", g.Title)
		}
		for _, e := range g.Entries {
			if !NavEntryVisible(e, PlatformJcc) {
				t.Errorf("entry %q hides on jcc", e.ID)
			}
			if !NavEntryVisible(e, PlatformTft) {
				hiddenOnTft[e.ID] = true
			}
		}
	}
	if len(hiddenOnTft) != 1 || !hiddenOnTft["changes"] {
		t.Errorf("hidden on tft = %v, want only changes", hiddenOnTft)
	}
	if NavEntryVisible(ProfileNav, PlatformTft) {
		t.Error("profile footer still shows on tft")
	}
	if !NavEntryVisible(ProfileNav, PlatformJcc) {
		t.Error("profile footer hidden on jcc")
	}
}

func TestSetPlatformLeavesUnsupportedPage(t *testing.T) {
	a := platformTestApp(t)
	a.Changes()
	a.SetPlatform(PlatformTft)
	if got := a.Current().Name; got != NavComps {
		t.Fatalf("route = %v, want %v", got, NavComps)
	}
	a.Profile()
	a.SetPlatform(PlatformJcc)
	a.SetPlatform(PlatformTft)
	if got := a.Current().Name; got != NavComps {
		t.Fatalf("route = %v, want %v", got, NavComps)
	}
	a.News()
	a.SetPlatform(PlatformJcc)
	a.SetPlatform(PlatformTft)
	if got := a.Current().Name; got != NavNews {
		t.Fatalf("route = %v, want %v", got, NavNews)
	}
}
