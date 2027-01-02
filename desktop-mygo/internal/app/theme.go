package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SidebarTokens struct {
	Background        s.Color
	Foreground        s.Color
	Primary           s.Color
	PrimaryForeground s.Color
	Accent            s.Color
	AccentForeground  s.Color
	Border            s.Color
	Ring              s.Color
}

type TierTokens struct {
	Text           [5]s.Color
	Soft           [5]s.Color
	Border         [5]s.Color
	GoldFrom       s.Color
	GoldTo         s.Color
	GoldForeground s.Color
	GoldHighlight  s.Color
}

type BoardTokens struct {
	Light s.Color
	Dark  s.Color
	Edge  s.Color
}

type HeroTokens struct {
	From       s.Color
	To         s.Color
	Foreground s.Color
	Muted      s.Color
	Accent     s.Color
	Border     s.Color
}

type TierBadgeTokens struct {
	Ring  [5]s.Color
	Plate [5]s.Color
	Ink   [5]s.Color
}

type ExtTokens struct {
	Chart               [5]s.Color
	Cost                [5]s.Color
	Rank                [8]s.Color
	Sidebar             SidebarTokens
	Tier                TierTokens
	TierBadge           TierBadgeTokens
	Board               BoardTokens
	Hero                HeroTokens
	TraitTile           s.Color
	TraitTileForeground s.Color
	Gold                s.Color
	Silver              s.Color
	Bronze              s.Color
	Prismatic           s.Color
	Up                  s.Color
	Down                s.Color
	ButtonOutlineBorder s.Color
	ButtonOutline       s.Color
	TabsTriggerSelected s.Color
	Thumb               s.Color
	Kbd                 s.Color
	InputBackground     s.Color
	TabsList            s.Color
	TogglePressed       s.Color
	SliderTrack         s.Color
	Shadow              s.Color
}

func pair(light, dark string) s.Color {
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

func pairAlpha(light, dark string, lightAlpha, darkAlpha float32, white bool) s.Color {
	l, d := light, dark
	if white {
		l, d = "#ffffff", "#ffffff"
	}
	return s.LightDark(s.Hex(l).Alpha(lightAlpha), s.Hex(d).Alpha(darkAlpha))
}

var Tokens = ExtTokens{
	Chart: [5]s.Color{
		pair("#0f766e", "#2dd4bf"),
		pair("#2b5d8a", "#58a6e8"),
		pair("#6d28d9", "#a78bfa"),
		pair("#b45309", "#e7b45a"),
		pair("#be185d", "#f472b6"),
	},
	Cost: [5]s.Color{
		pair("#7c8794", "#94a3b8"),
		pair("#2f9e5b", "#4ade80"),
		pair("#2f6fed", "#60a5fa"),
		pair("#8b5cf6", "#c084fc"),
		pair("#d99a1e", "#f5c14f"),
	},
	Rank: [8]s.Color{
		pair("#18794e", "#4ade80"),
		pair("#2f9e5b", "#65d17a"),
		pair("#5a9e4a", "#8bd15f"),
		pair("#7f9038", "#b5c24d"),
		pair("#a07a2c", "#d4ad4a"),
		pair("#b45a2a", "#e08a4b"),
		pair("#b33a2e", "#f07167"),
		pair("#9f1239", "#fb7185"),
	},
	Sidebar: SidebarTokens{
		Background:        pair("#faf7f0", "#0b0e14"),
		Foreground:        pair("#1b1f27", "#edf0f6"),
		Primary:           pair("#1f3a5c", "#d8b16a"),
		PrimaryForeground: pair("#ffffff", "#1b1407"),
		Accent:            pair("#f1e6c8", "#2a2418"),
		AccentForeground:  pair("#3f2f0e", "#f0d9a8"),
		Border:            pair("#e7e0d1", "#1e2533"),
		Ring:              pair("#1f3a5c", "#e0ba74"),
	},
	Tier: TierTokens{
		Text: [5]s.Color{
			pair("#8a5a00", "#f0c674"),
			pair("#6d3fe0", "#c4a1ff"),
			pair("#1d4ed8", "#79b8ff"),
			pair("#18794e", "#4ade80"),
			pair("#65707a", "#a8b0b8"),
		},
		Soft: [5]s.Color{
			pairAlpha("#8a5a00", "#f0c674", 0.12, 0.16, false),
			pairAlpha("#6d3fe0", "#c4a1ff", 0.13, 0.16, false),
			pairAlpha("#1d4ed8", "#79b8ff", 0.13, 0.16, false),
			pairAlpha("#18794e", "#4ade80", 0.13, 0.16, false),
			pairAlpha("#65707a", "#a8b0b8", 0.13, 0.16, false),
		},
		Border: [5]s.Color{
			pairAlpha("#8a5a00", "#f0c674", 0.40, 0.45, false),
			pairAlpha("#6d3fe0", "#c4a1ff", 0.38, 0.45, false),
			pairAlpha("#1d4ed8", "#79b8ff", 0.38, 0.45, false),
			pairAlpha("#18794e", "#4ade80", 0.38, 0.45, false),
			pairAlpha("#65707a", "#a8b0b8", 0.38, 0.45, false),
		},
		GoldFrom:       pair("#f9e2a6", "#ffe4a8"),
		GoldTo:         pair("#d69a2e", "#d69a2e"),
		GoldForeground: pair("#3b2500", "#3b2500"),
		GoldHighlight:  pairAlpha("#ffffff", "#ffffff", 0.60, 0.55, true),
	},
	TierBadge: TierBadgeTokens{
		Ring: [5]s.Color{
			s.Hex("#a8761f"),
			s.Hex("#6128a3"),
			s.Hex("#174d8c"),
			s.Hex("#175c3c"),
			s.Hex("#4b5463"),
		},
		Plate: [5]s.Color{
			s.Hex("#e4b246"),
			s.Hex("#8e45dd"),
			s.Hex("#2b73c4"),
			s.Hex("#228251"),
			s.Hex("#6a7688"),
		},
		Ink: [5]s.Color{
			s.Hex("#241503"),
			s.Hex("#ffffff"),
			s.Hex("#ffffff"),
			s.Hex("#ffffff"),
			s.Hex("#ffffff"),
		},
	},
	Board: BoardTokens{
		Light: pair("#edf0f4", "#101623"),
		Dark:  pair("#dde3ec", "#182131"),
		Edge:  pair("#b6c2d2", "#2c3a52"),
	},
	Hero: HeroTokens{
		From:       pair("#0b1728", "#0e1726"),
		To:         pair("#1e3650", "#1d3249"),
		Foreground: pair("#fbf7ee", "#f6f2e7"),
		Muted:      pair("#c3ccdb", "#b9c4d6"),
		Accent:     pair("#eac57a", "#eac57a"),
		Border:     pair("#2a4260", "#2c425c"),
	},
	TraitTile:           pair("#26314a", "#263048"),
	TraitTileForeground: pair("#f4f1e8", "#f0efe8"),
	Gold:                pair("#8a6212", "#e8c070"),
	Silver:              pair("#5f6b75", "#c3ccd8"),
	Bronze:              pair("#985a2c", "#d19a66"),
	Prismatic:           pair("#0f766e", "#60dace"),
	Up:                  pair("#18794e", "#4ade80"),
	Down:                pair("#b42318", "#f87171"),
	ButtonOutlineBorder: s.LightDark(s.RGBA(31, 58, 92, 0.22), s.RGBA(224, 186, 116, 0.22)),
	ButtonOutline:       pair("#fffdf8", "#151b28"),
	TabsTriggerSelected: pair("#fffdf8", "#2a3347"),
	Thumb:               pair("#ffffff", "#ffffff"),
	Kbd:                 pairAlpha("#ebe4d5", "#edf0f6", 1, 0.12, false),
	InputBackground:     pair("#fffdf8", "#171d2b"),
	TabsList:            pair("#ebe4d5", "#141a26"),
	TogglePressed:       pairAlpha("#1b1f27", "#edf0f6", 0.12, 0.22, false),
	SliderTrack:         pairAlpha("#1b1f27", "#edf0f6", 0.12, 0.14, false),
	Shadow:              pairAlpha("#1b1f27", "#02040a", 0.18, 0.55, false),
}

func LightTheme() *ui.Theme {
	t := *ui.LightTheme()
	t.Background = s.Hex("#f5f2ea")
	t.Surface = s.Hex("#fffdf8")
	t.SurfaceHover = s.Hex("#efe9db")
	t.SurfacePressed = s.Hex("#f2ead8")
	t.Border = s.Hex("#e3dccd")
	t.BorderStrong = s.Hex("#d6cdba")
	t.Text = s.Hex("#1b1f27")
	t.TextMuted = s.Hex("#6a6253")
	t.Accent = s.Hex("#1f3a5c")
	t.AccentHover = s.Hex("#1f3a5c").Mix(s.Hex("#ffffff"), 0.12)
	t.AccentPressed = s.Hex("#1f3a5c").Mix(s.Hex("#ffffff"), 0.22)
	t.AccentText = s.Hex("#ffffff")
	t.Danger = s.Hex("#c22d2b")
	t.Warning = s.Hex("#8a6212")
	t.Success = s.Hex("#18794e")
	t.Selection = s.Hex("#1f3a5c").Alpha(0.18)
	t.Focus = s.Hex("#1f3a5c")
	t.Scrollbar = s.Hex("#d6cdba")
	t.Inverse = s.Hex("#1b1f27")
	t.InverseText = s.Hex("#f5f2ea")
	t.MenuHighlight = s.Hex("#f1e6c8")
	t.MenuHighlightText = s.Hex("#3f2f0e")
	t.Radius = 10
	t.FontSize = 14
	t.Font = "Microsoft YaHei UI"
	t.Spacing = 4
	t.FocusRingWidth = 1
	t.FocusRingOffset = 1
	return &t
}

func DarkTheme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = s.Hex("#0b0e14")
	t.Surface = s.Hex("#131824")
	t.SurfaceHover = s.Hex("#1c2332")
	t.SurfacePressed = s.Hex("#1d2536")
	t.Border = s.Hex("#232b3b")
	t.BorderStrong = s.Hex("#2c3649")
	t.Text = s.Hex("#edf0f6")
	t.TextMuted = s.Hex("#98a1b3")
	t.Accent = s.Hex("#d8b16a")
	t.AccentHover = s.Hex("#d8b16a").Mix(s.Hex("#ffffff"), 0.10)
	t.AccentPressed = s.Hex("#d8b16a").Mix(s.Hex("#ffffff"), 0.18)
	t.AccentText = s.Hex("#1b1407")
	t.Danger = s.Hex("#ff8583")
	t.Warning = s.Hex("#e8c070")
	t.Success = s.Hex("#4ade80")
	t.Selection = s.Hex("#d8b16a").Alpha(0.24)
	t.Focus = s.Hex("#e0ba74")
	t.Scrollbar = s.Hex("#2c3649")
	t.Inverse = s.Hex("#edf0f6")
	t.InverseText = s.Hex("#0b0e14")
	t.MenuHighlight = s.Hex("#2a2418")
	t.MenuHighlightText = s.Hex("#f0d9a8")
	t.Radius = 10
	t.FontSize = 14
	t.Font = "Microsoft YaHei UI"
	t.Spacing = 4
	t.FocusRingWidth = 1
	t.FocusRingOffset = 1
	return &t
}
