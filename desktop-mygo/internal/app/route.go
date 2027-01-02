package app

type StatsKind string

const (
	StatsHero  StatsKind = "hero"
	StatsEquip StatsKind = "equip"
	StatsHex   StatsKind = "hex"
	StatsTrait StatsKind = "trait"
)

type RouteName string

const (
	NavHome           RouteName = "home"
	NavComps          RouteName = "comps"
	NavTrend          RouteName = "trend"
	NavComp           RouteName = "comp"
	NavExplorer       RouteName = "explorer"
	NavOfficial       RouteName = "official"
	NavOfficialDetail RouteName = "official-detail"
	NavHexDetail      RouteName = "hex-detail"
	NavNews           RouteName = "news"
	NavNewsDetail     RouteName = "news-detail"
	NavChanges        RouteName = "changes"
	NavFavorites      RouteName = "favorites"
	NavProfile        RouteName = "profile"
	NavStats          RouteName = "stats"
	NavAiSkills       RouteName = "ai-skills"
	NavAiSkill        RouteName = "ai-skill"
	NavAiMcp          RouteName = "ai-mcp"
	NavAbout          RouteName = "about"
	NavSettings       RouteName = "settings"
	NavEquipQuick     RouteName = "equip-quick"
	NavOverlay        RouteName = "overlay"
)

type Route struct {
	Name        RouteName
	CompID      string
	GameVersion string
	LineupID    string
	HexID       string
	DocID       string
	SkillID     string
	Kind        StatsKind
	Title       string
	Back        string
}

type NavEntry struct {
	ID    string
	Label string
	Icon  string
}

type NavGroup struct {
	Title   string
	Entries []NavEntry
}

var NavGroups = []NavGroup{
	{Title: "主页", Entries: []NavEntry{{ID: "home", Label: "总览", Icon: "layout-dashboard"}}},
	{Title: "阵容", Entries: []NavEntry{
		{ID: "comps", Label: "阵容排行", Icon: "file"},
		{ID: "trend", Label: "阵容趋势", Icon: "activity"},
		{ID: "explorer", Label: "数据检索", Icon: "search"},
		{ID: "official", Label: "推荐阵容", Icon: "archive"},
	}},
	{Title: "资料库", Entries: []NavEntry{
		{ID: "stats:hero", Label: "英雄", Icon: "user"},
		{ID: "stats:equip", Label: "装备", Icon: "tag"},
		{ID: "stats:hex", Label: "海克斯", Icon: "folder"},
		{ID: "stats:trait", Label: "羁绊", Icon: "layout-dashboard"},
	}},
	{Title: "工具", Entries: []NavEntry{
		{ID: "equip-quick", Label: "装备速查", Icon: "tag"},
		{ID: "overlay", Label: "悬浮窗", Icon: "eye"},
	}},
	{Title: "AI", Entries: []NavEntry{
		{ID: "ai-skills", Label: "Skills", Icon: "activity"},
		{ID: "ai-mcp", Label: "MCP", Icon: "settings"},
	}},
	{Title: "更多", Entries: []NavEntry{
		{ID: "changes", Label: "版本变动", Icon: "file"},
		{ID: "news", Label: "公告", Icon: "calendar"},
		{ID: "favorites", Label: "我的收藏", Icon: "check"},
		{ID: "settings", Label: "设置", Icon: "settings"},
		{ID: "about", Label: "关于", Icon: "info"},
	}},
}

var ProfileNav = NavEntry{ID: "profile", Label: "登录", Icon: "user"}

func NavEntries() []NavEntry {
	all := []NavEntry{ProfileNav}
	for _, g := range NavGroups {
		all = append(all, g.Entries...)
	}
	return all
}

func NavLabel(key string) string {
	for _, entry := range NavEntries() {
		if entry.ID == key {
			return entry.Label
		}
	}
	return "阵容排行"
}

func NavKey(r Route) string {
	switch r.Name {
	case NavComps, NavComp:
		return "comps"
	case NavOfficial, NavOfficialDetail:
		return "official"
	case NavHexDetail:
		return "stats:hex"
	case NavNews, NavNewsDetail:
		return "news"
	case NavStats:
		return "stats:" + string(r.Kind)
	case NavAiSkill:
		return "ai-skills"
	}
	return string(r.Name)
}

func RouteForNav(key string) Route {
	switch key {
	case "home":
		return Route{Name: NavHome}
	case "comps":
		return Route{Name: NavComps}
	case "trend":
		return Route{Name: NavTrend}
	case "explorer":
		return Route{Name: NavExplorer}
	case "official":
		return Route{Name: NavOfficial}
	case "stats:hero":
		return Route{Name: NavStats, Kind: StatsHero}
	case "stats:equip":
		return Route{Name: NavStats, Kind: StatsEquip}
	case "stats:hex":
		return Route{Name: NavStats, Kind: StatsHex}
	case "stats:trait":
		return Route{Name: NavStats, Kind: StatsTrait}
	case "equip-quick":
		return Route{Name: NavEquipQuick}
	case "overlay":
		return Route{Name: NavOverlay}
	case "ai-skills":
		return Route{Name: NavAiSkills}
	case "ai-mcp":
		return Route{Name: NavAiMcp}
	case "changes":
		return Route{Name: NavChanges}
	case "news":
		return Route{Name: NavNews}
	case "favorites":
		return Route{Name: NavFavorites}
	case "settings":
		return Route{Name: NavSettings}
	case "about":
		return Route{Name: NavAbout}
	case "profile":
		return Route{Name: NavProfile}
	}
	return Route{Name: NavComps}
}
