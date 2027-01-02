package overlayui

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type stubKV struct {
	mu   sync.Mutex
	data map[string]string
}

func newStubKV() *stubKV {
	return &stubKV{data: map[string]string{}}
}

func (k *stubKV) Get(key string, value any) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, ok := k.data[key]
	if !ok {
		return false
	}
	return json.Unmarshal([]byte(raw), value) == nil
}

func (k *stubKV) Set(key string, value any) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	k.data[key] = string(raw)
	return nil
}

type stubCalls struct {
	rank   atomic.Int32
	detail atomic.Int32
	equips atomic.Int32
	heroes atomic.Int32
	builds atomic.Int32
	season atomic.Int32
}

type stubFixture struct {
	comps      []data.CompSummary
	detail     data.CompDetail
	detailFail bool
	equips     data.CompEquipsPiece
	heroes     data.CompHeroesPiece
	builds     []data.BattleBuildGroup
	season     *data.OfficialSeason
}

func stubSeason() *data.OfficialSeason {
	return &data.OfficialSeason{
		Mode:            "standard",
		Season:          "19",
		OfficialVersion: "19.2d",
		Heroes: map[string]data.OfficialSeasonEntry{
			"17553": {"id": "17553", "name": "娑娜", "price": "5", "class": "355", "species": "506"},
			"15563": {"id": "15563", "name": "盖伦", "price": "4", "class": "353", "species": "506"},
			"12563": {"id": "12563", "name": "蕾欧娜", "price": "2", "class": "353|355", "species": "507"},
		},
		Equips: map[string]data.OfficialSeasonEntry{
			"1001": {"id": "1001", "name": "暴风之剑", "type": "基础装备", "synthesis1": "0", "synthesis2": "0"},
			"1002": {"id": "1002", "name": "反曲之弓", "type": "基础装备", "synthesis1": "0", "synthesis2": "0"},
			"2006": {"id": "2006", "name": "汲取剑", "type": "成型装备", "synthesis1": "1001", "synthesis2": "1006"},
			"2010": {"id": "2010", "name": "鬼索的狂暴之刃", "type": "成型装备", "synthesis1": "1002", "synthesis2": "1001"},
			"2022": {"id": "2022", "name": "蓝霸符", "type": "成型装备", "synthesis1": "1004", "synthesis2": "1004"},
		},
		Traits: map[string]data.OfficialSeasonEntry{
			"85760101": {"id": "85760101", "checkId": "506", "name": "爵士乐", "level": "1", "num": "2", "numList": "2|3|4"},
			"85760102": {"id": "85760102", "checkId": "506", "name": "爵士乐", "level": "2", "num": "3", "numList": "2|3|4"},
			"85760103": {"id": "85760103", "checkId": "506", "name": "爵士乐", "level": "3", "num": "4", "numList": "2|3|4"},
			"84770101": {"id": "84770101", "checkId": "353", "name": "护卫", "level": "1", "num": "2", "numList": "2|4|6"},
		},
		Hexes: map[string]data.OfficialSeasonEntry{
			"3008": {"id": "3008", "name": "升级咯！"},
		},
	}
}

func stubDetail() data.CompDetail {
	return data.CompDetail{
		CompSummary: data.CompSummary{
			CompID: "150",
			Name:   "琴女17",
			Heroes: []data.HeroRef{
				{ID: "2631", HeroID: "17553", HeroName: "娑娜", IsCarry: true, IsCore: true, Price: data.Num(5), Position: "4,7"},
				{ID: "2632", HeroID: "15563", HeroName: "盖伦", IsCore: true, Price: data.Num(4), HeroStarNum: data.Num(2), Position: "1,2"},
				{ID: "2633", HeroID: "12563", HeroName: "蕾欧娜", IsSubCarry: true, Price: data.Num(2), Position: "1,4"},
			},
			Traits: []data.TraitRef{{ID: "85760102", Name: "爵士乐"}},
			Equips: []data.EquipRef{
				{HeroID: "17553", EquipID: "2022", CompHeroID: "2631"},
				{HeroID: "17553", EquipID: "2010", CompHeroID: "2631"},
				{HeroID: "15563", EquipID: "2006", CompHeroID: "2632"},
			},
			Conditions:   []any{map[string]any{"type": "hex", "value": "3008"}},
			Top4Rate:     data.Num(60.7),
			TopRate:      data.Num(42.27),
			PickRate:     data.Num(0.26),
			AvgPlacement: data.Num(3.7),
			SampleCount:  data.Num(4471),
			Tier:         "S",
		},
		PlacementDistribution: []data.PlaceDistEntry{
			{Ranking: 1, Count: 1890},
			{Ranking: 2, Count: 363},
		},
	}
}

func stubFixtureFull() stubFixture {
	return stubFixture{
		comps: []data.CompSummary{
			{CompID: "150", Name: "琴女17", Tier: "S"},
			{CompID: "126", Name: "6护卫", Tier: "A"},
		},
		detail: stubDetail(),
		equips: data.CompEquipsPiece{CompID: "150", Equips: []data.CompEquipStat{
			{EquipID: "2022", Name: "蓝霸符", Type: "成型装备", SampleCount: data.Num(2675), PlayRate: data.Num(59.83)},
			{EquipID: "2010", Name: "鬼索的狂暴之刃", Type: "成型装备", SampleCount: data.Num(1500), PlayRate: data.Num(33.4)},
		}},
		heroes: data.CompHeroesPiece{CompID: "150", Heroes: []data.CompHeroStat{
			{HeroRef: data.HeroRef{ID: "2631", HeroID: "17553", HeroName: "娑娜"}, StarBreakdown: []data.StarBreakdown{
				{StarLevel: 1, PlayRate: data.Num(20), AvgPlacement: data.Num(4.2)},
				{StarLevel: 2, PlayRate: data.Num(60), AvgPlacement: data.Num(3.44)},
				{StarLevel: 3, PlayRate: data.Num(95), AvgPlacement: data.Num(2.1)},
			}},
		}},
		builds: []data.BattleBuildGroup{
			{PeopleNum: 4, Builds: []data.BattleBuild{{
				ID:          "b1",
				PeopleNum:   data.Num(4),
				SampleCount: data.Num(103),
				WinRate:     data.Num(79.61),
				BuildKey:    "k1",
				Heroes: []data.BattleBuildHero{
					{HeroID: "17553", HeroStarNum: data.Num(1), Position: "4,7"},
					{HeroID: "15563", HeroStarNum: data.Num(2), Position: "1,2"},
				},
			}}},
			{PeopleNum: 6, Builds: []data.BattleBuild{{
				ID:          "b2",
				PeopleNum:   data.Num(6),
				SampleCount: data.Num(64),
				BuildKey:    "k2",
				Heroes:      []data.BattleBuildHero{{HeroID: "17553", Position: "3,3"}},
			}}},
		},
		season: stubSeason(),
	}
}

func stubFixtureSparse() stubFixture {
	return stubFixture{
		comps: []data.CompSummary{{CompID: "777", Name: "空阵"}},
		detail: data.CompDetail{
			CompSummary: data.CompSummary{
				CompID: "777",
				Name:   "空阵",
			},
		},
		season: stubSeason(),
	}
}

func useStub(t *testing.T, fixture stubFixture) *stubCalls {
	t.Helper()
	calls := &stubCalls{}
	previousRank, previousDetail := fetchRank, fetchDetail
	previousEquips, previousHeroes, previousBuilds := fetchEquips, fetchHeroes, fetchBuilds
	previousSeason := loadSeason
	fetchRank = func(ctx context.Context, setId int, force bool) (data.CompRankResult, error) {
		calls.rank.Add(1)
		return data.CompRankResult{SetID: data.DefaultSetID, GameVersion: "19.2d", Comps: fixture.comps}, nil
	}
	fetchDetail = func(ctx context.Context, compID string, gameVersion string, setId int, force bool) (data.CompDetail, error) {
		calls.detail.Add(1)
		if fixture.detailFail {
			return data.CompDetail{}, errors.New("detail broken")
		}
		detail := fixture.detail
		return detail, nil
	}
	fetchEquips = func(ctx context.Context, compID string, gameVersion string, force bool) (data.CompEquipsPiece, error) {
		calls.equips.Add(1)
		return fixture.equips, nil
	}
	fetchHeroes = func(ctx context.Context, compID string, gameVersion string, force bool) (data.CompHeroesPiece, error) {
		calls.heroes.Add(1)
		return fixture.heroes, nil
	}
	fetchBuilds = func(ctx context.Context, compID string, gameVersion string, force bool) ([]data.BattleBuildGroup, error) {
		calls.builds.Add(1)
		return fixture.builds, nil
	}
	loadSeason = func(ctx context.Context, force bool) (*data.OfficialSeason, error) {
		calls.season.Add(1)
		return fixture.season, nil
	}
	t.Cleanup(func() {
		fetchRank, fetchDetail = previousRank, previousDetail
		fetchEquips, fetchHeroes, fetchBuilds = previousEquips, previousHeroes, previousBuilds
		loadSeason = previousSeason
	})
	return calls
}

func useOverlayState(t *testing.T, style app.OverlayStyle, source app.OverlaySource) *app.OverlayState {
	t.Helper()
	state := app.UseOverlay(newStubKV())
	app.UseFavorites(newStubKV())
	state.SetStyle(style)
	state.SetSource(source)
	state.On().Set(true)
	return state
}

func overlayTester(t *testing.T, width float32, height float32) *ui.Tester {
	t.Helper()
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	return ui.NewTester(func() {
		ui.Current().SetThemes(app.LightTheme(), app.DarkTheme())
		ui.Box().Style(s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(s.Transparent),
		)).Children(func() {
			View()
		})
	}, width, height)
}

func waitFor(t *testing.T, tester *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			texts := []string{}
			if tester != nil {
				texts = tester.Texts()
			}
			t.Fatalf("%s missing, texts %q", what, texts)
		}
		if tester != nil {
			tester.Advance(16 * time.Millisecond)
		}
		time.Sleep(time.Millisecond)
	}
}

func waitText(t *testing.T, tester *ui.Tester, want string) {
	t.Helper()
	waitFor(t, tester, want, func() bool { return tester.HasText(want) })
}

func bannedWords() []string {
	return []string{"样" + "本", "胜" + "率", "散" + "件", "Lvl", "Leveling"}
}

func hasBanned(tester *ui.Tester) string {
	texts := tester.Texts()
	for _, word := range bannedWords() {
		for _, text := range texts {
			if strings.Contains(text, word) {
				return word
			}
		}
	}
	return ""
}

func asciiWord(tester *ui.Tester) string {
	for _, text := range tester.Texts() {
		run := 0
		for _, r := range text {
			letter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
			if !letter {
				run = 0
				continue
			}
			run++
			if run >= 2 {
				return text
			}
		}
	}
	return ""
}

var pieces = regexp.MustCompile("[0-9] ?件")

func hasPhrase(tester *ui.Tester, phrase string) bool {
	for _, text := range tester.Texts() {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}

func fixtureName(fixture stubFixture) string {
	if len(fixture.comps) == 0 {
		return ""
	}
	return fixture.comps[0].Name
}

func openStrip(t *testing.T, fixture stubFixture) (*ui.Tester, *app.OverlayState, *stubCalls) {
	t.Helper()
	calls := useStub(t, fixture)
	state := useOverlayState(t, app.OverlayStyleStrip, app.OverlaySourceRank)
	tester := overlayTester(t, app.OverlayStripWidth, 900)
	if name := fixtureName(fixture); name != "" {
		waitText(t, tester, name)
	}
	return tester, state, calls
}

func openPanel(t *testing.T, fixture stubFixture) (*ui.Tester, *app.OverlayState, *stubCalls) {
	t.Helper()
	calls := useStub(t, fixture)
	state := useOverlayState(t, app.OverlayStylePanel, app.OverlaySourceRank)
	tester := overlayTester(t, app.OverlayPanelWidth, 900)
	if name := fixtureName(fixture); name != "" {
		waitText(t, tester, name)
	}
	waitText(t, tester, "速览")
	return tester, state, calls
}

func TestOverlayOffSkipsFetch(t *testing.T) {
	calls := useStub(t, stubFixtureFull())
	app.UseFavorites(newStubKV())
	state := app.UseOverlay(newStubKV())
	state.On().Set(false)
	tester := overlayTester(t, app.OverlayStripWidth, 900)
	for i := 0; i < 20; i++ {
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	if calls.rank.Load() != 0 || calls.detail.Load() != 0 || calls.season.Load() != 0 {
		t.Fatalf("关闭时仍拉取数据 rank=%d detail=%d season=%d",
			calls.rank.Load(), calls.detail.Load(), calls.season.Load())
	}
	if texts := tester.Texts(); len(texts) != 0 {
		t.Fatalf("关闭时不应渲染内容 %q", texts)
	}
}

func TestStripShowsHeroesAndTraits(t *testing.T) {
	tester, _, calls := openStrip(t, stubFixtureFull())
	waitText(t, tester, "爵士乐")
	for _, want := range []string{"2", "3", "4"} {
		if !tester.HasExactText(want) {
			t.Fatalf("羁绊刻度缺少 %q, texts %q", want, tester.Texts())
		}
	}
	if calls.equips.Load() != 0 || calls.heroes.Load() != 0 || calls.builds.Load() != 0 {
		t.Fatalf("紧凑条不应拉取面板数据 equips=%d heroes=%d builds=%d",
			calls.equips.Load(), calls.heroes.Load(), calls.builds.Load())
	}
	if tester.HasText("速览") || tester.HasText("均排") {
		t.Fatalf("紧凑条不应出现页签或统计 %q", tester.Texts())
	}
	if word := hasBanned(tester); word != "" {
		t.Fatalf("紧凑条出现禁用词 %q", word)
	}
}

func TestPanelQuickShowsCoreStats(t *testing.T) {
	tester, state, _ := openPanel(t, stubFixtureFull())
	for _, want := range []string{"速览", "装备", "英雄", "变阵", "条件", "爵士乐", "6 人成型"} {
		waitText(t, tester, want)
	}
	for _, want := range []string{"均排", "前四", "登顶", "登场", "3.70", "60.7%", "42.3%", "0.26/8"} {
		if !tester.HasText(want) {
			t.Fatalf("核心统计缺少 %q, texts %q", want, tester.Texts())
		}
	}
	left, ok := tester.Find("均排")
	if !ok {
		t.Fatalf("缺少均排统计块 %q", tester.Texts())
	}
	for _, label := range []string{"前四", "登顶", "登场"} {
		box, found := tester.Find(label)
		if !found {
			t.Fatalf("缺少统计块 %q", label)
		}
		if box.W != left.W {
			t.Fatalf("统计块 %q 宽度 %v 不同于均排 %v", label, box.W, left.W)
		}
		if box.Y != left.Y {
			t.Fatalf("统计块 %q 顶部 %v 不同于均排 %v", label, box.Y, left.Y)
		}
	}
	if left.W != statCellWidth {
		t.Fatalf("统计块宽度 %v 不是 %v", left.W, statCellWidth)
	}
	if state.ContentHeight().Get() <= 0 {
		t.Fatalf("未上报内容高度")
	}
	if word := hasBanned(tester); word != "" {
		t.Fatalf("速览出现禁用词 %q", word)
	}
	if hasPhrase(tester, "场次") {
		t.Fatalf("速览不应出现场次 %q", tester.Texts())
	}
}

func TestPanelQuickShowsBuildsWinAndLower(t *testing.T) {
	tester, _, _ := openPanel(t, stubFixtureFull())
	waitText(t, tester, "海克斯与羁绊")
	for _, want := range []string{"变阵", "升级", "2 级", "9 级", "1-3", "136", "升级咯！", "×1", "主C", "4 人成型"} {
		if !tester.HasText(want) {
			t.Fatalf("速览缺少 %q, texts %q", want, tester.Texts())
		}
	}
	carry := 0
	for _, text := range tester.Texts() {
		if text == "主C" {
			carry++
		}
	}
	if carry < 2 {
		t.Fatalf("主C 块未渲染 %q", tester.Texts())
	}
	if hasPhrase(tester, "场次") {
		t.Fatalf("变阵行不应出现场次 %q", tester.Texts())
	}
}

func TestPanelQuickHidesCarryBlockWithoutData(t *testing.T) {
	fixture := stubFixtureFull()
	fixture.detail.Equips = nil
	for index := range fixture.detail.Heroes {
		fixture.detail.Heroes[index].IsCarry = false
		fixture.detail.Heroes[index].IsSubCarry = false
	}
	tester, _, _ := openPanel(t, fixture)
	waitText(t, tester, "升级")
	if tester.HasText("主C") {
		t.Fatalf("无主C数据时不应渲染主C块 %q", tester.Texts())
	}
	if !tester.HasText("装备") {
		t.Fatalf("装备块应保留 %q", tester.Texts())
	}
}

func TestPanelItemsTabShowsPriorityAndCarries(t *testing.T) {
	tester, _, _ := openPanel(t, stubFixtureFull())
	waitText(t, tester, "速览")
	if err := tester.Click("装备"); err != nil {
		t.Fatalf("切换装备页签失败 %v", err)
	}
	waitText(t, tester, "蓝霸符")
	if tester.HasText("爵士乐") {
		t.Fatalf("装备页签仍显示速览内容 %q", tester.Texts())
	}
	for _, want := range []string{"鬼索的狂暴之刃", "60%", "33%", "娑娜", "蕾欧娜"} {
		if !tester.HasText(want) {
			t.Fatalf("装备页签缺少 %q, texts %q", want, tester.Texts())
		}
	}
	if word := hasBanned(tester); word != "" {
		t.Fatalf("装备页签出现禁用词 %q", word)
	}
}

func TestPanelUnitsTabShowsStarMarks(t *testing.T) {
	tester, _, _ := openPanel(t, stubFixtureFull())
	waitText(t, tester, "速览")
	if err := tester.Click("英雄"); err != nil {
		t.Fatalf("切换英雄页签失败 %v", err)
	}
	waitText(t, tester, "娑娜")
	for _, want := range []string{"盖伦", "蕾欧娜", "1★ 4.20", "2★ 3.44", "3★ 2.10"} {
		if !tester.HasText(want) {
			t.Fatalf("英雄页签缺少 %q, texts %q", want, tester.Texts())
		}
	}
	if pieces.MatchString(strings.Join(tester.Texts(), " ")) {
		t.Fatalf("英雄页签不应出现件数 %q", tester.Texts())
	}
	if word := hasBanned(tester); word != "" {
		t.Fatalf("英雄页签出现禁用词 %q", word)
	}
}

func TestPanelCompsTabZoomsAndCollapses(t *testing.T) {
	tester, _, _ := openPanel(t, stubFixtureFull())
	waitText(t, tester, "速览")
	if err := tester.Click("变阵"); err != nil {
		t.Fatalf("切换变阵页签失败 %v", err)
	}
	waitText(t, tester, "4 人变阵")
	if !tester.HasText("6 人变阵") {
		t.Fatalf("变阵页签缺少 6 人组 %q", tester.Texts())
	}
	plain, ok := tester.Find("4 人变阵")
	if !ok {
		t.Fatalf("缺少 4 人变阵卡 %q", tester.Texts())
	}
	for _, text := range tester.Texts() {
		if !strings.Contains(text, "%") {
			continue
		}
		box, found := tester.Find(text)
		if !found {
			continue
		}
		if box.Y >= plain.Y {
			t.Fatalf("变阵卡不应出现百分比 %q", text)
		}
	}
	if err := tester.Click("4 人变阵"); err != nil {
		t.Fatalf("放大变阵失败 %v", err)
	}
	waitText(t, tester, "收起")
	if tester.HasText("6 人变阵") {
		t.Fatalf("放大后仍显示其他变阵 %q", tester.Texts())
	}
	zoomed, ok := tester.Find("4 人变阵")
	if !ok {
		t.Fatalf("放大后缺少变阵卡 %q", tester.Texts())
	}
	if zoomed.W <= plain.W {
		t.Fatalf("放大后卡片宽度 %v 未超过 %v", zoomed.W, plain.W)
	}
	if err := tester.Click("收起"); err != nil {
		t.Fatalf("收起失败 %v", err)
	}
	waitText(t, tester, "6 人变阵")
	if tester.HasText("收起") {
		t.Fatalf("收起后仍显示收起按钮 %q", tester.Texts())
	}
}

func TestPanelCompsTabZoomResetsOnTabSwitch(t *testing.T) {
	tester, _, _ := openPanel(t, stubFixtureFull())
	waitText(t, tester, "速览")
	if err := tester.Click("变阵"); err != nil {
		t.Fatalf("切换变阵页签失败 %v", err)
	}
	waitText(t, tester, "4 人变阵")
	if err := tester.Click("4 人变阵"); err != nil {
		t.Fatalf("放大变阵失败 %v", err)
	}
	waitText(t, tester, "收起")
	if err := tester.Click("速览"); err != nil {
		t.Fatalf("切回速览失败 %v", err)
	}
	waitText(t, tester, "升级")
	if err := tester.Click("变阵"); err != nil {
		t.Fatalf("再次切换变阵失败 %v", err)
	}
	waitText(t, tester, "6 人变阵")
	if tester.HasText("收起") {
		t.Fatalf("切页签后未复位放大状态 %q", tester.Texts())
	}
}

func TestPanelConditionsTabShowsHexAndDistribution(t *testing.T) {
	tester, _, _ := openPanel(t, stubFixtureFull())
	waitText(t, tester, "速览")
	if err := tester.Click("条件"); err != nil {
		t.Fatalf("切换条件页签失败 %v", err)
	}
	waitText(t, tester, "升级咯！")
	for _, want := range []string{"第 1 名", "第 8 名"} {
		if !tester.HasText(want) {
			t.Fatalf("名次分布缺少 %q, texts %q", want, tester.Texts())
		}
	}
	if tester.HasText("爵士乐") {
		t.Fatalf("条件页签仍显示速览内容 %q", tester.Texts())
	}
	if word := hasBanned(tester); word != "" {
		t.Fatalf("条件页签出现禁用词 %q", word)
	}
}

func TestPanelTabsHideEmptySections(t *testing.T) {
	tester, state, _ := openPanel(t, stubFixtureSparse())
	if !tester.HasText("速览") {
		t.Fatalf("空阵容缺少速览页签 %q", tester.Texts())
	}
	for _, hidden := range []string{"装备", "英雄", "变阵", "条件"} {
		if tester.HasText(hidden) {
			t.Fatalf("空数据不应显示页签 %q, texts %q", hidden, tester.Texts())
		}
	}
	state.SetTab(app.OverlayTabUnits)
	waitFor(t, tester, "空页签回退", func() bool { return state.Tab().Get() == app.OverlayTabQuick })
}

func TestOverlayFavoritesEmptyShowsHint(t *testing.T) {
	useStub(t, stubFixtureFull())
	state := useOverlayState(t, app.OverlayStyleStrip, app.OverlaySourceFavorites)
	tester := overlayTester(t, app.OverlayStripWidth, 900)
	waitText(t, tester, "还没有收藏阵容")
	if state.Count().Get() != 0 {
		t.Fatalf("收藏为空时套数 %d", state.Count().Get())
	}
}

func TestOverlayDetailFailureShowsFailed(t *testing.T) {
	fixture := stubFixtureFull()
	fixture.detailFail = true
	useStub(t, fixture)
	useOverlayState(t, app.OverlayStylePanel, app.OverlaySourceRank)
	tester := overlayTester(t, app.OverlayPanelWidth, 900)
	waitText(t, tester, "加载失败")
}

func TestOverlayReportsHeightForBothStyles(t *testing.T) {
	stripTester, strip, _ := openStrip(t, stubFixtureFull())
	waitFor(t, stripTester, "紧凑条高度", func() bool { return strip.ContentHeight().Get() > 0 })
	stripHeight := strip.ContentHeight().Get()
	stripWidth, _ := strip.Size()
	if stripWidth != app.OverlayStripWidth {
		t.Fatalf("紧凑条宽度 %d", stripWidth)
	}
	panelTester, panel, _ := openPanel(t, stubFixtureFull())
	waitFor(t, panelTester, "面板高度", func() bool { return panel.ContentHeight().Get() > 0 })
	if panel.ContentHeight().Get() <= stripHeight {
		t.Fatalf("面板高度 %d 未超过紧凑条高度 %d", panel.ContentHeight().Get(), stripHeight)
	}
	if width, height := panel.Size(); width != app.OverlayPanelWidth || height <= 0 {
		t.Fatalf("面板尺寸 %d×%d", width, height)
	}
}

func TestOverlayTextsStayChineseAcrossTabs(t *testing.T) {
	tester, _, _ := openPanel(t, stubFixtureFull())
	waitText(t, tester, "速览")
	for _, tab := range []string{"速览", "装备", "英雄", "变阵", "条件"} {
		if err := tester.Click(tab); err != nil {
			t.Fatalf("切换 %q 失败 %v", tab, err)
		}
		tester.Advance(16 * time.Millisecond)
		if word := hasBanned(tester); word != "" {
			t.Fatalf("%q 页签出现禁用词 %q", tab, word)
		}
		if word := asciiWord(tester); word != "" {
			t.Fatalf("%q 页签出现英文文案 %q", tab, word)
		}
	}
}

func TestOverlayFollowsNextComp(t *testing.T) {
	tester, state, _ := openStrip(t, stubFixtureFull())
	waitText(t, tester, "琴女17")
	if !tester.HasText("6护卫") {
		state.NextComp()
		waitText(t, tester, "6护卫")
	}
	if state.Count().Get() != 2 {
		t.Fatalf("套数 %d", state.Count().Get())
	}
}

func TestOverlayKeepsSelectionAfterRestart(t *testing.T) {
	tester, state, _ := openStrip(t, stubFixtureFull())
	waitText(t, tester, "琴女17")
	state.NextComp()
	waitText(t, tester, "6护卫")
	if state.SelectedID() != "126" {
		t.Fatalf("选中 %q，期望 126", state.SelectedID())
	}
	state.On().Set(false)
	for i := 0; i < 10; i++ {
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	if texts := tester.Texts(); len(texts) != 0 {
		t.Fatalf("关闭后仍渲染内容 %q", texts)
	}
	state.On().Set(true)
	waitText(t, tester, "6护卫")
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("开关后选中 %d / %q，期望 1 / 126", state.Index().Peek(), state.SelectedID())
	}
}

func TestOverlayKeepsSelectionWhenFavoritesChange(t *testing.T) {
	useStub(t, stubFixtureFull())
	store := app.UseFavorites(newStubKV())
	store.AddComp(app.FavoriteComp{CompID: "150", GameVersion: "19.2d", Name: "琴女17"})
	store.AddComp(app.FavoriteComp{CompID: "126", GameVersion: "19.2d", Name: "6护卫"})
	state := app.UseOverlay(newStubKV())
	state.SetStyle(app.OverlayStyleStrip)
	state.SetSource(app.OverlaySourceFavorites)
	state.On().Set(true)
	tester := overlayTester(t, app.OverlayStripWidth, 900)
	waitText(t, tester, "6护卫")
	state.SetIndex(1)
	waitText(t, tester, "琴女17")
	store.AddComp(app.FavoriteComp{CompID: "777", GameVersion: "19.2d", Name: "未定级阵"})
	waitText(t, tester, "琴女17")
	if state.Index().Peek() != 2 || state.SelectedID() != "150" {
		t.Fatalf("列表新增后选中 %d / %q，期望 2 / 150", state.Index().Peek(), state.SelectedID())
	}
	store.RemoveComp("150")
	waitText(t, tester, "6护卫")
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("选中项消失后选中 %d / %q，期望 1 / 126", state.Index().Peek(), state.SelectedID())
	}
}
