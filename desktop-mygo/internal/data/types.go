package data

import (
	"encoding/json"
	"strconv"
	"strings"
)

type Number struct {
	Value float64
	Valid bool
}

func (n *Number) UnmarshalJSON(b []byte) error {
	*n = Number{}
	text := strings.TrimSpace(string(b))
	if text == "" || text == "null" || text[0] == '"' {
		return nil
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil
	}
	*n = Number{Value: v, Valid: true}
	return nil
}

func (n Number) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return []byte("null"), nil
	}
	return []byte(jsNumberString(n.Value)), nil
}

func (n Number) Float() float64 {
	if !n.Valid {
		return 0
	}
	return n.Value
}

func (n Number) Ptr() *float64 {
	if !n.Valid {
		return nil
	}
	v := n.Value
	return &v
}

func Num(v float64) Number {
	return Number{Value: v, Valid: true}
}

type FlexID string

func (f *FlexID) UnmarshalJSON(b []byte) error {
	*f = ""
	text := strings.TrimSpace(string(b))
	if text == "" || text == "null" {
		return nil
	}
	if text[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return nil
		}
		*f = FlexID(s)
		return nil
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil
	}
	*f = FlexID(jsNumberString(v))
	return nil
}

func (f FlexID) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(f))
}

func (f FlexID) String() string {
	return string(f)
}

type RawValue struct {
	Raw   string
	Valid bool
}

func (r *RawValue) UnmarshalJSON(b []byte) error {
	*r = RawValue{}
	text := strings.TrimSpace(string(b))
	if text == "" || text == "null" {
		return nil
	}
	*r = RawValue{Raw: text, Valid: true}
	return nil
}

func (r RawValue) MarshalJSON() ([]byte, error) {
	if !r.Valid || r.Raw == "" {
		return []byte("null"), nil
	}
	return []byte(r.Raw), nil
}

func (r RawValue) String() string {
	if !r.Valid {
		return ""
	}
	if r.Raw[0] == '"' {
		var text string
		if err := json.Unmarshal([]byte(r.Raw), &text); err != nil {
			return ""
		}
		return text
	}
	return r.Raw
}

func (r RawValue) Float() float64 {
	text := strings.TrimSpace(r.String())
	if text == "" {
		return 0
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0
	}
	return parsed
}

type GameVersion struct {
	GameVersion FlexID `json:"gameVersion"`
	StartTime   string `json:"startTime,omitempty"`
	BattleCount Number `json:"battleCount,omitempty"`
}

type HeroRef struct {
	ID          FlexID `json:"id"`
	HeroID      FlexID `json:"heroId"`
	HeroName    string `json:"heroName"`
	HeroType    Number `json:"heroType,omitempty"`
	IsCarry     bool   `json:"isCarry,omitempty"`
	IsSubCarry  bool   `json:"isSubCarry,omitempty"`
	IsCore      bool   `json:"isCore,omitempty"`
	Price       Number `json:"price,omitempty"`
	HeroStarNum Number `json:"heroStarNum,omitempty"`
	Position    string `json:"position,omitempty"`
}

type TraitRef struct {
	ID    FlexID `json:"id"`
	Name  string `json:"name"`
	Count Number `json:"count,omitempty"`
}

type EquipRef struct {
	HeroID     FlexID `json:"heroId"`
	EquipID    FlexID `json:"equipId"`
	CompHeroID FlexID `json:"compHeroId"`
}

type PlaceDistEntry struct {
	Ranking float64 `json:"ranking"`
	Count   float64 `json:"count"`
}

type CompSummary struct {
	CompID       FlexID     `json:"compId"`
	Name         string     `json:"name"`
	Heroes       []HeroRef  `json:"heroes"`
	Traits       []TraitRef `json:"traits"`
	Equips       []EquipRef `json:"equips"`
	Conditions   []any      `json:"conditions,omitempty"`
	Top4Rate     Number     `json:"top4Rate,omitempty"`
	TopRate      Number     `json:"topRate,omitempty"`
	PickRate     Number     `json:"pickRate,omitempty"`
	AvgPlacement Number     `json:"avgPlacement,omitempty"`
	SampleCount  Number     `json:"sampleCount,omitempty"`
	Tier         string     `json:"tier,omitempty"`
	DataMode     string     `json:"dataMode,omitempty"`
}

type CompDetail struct {
	CompSummary
	Desc                  string           `json:"desc,omitempty"`
	GameCode              string           `json:"gameCode,omitempty"`
	PlacementDistribution []PlaceDistEntry `json:"placementDistribution,omitempty"`
}

type StarBreakdown struct {
	StarLevel    float64 `json:"starLevel"`
	SampleCount  Number  `json:"sampleCount,omitempty"`
	PlayRate     Number  `json:"playRate,omitempty"`
	AvgPlacement Number  `json:"avgPlacement,omitempty"`
}

type EquipCountBreakdown struct {
	EquipCount   float64 `json:"equipCount"`
	SampleCount  Number  `json:"sampleCount,omitempty"`
	PlayRate     Number  `json:"playRate,omitempty"`
	AvgPlacement Number  `json:"avgPlacement,omitempty"`
}

type CompHeroStat struct {
	HeroRef
	SampleCount         Number                `json:"sampleCount,omitempty"`
	PlayRate            Number                `json:"playRate,omitempty"`
	AvgPlacement        Number                `json:"avgPlacement,omitempty"`
	Top4Rate            Number                `json:"top4Rate,omitempty"`
	TopRate             Number                `json:"topRate,omitempty"`
	StarBreakdown       []StarBreakdown       `json:"starBreakdown,omitempty"`
	EquipCountBreakdown []EquipCountBreakdown `json:"equipCountBreakdown,omitempty"`
}

type CompHeroesPiece struct {
	CompID FlexID         `json:"compId,omitempty"`
	Heroes []CompHeroStat `json:"heroes"`
}

type RoundStat struct {
	Round          Number `json:"round,omitempty"`
	RoundLabel     string `json:"roundLabel,omitempty"`
	SampleCount    Number `json:"sampleCount,omitempty"`
	PlayRate       Number `json:"playRate,omitempty"`
	AvgPlacement   Number `json:"avgPlacement,omitempty"`
	Top4Rate       Number `json:"top4Rate,omitempty"`
	TopRate        Number `json:"topRate,omitempty"`
	PlacementDelta Number `json:"placementDelta,omitempty"`
}

type CompHexStat struct {
	HexID          FlexID      `json:"hexId"`
	Name           string      `json:"name"`
	Icon           string      `json:"icon,omitempty"`
	Level          Number      `json:"level,omitempty"`
	SampleCount    Number      `json:"sampleCount,omitempty"`
	PlayRate       Number      `json:"playRate,omitempty"`
	AvgPlacement   Number      `json:"avgPlacement,omitempty"`
	Top4Rate       Number      `json:"top4Rate,omitempty"`
	TopRate        Number      `json:"topRate,omitempty"`
	Rounds         []string    `json:"rounds,omitempty"`
	RoundStats     []RoundStat `json:"roundStats,omitempty"`
	Tier           string      `json:"tier,omitempty"`
	PlacementDelta Number      `json:"placementDelta,omitempty"`
}

type CompHexesPiece struct {
	CompID FlexID        `json:"compId,omitempty"`
	Hexes  []CompHexStat `json:"hexes"`
}

type CompEquipStat struct {
	EquipID      FlexID `json:"equipId"`
	Name         string `json:"name"`
	Picture      string `json:"picture,omitempty"`
	Type         string `json:"type,omitempty"`
	SampleCount  Number `json:"sampleCount,omitempty"`
	PlayRate     Number `json:"playRate,omitempty"`
	AvgPlacement Number `json:"avgPlacement,omitempty"`
	Top4Rate     Number `json:"top4Rate,omitempty"`
	TopRate      Number `json:"topRate,omitempty"`
}

type CompEquipsPiece struct {
	CompID FlexID          `json:"compId,omitempty"`
	Equips []CompEquipStat `json:"equips"`
}

type BattleBuildHero struct {
	HeroID      FlexID `json:"heroId"`
	HeroBaseID  FlexID `json:"heroBaseId,omitempty"`
	HeroStarNum Number `json:"heroStarNum,omitempty"`
	HeroType    Number `json:"heroType,omitempty"`
	Position    string `json:"position,omitempty"`
}

type BattleBuild struct {
	ID           FlexID            `json:"id"`
	GameVersion  string            `json:"gameVersion,omitempty"`
	PeopleNum    Number            `json:"peopleNum,omitempty"`
	SampleCount  Number            `json:"sampleCount,omitempty"`
	WinRate      Number            `json:"winRate,omitempty"`
	AvgPlacement Number            `json:"avgPlacement,omitempty"`
	TopRate      Number            `json:"topRate,omitempty"`
	Top4Rate     Number            `json:"top4Rate,omitempty"`
	BuildKey     string            `json:"buildKey,omitempty"`
	Heroes       []BattleBuildHero `json:"heroes,omitempty"`
	Rank         Number            `json:"rank,omitempty"`
	UpdatedAt    string            `json:"updatedAt,omitempty"`
}

type BattleBuildGroup struct {
	PeopleNum float64       `json:"peopleNum"`
	PlayRate  Number        `json:"playRate,omitempty"`
	Builds    []BattleBuild `json:"builds,omitempty"`
}

type TrendPoint struct {
	Date         string `json:"date"`
	PlayRate     Number `json:"playRate,omitempty"`
	AvgPlacement Number `json:"avgPlacement,omitempty"`
	Top4Rate     Number `json:"top4Rate,omitempty"`
	TopRate      Number `json:"topRate,omitempty"`
	SampleCount  Number `json:"sampleCount,omitempty"`
}

type CompTrendPiece struct {
	CompID FlexID       `json:"compId,omitempty"`
	Trend  []TrendPoint `json:"trend"`
}

type PieceKind string

const (
	PieceHeroes       PieceKind = "heroes"
	PieceHexes        PieceKind = "hexes"
	PieceEquips       PieceKind = "equips"
	PieceBattleBuilds PieceKind = "battle-builds"
	PieceTrend        PieceKind = "trend"
)

type StatsKind string

const (
	StatsHero  StatsKind = "hero"
	StatsEquip StatsKind = "equip"
	StatsHex   StatsKind = "hex"
	StatsTrait StatsKind = "trait"
)

type RecommendedEquip struct {
	EquipID     FlexID `json:"equipId"`
	Name        string `json:"name"`
	Picture     string `json:"picture,omitempty"`
	SampleCount Number `json:"sampleCount,omitempty"`
	PlayRate    Number `json:"playRate,omitempty"`
}

type RecommendedHero struct {
	HeroID      FlexID `json:"heroId"`
	Name        string `json:"name"`
	Picture     string `json:"picture,omitempty"`
	SampleCount Number `json:"sampleCount,omitempty"`
}

type RowMetrics struct {
	SampleCount  Number `json:"sampleCount,omitempty"`
	PlayRate     Number `json:"playRate,omitempty"`
	AvgPlacement Number `json:"avgPlacement,omitempty"`
	Top4Rate     Number `json:"top4Rate,omitempty"`
	TopRate      Number `json:"topRate,omitempty"`
}

type HeroStatsRow struct {
	RowMetrics
	HeroID             FlexID             `json:"heroId"`
	Name               string             `json:"name"`
	Picture            string             `json:"picture,omitempty"`
	Price              Number             `json:"price,omitempty"`
	HeroType           Number             `json:"heroType,omitempty"`
	ThreeStarRate      Number             `json:"threeStarRate,omitempty"`
	ThreeStarPlacement Number             `json:"threeStarPlacement,omitempty"`
	RecommendedEquips  []RecommendedEquip `json:"recommendedEquips,omitempty"`
}

type EquipStatsRow struct {
	RowMetrics
	EquipID           FlexID            `json:"equipId"`
	Name              string            `json:"name"`
	Picture           string            `json:"picture,omitempty"`
	RecommendedHeroes []RecommendedHero `json:"recommendedHeroes,omitempty"`
}

type HexCompHeroRow struct {
	HeroID  FlexID `json:"heroId"`
	Name    string `json:"name"`
	Price   Number `json:"price,omitempty"`
	IsCarry bool   `json:"isCarry,omitempty"`
	IsCore  bool   `json:"isCore,omitempty"`
}

type HexCompRow struct {
	CompID       FlexID           `json:"compId"`
	Name         string           `json:"name"`
	SampleCount  float64          `json:"sampleCount"`
	AvgPlacement Number           `json:"avgPlacement,omitempty"`
	Top4Rate     Number           `json:"top4Rate,omitempty"`
	Heroes       []HexCompHeroRow `json:"heroes"`
}

type HexStatsRow struct {
	RowMetrics
	HexID      FlexID      `json:"hexId"`
	Name       string      `json:"name"`
	Icon       string      `json:"icon,omitempty"`
	Rounds     []string    `json:"rounds,omitempty"`
	RoundStats []RoundStat `json:"roundStats,omitempty"`
}

type TraitTierStatsRow struct {
	TraitTierID  FlexID `json:"traitTierId"`
	SampleCount  Number `json:"sampleCount,omitempty"`
	PlayRate     Number `json:"playRate,omitempty"`
	AvgPlacement Number `json:"avgPlacement,omitempty"`
	Top4Rate     Number `json:"top4Rate,omitempty"`
	TopRate      Number `json:"topRate,omitempty"`
}

type TraitStatsRow struct {
	RowMetrics
	TraitTierID FlexID              `json:"traitTierId,omitempty"`
	TraitID     FlexID              `json:"traitId"`
	Name        string              `json:"name"`
	Picture     string              `json:"picture,omitempty"`
	Tiers       []TraitTierStatsRow `json:"tiers,omitempty"`
}

type OfficialSeasonEntry map[string]any

func (e OfficialSeasonEntry) Value(key string) any {
	if e == nil {
		return nil
	}
	return e[key]
}

func (e OfficialSeasonEntry) Str(key string) string {
	return jsString(e.Value(key))
}

func (e OfficialSeasonEntry) Text(key string) string {
	return clean(e.Value(key))
}

func (e OfficialSeasonEntry) Code(key string) string {
	return code(e.Value(key))
}

func (e OfficialSeasonEntry) Num(key string) float64 {
	return jsNumber(e.Value(key))
}

func (e OfficialSeasonEntry) Name() string {
	return e.Str("name")
}

func (e OfficialSeasonEntry) Picture() string {
	return e.Code("picture")
}

func (e OfficialSeasonEntry) Icon() string {
	return e.Code("icon")
}

func (e OfficialSeasonEntry) ID() string {
	return e.Str("id")
}

type OfficialSeason struct {
	Mode            string                         `json:"mode"`
	Season          string                         `json:"season"`
	Channel         string                         `json:"channel"`
	OfficialVersion string                         `json:"officialVersion"`
	SeasonName      string                         `json:"seasonName"`
	SeasonStartAt   string                         `json:"seasonStartAt,omitempty"`
	OldSeasonNames  []string                       `json:"oldSeasonNames,omitempty"`
	Heroes          map[string]OfficialSeasonEntry `json:"heroes"`
	Equips          map[string]OfficialSeasonEntry `json:"equips"`
	Traits          map[string]OfficialSeasonEntry `json:"traits"`
	Hexes           map[string]OfficialSeasonEntry `json:"hexes"`
}

type OfficialLineupUnit struct {
	IDInLineup  Number `json:"idInLineup,omitempty"`
	ChessType   string `json:"chess_type,omitempty"`
	EquipmentID string `json:"equipment_id,omitempty"`
	HeroID      FlexID `json:"hero_id"`
	IsCarryHero bool   `json:"is_carry_hero,omitempty"`
	Location    string `json:"location,omitempty"`
	NumStar     Number `json:"numStar,omitempty"`
}

type OfficialLineupContact struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Num  Number `json:"num,omitempty"`
}

type OfficialLineupHexBuff struct {
	Recomm  string `json:"recomm,omitempty"`
	Replace string `json:"replace,omitempty"`
}

type OfficialLineupCarryReplace struct {
	Main   string `json:"main,omitempty"`
	Backup string `json:"backup,omitempty"`
}

type OfficialLineupTask struct {
	TaskID  Number `json:"task_id,omitempty"`
	ChessID FlexID `json:"chess_id,omitempty"`
}

type OfficialLineupCardList struct {
	Recomm []any `json:"recomm,omitempty"`
	Backup []any `json:"backup,omitempty"`
}

type OfficialLineupHeroReplace struct {
	HeroID       FlexID `json:"hero_id,omitempty"`
	ReplaceHeros string `json:"replace_heros,omitempty"`
}

type OfficialLineupDetail struct {
	LineName              string                          `json:"line_name,omitempty"`
	LineTag               string                          `json:"line_tag,omitempty"`
	LineFeature           string                          `json:"line_feature,omitempty"`
	EarlyInfo             string                          `json:"early_info,omitempty"`
	DTime                 string                          `json:"d_time,omitempty"`
	LocationInfo          string                          `json:"location_info,omitempty"`
	EnemyInfo             string                          `json:"enemy_info,omitempty"`
	HexInfo               string                          `json:"hex_info,omitempty"`
	Hexbuff               OfficialLineupHexBuff           `json:"hexbuff,omitempty"`
	EquipmentInfo         string                          `json:"equipment_info,omitempty"`
	EquipmentOrder        string                          `json:"equipment_order,omitempty"`
	LevelMap              map[string][]OfficialLineupUnit `json:"levelMap,omitempty"`
	HeroLocation          []OfficialLineupUnit            `json:"hero_location,omitempty"`
	Y21EarlyHeros         []OfficialLineupUnit            `json:"y21_early_heros,omitempty"`
	Y21MetaphaseHeros     []OfficialLineupUnit            `json:"y21_metaphase_heros,omitempty"`
	CarryHeroEquipReplace OfficialLineupCarryReplace      `json:"carry_hero_equip_replace,omitempty"`
	TaskInfo              string                          `json:"task_info,omitempty"`
	TaskList              []OfficialLineupTask            `json:"task_list,omitempty"`
	CardList              OfficialLineupCardList          `json:"card_list,omitempty"`
	CardListInfo          string                          `json:"card_list_info,omitempty"`
	HeroReplace           []OfficialLineupHeroReplace     `json:"hero_replace,omitempty"`
	Contact               []OfficialLineupContact         `json:"contact,omitempty"`
	NeedLevel             Number                          `json:"needLevel,omitempty"`
	EarlyRound            string                          `json:"early_round,omitempty"`
	MetaphaseRound        string                          `json:"metaphase_round,omitempty"`
	ShareCode             string                          `json:"shareCode,omitempty"`
}

type OfficialLineup struct {
	ID        FlexID               `json:"id"`
	Name      string               `json:"name"`
	Author    string               `json:"author,omitempty"`
	RelTime   string               `json:"rel_time,omitempty"`
	Like      RawValue             `json:"like,omitempty"`
	ModeType  string               `json:"mode_type,omitempty"`
	Channel   string               `json:"channel,omitempty"`
	Quality   string               `json:"quality,omitempty"`
	ShareCode string               `json:"shareCode"`
	Detail    OfficialLineupDetail `json:"detail"`
}

type ExplorerTarget struct {
	ID   FlexID `json:"id"`
	Name string `json:"name"`
}

type ExplorerRule struct {
	Type       string `json:"type"`
	TargetID   string `json:"targetId"`
	TargetName string `json:"targetName"`
	StarCount  string `json:"starCount"`
	EquipCount string `json:"equipCount"`
	HexRound   string `json:"hexRound"`
	EquipCarry string `json:"equipCarry"`
	NameMatch  bool   `json:"nameMatch"`
	Enable     bool   `json:"enable"`
	Exclude    bool   `json:"exclude"`
}

type ExplorerOverview struct {
	BattleCount  Number `json:"battleCount,omitempty"`
	AvgPlacement Number `json:"avgPlacement,omitempty"`
	Top4Rate     Number `json:"top4Rate,omitempty"`
	TopRate      Number `json:"topRate,omitempty"`
}

type ExplorerSelection struct {
	Heroes []ExplorerTarget `json:"heroes"`
	Equips []ExplorerTarget `json:"equips"`
	Traits []ExplorerTarget `json:"traits"`
	Hexes  []ExplorerTarget `json:"hexes"`
}

type ExplorerResult struct {
	SetID       int               `json:"setId"`
	GameVersion string            `json:"gameVersion"`
	Overview    *ExplorerOverview `json:"overview"`
	Comps       []CompSummary     `json:"comps"`
}

type OfficialNewsItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author,omitempty"`
	Created     string `json:"created,omitempty"`
	PublishTime string `json:"publishTime,omitempty"`
}

type OfficialNewsResult struct {
	Total *float64           `json:"total,omitempty"`
	Start int                `json:"start"`
	Limit int                `json:"limit"`
	Items []OfficialNewsItem `json:"items"`
}

type OfficialNewsDetail struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author,omitempty"`
	Created     string `json:"created,omitempty"`
	PublishTime string `json:"publishTime,omitempty"`
	HTML        string `json:"html"`
	Text        string `json:"text"`
}

type ChangeCategory string

const (
	ChangeCategoryHero     ChangeCategory = "hero"
	ChangeCategoryEquip    ChangeCategory = "equip"
	ChangeCategoryTrait    ChangeCategory = "trait"
	ChangeCategoryAugment  ChangeCategory = "augment"
	ChangeCategoryMechanic ChangeCategory = "mechanic"
)

type ChangeKind string

const (
	ChangeKindAdded    ChangeKind = "added"
	ChangeKindRemoved  ChangeKind = "removed"
	ChangeKindAdjusted ChangeKind = "adjusted"
)

type ChangeDirection string

const (
	ChangeDirectionBuff    ChangeDirection = "buff"
	ChangeDirectionNerf    ChangeDirection = "nerf"
	ChangeDirectionMixed   ChangeDirection = "mixed"
	ChangeDirectionUnknown ChangeDirection = "unknown"
)

type VersionChange struct {
	Label string `json:"label"`
	Old   string `json:"old"`
	New   string `json:"new"`
	Text  string `json:"text"`
}

type VersionChangeSource struct {
	Kind           string `json:"kind"`
	AnnouncementID string `json:"announcementId,omitempty"`
	Title          string `json:"title,omitempty"`
	Version        string `json:"version,omitempty"`
	VersionLabel   string `json:"versionLabel,omitempty"`
	Date           string `json:"date,omitempty"`
	File           string `json:"file,omitempty"`
	URL            string `json:"url,omitempty"`
}

type VersionChangeItem struct {
	ID         string                `json:"id"`
	Category   ChangeCategory        `json:"category"`
	Change     ChangeKind            `json:"change"`
	Name       string                `json:"name"`
	Changes    []VersionChange       `json:"changes"`
	Detail     string                `json:"detail"`
	Direction  ChangeDirection       `json:"direction"`
	Confidence string                `json:"confidence"`
	Numeric    bool                  `json:"numeric"`
	Unnamed    bool                  `json:"unnamed,omitempty"`
	Picture    string                `json:"picture,omitempty"`
	Price      Number                `json:"price,omitempty"`
	Sources    []VersionChangeSource `json:"sources"`
}

type VersionAnnouncement struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Label string `json:"label"`
	Date  string `json:"date,omitempty"`
}

type VersionInfo struct {
	Version      string               `json:"version"`
	Season       string               `json:"season"`
	SeasonName   string               `json:"seasonName"`
	StartDate    string               `json:"startDate"`
	Announcement *VersionAnnouncement `json:"announcement"`
}

type VersionChangesResult struct {
	From     VersionInfo         `json:"from"`
	To       VersionInfo         `json:"to"`
	Items    []VersionChangeItem `json:"items"`
	Warnings []string            `json:"warnings"`
	Notes    []string            `json:"notes"`
}
