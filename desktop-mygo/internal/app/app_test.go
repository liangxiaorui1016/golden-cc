package app

import (
	"testing"

	"github.com/egoist/mygo"
)

var routeNames = []RouteName{
	NavHome, NavComps, NavComp, NavExplorer, NavOfficial, NavOfficialDetail, NavHexDetail,
	NavNews, NavNewsDetail, NavChanges, NavFavorites, NavProfile, NavStats,
	NavAiSkills, NavAiMcp, NavAbout, NavSettings, NavEquipQuick, NavOverlay,
}

func TestRouteNames(t *testing.T) {
	if len(routeNames) != 19 {
		t.Fatalf("routes = %d, want 19", len(routeNames))
	}
	seen := map[RouteName]bool{}
	for _, n := range routeNames {
		if n == "" || seen[n] {
			t.Fatalf("route name %q empty or repeated", n)
		}
		seen[n] = true
	}
}

func TestNavGroupsRoundTrip(t *testing.T) {
	for _, g := range NavGroups {
		if g.Title == "" || len(g.Entries) == 0 {
			t.Fatalf("group %q empty", g.Title)
		}
	}
	if len(NavGroups) != 6 {
		t.Errorf("nav groups = %d, want 6", len(NavGroups))
	}
	seen := map[string]bool{}
	entries := NavEntries()
	for _, e := range entries {
		if e.Label == "" || e.Icon == "" {
			t.Fatalf("entry %q needs label and icon", e.ID)
		}
		if seen[e.ID] {
			t.Fatalf("nav key %q twice", e.ID)
		}
		seen[e.ID] = true
		r := RouteForNav(e.ID)
		if got := NavKey(r); got != e.ID {
			t.Errorf("nav %q -> route %v -> key %q", e.ID, r.Name, got)
		}
	}
	if len(entries) != 18 {
		t.Errorf("nav entries = %d, want 18", len(entries))
	}
}

func TestGoSetsRoute(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	a := New()
	if a.Current().Name != NavComps || a.ActiveNav() != "comps" {
		t.Fatalf("start route = %v, nav = %q", a.Current().Name, a.ActiveNav())
	}
	cases := []struct {
		go_   func()
		name  RouteName
		nav   string
		title string
	}{
		{func() { a.Home() }, NavHome, "home", ""},
		{func() { a.Stats(StatsHex) }, NavStats, "stats:hex", ""},
		{func() { a.OpenComp("c1", "19.2d", "天选骑士") }, NavComp, "comps", "天选骑士"},
		{func() { a.OpenOfficial("l1", "官方阵容") }, NavOfficialDetail, "official", "官方阵容"},
		{func() { a.OpenNews("d1", "版本公告") }, NavNewsDetail, "news", "版本公告"},
		{func() { a.OpenHexDetail("h1", "珠光莲花") }, NavHexDetail, "stats:hex", "珠光莲花"},
		{func() { a.Explorer() }, NavExplorer, "explorer", ""},
		{func() { a.Official() }, NavOfficial, "official", ""},
		{func() { a.Changes() }, NavChanges, "changes", ""},
		{func() { a.Favorites() }, NavFavorites, "favorites", ""},
		{func() { a.Profile() }, NavProfile, "profile", ""},
		{func() { a.EquipQuick() }, NavEquipQuick, "equip-quick", ""},
		{func() { a.Overlay() }, NavOverlay, "overlay", ""},
		{func() { a.AiSkills() }, NavAiSkills, "ai-skills", ""},
		{func() { a.AiMcp() }, NavAiMcp, "ai-mcp", ""},
		{func() { a.Settings() }, NavSettings, "settings", ""},
		{func() { a.About() }, NavAbout, "about", ""},
		{func() { a.Comps() }, NavComps, "comps", ""},
	}
	for _, c := range cases {
		c.go_()
		if got := a.Current().Name; got != c.name {
			t.Errorf("route = %v, want %v", got, c.name)
		}
		if got := a.ActiveNav(); got != c.nav {
			t.Errorf("route %v: nav = %q, want %q", c.name, got, c.nav)
		}
		if c.title != "" && a.Current().Title != c.title {
			t.Errorf("route %v: title = %q, want %q", c.name, a.Current().Title, c.title)
		}
	}
	for _, k := range []string{"stats:hero", "stats:equip", "stats:hex", "stats:trait", "about", "login-unknown"} {
		a.GoNav(k)
		if want := RouteForNav(k); a.Current() != want {
			t.Errorf("GoNav %q = %v, want %v", k, a.Current(), want)
		}
	}
}
