package app

import "github.com/egoist/mygo/plugins/preferences"

type Platform string

const (
	PlatformJcc Platform = "jcc"
	PlatformTft Platform = "tft"
)

const (
	platformKey      = "view.platform"
	PlatformLabelJcc = "金铲铲之战"
	PlatformLabelTft = "云顶之弈"
)

type PlatformFeature string

const (
	FeatureOverview        PlatformFeature = "overview"
	FeatureComps           PlatformFeature = "comps"
	FeatureCompDetail      PlatformFeature = "compDetail"
	FeatureStatsHero       PlatformFeature = "statsHero"
	FeatureStatsEquip      PlatformFeature = "statsEquip"
	FeatureStatsTrait      PlatformFeature = "statsTrait"
	FeatureStatsHex        PlatformFeature = "statsHex"
	FeatureExplorer        PlatformFeature = "explorer"
	FeatureOfficialLineups PlatformFeature = "officialLineups"
	FeatureChanges         PlatformFeature = "changes"
	FeatureNews            PlatformFeature = "news"
	FeatureEquipQuick      PlatformFeature = "equipQuick"
	FeatureFavorites       PlatformFeature = "favorites"
	FeatureProfile         PlatformFeature = "profile"
	FeatureAiSkills        PlatformFeature = "aiSkills"
	FeatureOverlay         PlatformFeature = "overlay"
	FeatureVideos          PlatformFeature = "videos"
)

var platformFeatures = map[Platform]map[PlatformFeature]bool{
	PlatformJcc: {
		FeatureOverview:        true,
		FeatureComps:           true,
		FeatureCompDetail:      true,
		FeatureStatsHero:       true,
		FeatureStatsEquip:      true,
		FeatureStatsTrait:      true,
		FeatureStatsHex:        true,
		FeatureExplorer:        true,
		FeatureOfficialLineups: true,
		FeatureChanges:         true,
		FeatureNews:            true,
		FeatureEquipQuick:      true,
		FeatureFavorites:       true,
		FeatureProfile:         true,
		FeatureAiSkills:        true,
		FeatureOverlay:         true,
		FeatureVideos:          true,
	},
	PlatformTft: {
		FeatureOverview:        true,
		FeatureComps:           true,
		FeatureCompDetail:      true,
		FeatureStatsHero:       true,
		FeatureStatsEquip:      true,
		FeatureStatsTrait:      true,
		FeatureStatsHex:        true,
		FeatureExplorer:        true,
		FeatureOfficialLineups: true,
		FeatureChanges:         false,
		FeatureNews:            true,
		FeatureEquipQuick:      true,
		FeatureFavorites:       true,
		FeatureProfile:         false,
		FeatureAiSkills:        true,
		FeatureOverlay:         true,
		FeatureVideos:          false,
	},
}

func ParsePlatform(raw string) Platform {
	if raw == string(PlatformTft) {
		return PlatformTft
	}
	return PlatformJcc
}

func SavedPlatform() Platform {
	var raw string
	if !preferences.Get(platformKey, &raw) {
		return PlatformJcc
	}
	return ParsePlatform(raw)
}

func PlatformFeatures(p Platform) map[PlatformFeature]bool {
	return platformFeatures[p]
}

func PlatformSupports(p Platform, feature PlatformFeature) bool {
	return platformFeatures[p][feature]
}

func PlatformLabel(p Platform) string {
	if p == PlatformTft {
		return PlatformLabelTft
	}
	return PlatformLabelJcc
}

func PlatformFromLabel(label string) (Platform, bool) {
	switch label {
	case PlatformLabelJcc:
		return PlatformJcc, true
	case PlatformLabelTft:
		return PlatformTft, true
	}
	return PlatformJcc, false
}

func NavEntryVisible(e NavEntry, p Platform) bool {
	if e.Feature == "" {
		return true
	}
	return PlatformSupports(p, e.Feature)
}

func NavGroupVisible(g NavGroup, p Platform) bool {
	for _, e := range g.Entries {
		if NavEntryVisible(e, p) {
			return true
		}
	}
	return false
}

func routeAllowed(p Platform, r Route) bool {
	switch r.Name {
	case NavExplorer:
		return PlatformSupports(p, FeatureExplorer)
	case NavOfficial, NavOfficialDetail:
		return PlatformSupports(p, FeatureOfficialLineups)
	case NavChanges:
		return PlatformSupports(p, FeatureChanges)
	case NavNews, NavNewsDetail:
		return PlatformSupports(p, FeatureNews)
	case NavProfile:
		return PlatformSupports(p, FeatureProfile)
	case NavHexDetail:
		return PlatformSupports(p, FeatureStatsHex)
	case NavStats:
		return r.Kind != StatsHex || PlatformSupports(p, FeatureStatsHex)
	}
	return true
}
