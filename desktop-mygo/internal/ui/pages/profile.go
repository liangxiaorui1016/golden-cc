package pages

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	profileEyebrow    = "我的数据"
	profileTitle      = "我的数据"
	profileLoginTitle = "登录"

	profileLoginCardTitle   = "微信扫码登录"
	profileLoginCardHint    = "登录后查看个人段位、场次与近期对局图表。"
	profileLoginButton      = "微信扫码登录"
	profileLoginAgain       = "重新获取二维码"
	profileLoginRefresh     = "刷新二维码"
	profileLoginCancel      = "取消"
	profileQrWaitingHint    = "请使用微信扫描二维码"
	profileQrScannedHint    = "已扫码，请在手机上确认登录"
	profileQrExchangingHint = "正在登录…"
	profileQrRequestingHint = "正在获取二维码…"
	profileLoginExpired     = "登录已失效，请重新扫码登录。"
	profileLoginUnavailable = "登录服务暂时不可用，请稍后重试。"
	profileNetworkFallback  = "请检查网络连接后重试。"

	profileBindTitle       = "绑定角色"
	profileBindSubtitle    = "输入账号 ID 或完整游戏昵称。"
	profileBindPlaceholder = "账号 ID 或完整游戏昵称"
	profileBindSearchLabel = "搜索账号"
	profileBindSearch      = "搜索"
	profileBindChoose      = "选择"
	profileBindNoMatch     = "没有找到匹配的账号。"
	profileBindNoRole      = "这个账号没有金铲铲角色。"
	profileBindNoProfile   = "没有读取到角色资料，请换一个账号。"

	profileLogout          = "退出登录"
	profileRefresh         = "刷新"
	profileChangeBinding   = "更换角色"
	profileLoadingLabel    = "个人数据加载中"
	profileLoadingNote     = "正在读取个人数据…"
	profileFailEyebrow     = "加载失败"
	profileFailTitle       = "个人数据加载失败"
	profileRetry           = "重试"
	profileDefaultNickname = "我的角色"
	profileAchievement     = "成就"
	profileAchievementName = "成就"

	profileStatTotal     = "总场次"
	profileStatTop1      = "吃鸡"
	profileStatTop4      = "前四"
	profileStatTop4Rate  = "前四率"
	profileStatFirstRate = "吃鸡率"

	profileDistTitle     = "名次分布"
	profileRecentTitle   = "最近对局"
	profileHeroesTitle   = "常用英雄"
	profileRatesTitle    = "前四率与吃鸡率"
	profileBattlesTitle  = "近期对局"
	profileDistNote      = "由早到晚 · 数字为名次，前四高亮"
	profileNoBattles     = "最近没有可见的对局。"
	profilePlacementGone = "暂无对局"
	profileNoHeroes      = "暂无英雄记录"
	profileNoUnits       = "无记录"
	profileRateTop4      = "前四率"
	profileRateFirst     = "吃鸡率"
	profileRankLabel     = "第 "
	profileRankTail      = " 名"
	profileHeroGamesTail = " 次"
	profileModeDash      = "—"
	profileTimeDash      = "—"
	profileLevelPrefix   = "Lv"
	profileJoinGap       = " · "
	profileUnitError     = "积分"
)

const (
	profileStageLoggedOut = "logged-out"
	profileStageNeedBind  = "need-bind"
	profileStageLoading   = "loading"
	profileStageReady     = "ready"
	profileStageError     = "error"
)

const (
	profileQrIdle       = "idle"
	profileQrRequesting = "requesting"
	profileQrWaiting    = "waiting"
	profileQrScanned    = "scanned"
	profileQrExchanging = "exchanging"
	profileQrExpired    = "expired"
	profileQrCancelled  = "cancelled"
)

const (
	profileLoginCardWidth  float32 = 420
	profileQrSize          float32 = 208
	profileIconBox         float32 = 48
	profileIconSize        float32 = 24
	profileAvatarSize      float32 = 64
	profileRankSize        float32 = 56
	profileRankIconSize    float32 = 56
	profileAchievementSize float32 = 36
	profileHeroSize        float32 = 46
	profileBattleHero      float32 = 26
	profileTileSize        float32 = 32
	profileRankBox         float32 = 28
	profileDateWidth       float32 = 112
	profileDeltaWidth      float32 = 48
	profileHeroColumn      float32 = 80
	profilePanelMin        float32 = 340
	profileHeroesMin       float32 = 380
	profileRatesMin        float32 = 300
	profileBindWidth       float32 = 672
	profileBattleLimit             = 35
	profileRecentLimit             = 24
	profileHeroLimit               = 10
	profileBattleVisible           = 10
	profileBattleUnits             = 7
	profileQrFailures              = 8
	profileLoginTimeout            = 5 * time.Minute
)

var (
	profilePollInterval = 500 * time.Millisecond
	profileExpiredError = &data.ZmError{Code: data.ZmErrorCodeExpired, Message: profileLoginExpired}
)

type profileUnit struct {
	Name string
	Star int
}

type profileBattle struct {
	Key       string
	Season    string
	Mode      string
	Ranking   int
	LpDelta   *float64
	StartTime *float64
	Units     []profileUnit
}

type profileSnapshot struct {
	Basic     data.ZmBasic
	Stat      data.ZmStatEntry
	Battles   []profileBattle
	UpdatedAt int64
}

type profileHeroUse struct {
	Name  string
	Games int
	Top4  int
}

func profileNumberOf(raw json.RawMessage) (float64, bool) {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" {
		return 0, false
	}
	if text[0] == '"' {
		var decoded string
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return 0, false
		}
		text = strings.TrimSpace(decoded)
		if text == "" {
			return 0, false
		}
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return value, true
}

func profileBattleRows(raw []data.ZmRawBattle) []profileBattle {
	rows := make([]profileBattle, 0, len(raw))
	for index, item := range raw {
		self := item.SpecificBattle
		if self == nil {
			continue
		}
		ranking, ok := profileNumberOf(self.Ranking)
		if !ok {
			continue
		}
		place := int(math.Round(ranking))
		if place < 1 || place > 8 {
			continue
		}
		key := string(item.BattleID)
		if key == "" {
			key = "row-" + strconv.Itoa(index)
		}
		row := profileBattle{
			Key:     key,
			Season:  item.SetName,
			Mode:    item.MatchTypeName,
			Ranking: place,
		}
		if delta, ok := profileNumberOf(self.LpDelta); ok {
			value := delta
			row.LpDelta = &value
		}
		if item.EndTime != nil {
			value := *item.EndTime
			row.StartTime = &value
		}
		for _, piece := range self.PieceList {
			if piece.HeroName == "" {
				continue
			}
			star := 1
			if piece.StarNum != nil && *piece.StarNum > 0 {
				star = *piece.StarNum
			}
			row.Units = append(row.Units, profileUnit{Name: piece.HeroName, Star: star})
		}
		rows = append(rows, row)
	}
	return rows
}

func profilePlacementEntries(battles []profileBattle) []data.PlaceDistEntry {
	counts := make([]float64, 8)
	for _, battle := range battles {
		if battle.Ranking >= 1 && battle.Ranking <= 8 {
			counts[battle.Ranking-1]++
		}
	}
	entries := make([]data.PlaceDistEntry, 0, len(counts))
	for index, count := range counts {
		entries = append(entries, data.PlaceDistEntry{Ranking: float64(index + 1), Count: count})
	}
	return entries
}

func profileRecentBattles(battles []profileBattle) []profileBattle {
	limit := min(len(battles), profileRecentLimit)
	recent := make([]profileBattle, 0, limit)
	for index := 0; index < limit; index++ {
		recent = append(recent, battles[index])
	}
	for left, right := 0, len(recent)-1; left < right; left, right = left+1, right-1 {
		recent[left], recent[right] = recent[right], recent[left]
	}
	return recent
}

func profileHeroUsage(battles []profileBattle) []profileHeroUse {
	counts := map[string]*profileHeroUse{}
	order := make([]string, 0, len(battles))
	for _, battle := range battles {
		seen := map[string]bool{}
		for _, unit := range battle.Units {
			if seen[unit.Name] {
				continue
			}
			seen[unit.Name] = true
			entry, ok := counts[unit.Name]
			if !ok {
				entry = &profileHeroUse{Name: unit.Name}
				counts[unit.Name] = entry
				order = append(order, unit.Name)
			}
			entry.Games++
			if battle.Ranking <= 4 {
				entry.Top4++
			}
		}
	}
	list := make([]profileHeroUse, 0, len(order))
	for _, name := range order {
		list = append(list, *counts[name])
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Games != list[j].Games {
			return list[i].Games > list[j].Games
		}
		return list[i].Top4 > list[j].Top4
	})
	if len(list) > profileHeroLimit {
		list = list[:profileHeroLimit]
	}
	return list
}

func profileStatValue(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func profileRate(part float64, total float64) *float64 {
	if total <= 0 {
		return nil
	}
	rate := part / total * 100
	return &rate
}

func profileTotals(stat data.ZmStatEntry) (float64, float64, float64) {
	if stat.StatList == nil {
		return 0, 0, 0
	}
	return profileStatValue(stat.StatList.Total), profileStatValue(stat.StatList.Top1), profileStatValue(stat.StatList.Top4)
}

func profileBattleDate(seconds *float64) string {
	if seconds == nil || *seconds == 0 {
		return profileTimeDash
	}
	return time.Unix(int64(*seconds), 0).Format("01-02 15:04")
}

func profileHeroMeta(season *data.OfficialSeason, name string) (string, int) {
	if season == nil {
		return "", 0
	}
	for _, entry := range season.Heroes {
		if entry.Name() != name {
			continue
		}
		picture := entry.Picture()
		if picture == "" {
			picture = entry.Icon()
		}
		price := int(entry.Num("price"))
		if price < 1 || price > 5 {
			price = 0
		}
		return picture, price
	}
	return "", 0
}

func profileRankColor(ranking int) s.Color {
	if ranking >= 1 && ranking <= 8 {
		return app.Tokens.Rank[ranking-1]
	}
	return app.Tokens.Rank[7]
}

func profileRankLabelText(ranking int) string {
	return profileRankLabel + strconv.Itoa(ranking) + profileRankTail
}

func profileDeltaTone(delta *float64) s.Color {
	if delta != nil && *delta > 0 {
		return app.Tokens.Up
	}
	if delta != nil && *delta < 0 {
		return app.Tokens.Down
	}
	return s.Palette.TextMuted
}

func profileMessage(err error) string {
	var target *data.ZmError
	if errors.As(err, &target) && target.Message != "" {
		return target.Message
	}
	return profileNetworkFallback
}

func profileExpired(err error) bool {
	return data.ZmErrorCodeOf(err) == data.ZmErrorCodeExpired
}

var profileQrCache struct {
	mu    sync.Mutex
	src   string
	image *ui.Bitmap
}

func profileQrBitmap(src string) *ui.Bitmap {
	if src == "" {
		return nil
	}
	profileQrCache.mu.Lock()
	defer profileQrCache.mu.Unlock()
	if profileQrCache.src == src && profileQrCache.image != nil {
		return profileQrCache.image
	}
	encoded := src
	if _, tail, found := strings.Cut(src, ","); found {
		encoded = tail
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil
	}
	bitmap, err := ui.DecodeBitmap(raw)
	if err != nil {
		return nil
	}
	profileQrCache.src = src
	profileQrCache.image = bitmap
	return bitmap
}

type profileState struct {
	host        *ui.Context
	session     *ui.Signal[*data.ZmSession]
	binding     *ui.Signal[*data.ZmBinding]
	stage       *ui.Signal[string]
	qr          *ui.Signal[string]
	qrImage     *ui.Signal[string]
	loginError  *ui.Signal[string]
	snapshot    *ui.Signal[*profileSnapshot]
	dataError   *ui.Signal[string]
	candidates  *ui.Signal[[]data.ZmUser]
	keyword     *ui.Signal[string]
	bindLoading *ui.Signal[bool]
	bindError   *ui.Signal[string]
	seasonRes   *resource[*data.OfficialSeason]
	mu          sync.Mutex
	gen         int
}

func newProfileState() *profileState {
	return &profileState{
		host:        ui.Current(),
		session:     ui.NewSignal[*data.ZmSession](nil),
		binding:     ui.NewSignal[*data.ZmBinding](nil),
		stage:       ui.NewSignal(profileStageLoggedOut),
		qr:          ui.NewSignal(profileQrIdle),
		qrImage:     ui.NewSignal(""),
		loginError:  ui.NewSignal(""),
		snapshot:    ui.NewSignal[*profileSnapshot](nil),
		dataError:   ui.NewSignal(""),
		candidates:  ui.NewSignalFunc[[]data.ZmUser](nil, nil),
		keyword:     ui.NewSignal(""),
		bindLoading: ui.NewSignal(false),
		bindError:   ui.NewSignal(""),
	}
}

func (st *profileState) generationNow() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.gen
}

func (st *profileState) bumpGeneration() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.gen++
	return st.gen
}

func (st *profileState) seasonResource() *resource[*data.OfficialSeason] {
	if st.seasonRes == nil {
		st.seasonRes = newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
			return data.LoadOfficialSeason(ctx, false)
		})
	}
	return st.seasonRes
}

func (st *profileState) start() {
	stored := data.LoadStoredSession()
	if stored == nil {
		st.stage.Set(profileStageLoggedOut)
		return
	}
	st.session.Set(stored)
	bound := data.LoadStoredBinding()
	if bound == nil {
		st.stage.Set(profileStageNeedBind)
		return
	}
	st.binding.Set(bound)
	st.stage.Set(profileStageReady)
	st.loadProfile()
}

func (st *profileState) expire() {
	st.bumpGeneration()
	st.session.Set(nil)
	st.binding.Set(nil)
	st.snapshot.Set(nil)
	st.stage.Set(profileStageLoggedOut)
	st.qr.Set(profileQrIdle)
	st.qrImage.Set("")
	st.loginError.Set(profileLoginExpired)
	data.ClearStoredSession()
	data.ClearStoredBinding()
}

func profileFreshSession(ctx context.Context, current *data.ZmSession) (data.ZmSession, error) {
	if current == nil {
		return data.ZmSession{}, profileExpiredError
	}
	return data.RefreshSession(ctx, *current)
}

func profileFetchSnapshot(ctx context.Context, session data.ZmSession, binding data.ZmBinding) (profileSnapshot, error) {
	cookie := data.SessionCookie(session)
	var (
		basic data.ZmBasic
		stat  data.ZmStatEntry
		page  data.ZmBattlePage
		fail  error
		once  sync.Once
		wg    sync.WaitGroup
	)
	record := func(err error) {
		if err == nil {
			return
		}
		once.Do(func() { fail = err })
	}
	wg.Add(3)
	go func() {
		defer wg.Done()
		value, err := data.ZmBasicInfo(ctx, cookie, binding.Scene)
		record(err)
		basic = value
	}()
	go func() {
		defer wg.Done()
		value, err := data.ZmBattleStat(ctx, cookie, binding.Scene)
		record(err)
		stat = value
	}()
	go func() {
		defer wg.Done()
		value, err := data.ZmBattleList(ctx, cookie, binding.Scene, "")
		record(err)
		page = value
	}()
	wg.Wait()
	if fail != nil {
		return profileSnapshot{}, fail
	}
	raw := make([]data.ZmRawBattle, 0, len(page.BattleList))
	raw = append(raw, page.BattleList...)
	if page.NextBaton != "" {
		next, err := data.ZmBattleList(ctx, cookie, binding.Scene, page.NextBaton)
		if err != nil {
			return profileSnapshot{}, err
		}
		raw = append(raw, next.BattleList...)
	}
	battles := profileBattleRows(raw)
	if len(battles) > profileBattleLimit {
		battles = battles[:profileBattleLimit]
	}
	return profileSnapshot{Basic: basic, Stat: stat, Battles: battles, UpdatedAt: time.Now().UnixMilli()}, nil
}

func (st *profileState) loadProfile() {
	binding := st.binding.Peek()
	if binding == nil {
		return
	}
	session := st.session.Peek()
	host := st.host
	st.stage.Set(profileStageLoading)
	st.dataError.Set("")
	st.loginError.Set("")
	go func() {
		fail := func(err error) {
			host.Post(func() {
				if profileExpired(err) {
					st.expire()
					return
				}
				st.dataError.Set(profileMessage(err))
				st.stage.Set(profileStageError)
			})
		}
		next, err := profileFreshSession(context.Background(), session)
		if err != nil {
			fail(err)
			return
		}
		if session == nil || next != *session {
			host.Post(func() {
				fresh := next
				st.session.Set(&fresh)
				_ = data.SaveStoredSession(fresh)
			})
		}
		snapshot, err := profileFetchSnapshot(context.Background(), next, *binding)
		if err != nil {
			fail(err)
			return
		}
		host.Post(func() {
			st.snapshot.Set(&snapshot)
			st.stage.Set(profileStageReady)
		})
	}()
}

func (st *profileState) cancelLogin() {
	st.bumpGeneration()
	st.qr.Set(profileQrIdle)
	st.qrImage.Set("")
	st.loginError.Set("")
}

func (st *profileState) startQrLogin() {
	host := st.host
	generation := st.bumpGeneration()
	st.loginError.Set("")
	st.dataError.Set("")
	st.stage.Set(profileStageLoggedOut)
	st.qr.Set(profileQrRequesting)
	st.qrImage.Set("")
	go func() {
		qr, err := data.RequestWxQr(context.Background())
		if err != nil {
			host.Post(func() {
				if st.generationNow() != generation {
					return
				}
				st.qr.Set(profileQrIdle)
				st.qrImage.Set("")
				st.loginError.Set(profileMessage(err))
			})
			return
		}
		host.Post(func() {
			if st.generationNow() != generation {
				return
			}
			st.qrImage.Set(qr.Image)
			st.qr.Set(profileQrWaiting)
		})
		st.pollQr(generation, qr)
	}()
}

func (st *profileState) pollQr(generation int, qr data.WxQr) {
	host := st.host
	ctx := context.Background()
	last := 0
	hasLast := false
	failures := 0
	deadline := time.Now().Add(profileLoginTimeout)
	failed := func(message string) {
		host.Post(func() {
			if st.generationNow() != generation {
				return
			}
			st.qr.Set(profileQrIdle)
			st.qrImage.Set("")
			st.loginError.Set(message)
		})
	}
	for st.generationNow() == generation && time.Now().Before(deadline) {
		var pointer *int
		if hasLast {
			value := last
			pointer = &value
		}
		result := data.PollWxQr(ctx, qr.UUID, pointer)
		if st.generationNow() != generation {
			return
		}
		if result.Errcode == nil {
			failures++
			if failures >= profileQrFailures {
				failed(profileNetworkFallback)
				return
			}
		} else {
			failures = 0
		}
		code := 0
		if result.Errcode != nil {
			code = *result.Errcode
		}
		switch {
		case code == 405 && result.Code != "":
			host.Post(func() {
				if st.generationNow() != generation {
					return
				}
				st.qr.Set(profileQrExchanging)
			})
			account, err := data.ExchangeWxCode(ctx, result.Code)
			if err != nil {
				failed(profileMessage(err))
				return
			}
			if st.generationNow() != generation {
				return
			}
			st.afterLogin(generation, account)
			return
		case code == 403:
			host.Post(func() {
				if st.generationNow() != generation {
					return
				}
				st.qr.Set(profileQrCancelled)
			})
			return
		case code == 500:
			failed(profileLoginUnavailable)
			return
		case code == 402:
			next, err := data.RequestWxQr(ctx)
			if err != nil {
				failed(profileMessage(err))
				return
			}
			if st.generationNow() != generation {
				return
			}
			qr = next
			hasLast = false
			host.Post(func() {
				if st.generationNow() != generation {
					return
				}
				st.qrImage.Set(next.Image)
				st.qr.Set(profileQrWaiting)
			})
			continue
		case code == 404:
			if !hasLast || last != 404 {
				host.Post(func() {
					if st.generationNow() != generation {
						return
					}
					st.qr.Set(profileQrScanned)
				})
			}
			last, hasLast = 404, true
		case code == 408:
			last, hasLast = 0, false
		}
		time.Sleep(profilePollInterval)
	}
	host.Post(func() {
		if st.generationNow() == generation {
			st.qr.Set(profileQrExpired)
		}
	})
}

func (st *profileState) afterLogin(generation int, account data.ZmSession) {
	host := st.host
	host.Post(func() {
		if st.generationNow() != generation {
			return
		}
		fresh := account
		st.session.Set(&fresh)
		_ = data.SaveStoredSession(account)
		st.stage.Set(profileStageLoading)
		st.dataError.Set("")
	})
	card, err := data.ZmGetCard(context.Background(), data.SessionCookie(account), account.UserID)
	if err != nil {
		host.Post(func() {
			if st.generationNow() != generation {
				return
			}
			if profileExpired(err) {
				st.expire()
				return
			}
			st.qr.Set(profileQrIdle)
			st.qrImage.Set("")
			st.dataError.Set(profileMessage(err))
			st.stage.Set(profileStageNeedBind)
		})
		return
	}
	bound := data.BindingFromCard(card, account.UserID, "")
	if bound == nil {
		host.Post(func() {
			if st.generationNow() != generation {
				return
			}
			st.qr.Set(profileQrIdle)
			st.qrImage.Set("")
			st.stage.Set(profileStageNeedBind)
		})
		return
	}
	host.Post(func() {
		if st.generationNow() != generation {
			return
		}
		saved := *bound
		st.binding.Set(&saved)
		_ = data.SaveStoredBinding(saved)
		st.loadProfile()
	})
}

func (st *profileState) searchBind() {
	query := strings.TrimSpace(st.keyword.Peek())
	if query == "" {
		return
	}
	session := st.session.Peek()
	host := st.host
	st.bindLoading.Set(true)
	st.bindError.Set("")
	go func() {
		next, err := profileFreshSession(context.Background(), session)
		if err != nil {
			host.Post(func() {
				if profileExpired(err) {
					st.bindLoading.Set(false)
					st.expire()
					return
				}
				st.bindError.Set(profileMessage(err))
				st.bindLoading.Set(false)
			})
			return
		}
		cookie := data.SessionCookie(next)
		users, err := data.SearchZmUsers(context.Background(), cookie, query, "")
		if err == nil && len(users) == 0 {
			users, err = data.SearchZmUsers(context.Background(), cookie, query, "jgame")
		}
		if err != nil {
			host.Post(func() {
				if profileExpired(err) {
					st.bindLoading.Set(false)
					st.expire()
					return
				}
				st.bindError.Set(profileMessage(err))
				st.bindLoading.Set(false)
			})
			return
		}
		host.Post(func() {
			st.candidates.Set(users)
			if len(users) == 0 {
				st.bindError.Set(profileBindNoMatch)
			}
			st.bindLoading.Set(false)
		})
	}()
}

func (st *profileState) chooseBind(user data.ZmUser) {
	session := st.session.Peek()
	host := st.host
	st.bindLoading.Set(true)
	st.bindError.Set("")
	go func() {
		fail := func(err error) {
			host.Post(func() {
				if profileExpired(err) {
					st.bindLoading.Set(false)
					st.expire()
					return
				}
				st.bindError.Set(profileMessage(err))
				st.bindLoading.Set(false)
			})
		}
		next, err := profileFreshSession(context.Background(), session)
		if err != nil {
			fail(err)
			return
		}
		card, err := data.ZmGetCard(context.Background(), data.SessionCookie(next), user.UserID)
		if err != nil {
			fail(err)
			return
		}
		if card == nil {
			host.Post(func() {
				st.bindError.Set(profileBindNoRole)
				st.bindLoading.Set(false)
			})
			return
		}
		bound := data.BindingFromCard(card, user.UserID, user.UserAppNum)
		if bound == nil {
			host.Post(func() {
				st.bindError.Set(profileBindNoProfile)
				st.bindLoading.Set(false)
			})
			return
		}
		host.Post(func() {
			saved := *bound
			st.binding.Set(&saved)
			_ = data.SaveStoredBinding(saved)
			st.candidates.Set(nil)
			st.keyword.Set("")
			st.bindLoading.Set(false)
			st.loadProfile()
		})
	}()
}

func (st *profileState) changeBinding() {
	st.bindError.Set("")
	st.candidates.Set(nil)
	st.keyword.Set("")
	st.binding.Set(nil)
	st.snapshot.Set(nil)
	data.ClearStoredBinding()
	st.stage.Set(profileStageNeedBind)
}

func (st *profileState) logout() {
	st.bumpGeneration()
	st.session.Set(nil)
	st.binding.Set(nil)
	st.snapshot.Set(nil)
	st.stage.Set(profileStageLoggedOut)
	st.qr.Set(profileQrIdle)
	st.qrImage.Set("")
	st.loginError.Set("")
	st.dataError.Set("")
	st.candidates.Set(nil)
	st.bindError.Set("")
	st.keyword.Set("")
	data.ClearStoredSession()
	data.ClearStoredBinding()
}

func profileQrHint(state string) string {
	switch state {
	case profileQrScanned:
		return profileQrScannedHint
	case profileQrExchanging:
		return profileQrExchangingHint
	}
	return profileQrWaitingHint
}

type profileViewKey struct {
	Stage     string
	Session   *data.ZmSession
	Binding   *data.ZmBinding
	Snapshot  *profileSnapshot
	DataError string
}

type profileLoginKey struct {
	Qr     string
	Image  string
	Failed string
}

func Profile(a *app.App) ui.Element {
	st := newProfileState()
	st.start()
	return components.PageEnter(func() {
		ui.DynamicOn(func() profileViewKey {
			return profileViewKey{
				Stage:     st.stage.Get(),
				Session:   st.session.Get(),
				Binding:   st.binding.Get(),
				Snapshot:  st.snapshot.Get(),
				DataError: st.dataError.Get(),
			}
		}, func(current profileViewKey) {
			switch {
			case current.Session == nil:
				profileLoginView(st)
			case current.Stage == profileStageNeedBind:
				profileBindView(st)
			case current.Stage == profileStageError:
				profileErrorView(st, current.DataError)
			case current.Stage == profileStageReady && current.Snapshot != nil:
				profileDashboardView(st, *current.Snapshot, current.Binding)
			default:
				profileLoadingView()
			}
		})
	})
}

func profileLoginView(st *profileState) {
	components.PageHeader(components.Head{Title: profileLoginTitle, Eyebrow: profileEyebrow})
	ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(0, 24, 24, 24),
	)).Children(func() {
		components.Panel(components.PanelProps{
			Extra: []s.Attr{s.Width(profileLoginCardWidth), s.Align(s.Center), s.Gap(16), s.Padding(24)},
			Children: func() {
				ui.Column().Style(s.Of(
					s.AlignSelf(s.Center),
					s.Align(s.Center),
					s.Gap(8),
				)).Children(func() {
					ui.Box().Style(s.Of(
						s.Width(profileIconBox),
						s.Height(profileIconBox),
						s.NoShrink(true),
						s.AlignSelf(s.Center),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Radius(16),
						s.Background(s.Palette.Background),
					)).Children(func() {
						ui.Icon(icon.Must("user")).Style(s.Of(
							s.Width(profileIconSize),
							s.Height(profileIconSize),
							s.TextColor(s.Palette.Text),
						))
					})
					ui.Text(profileLoginCardTitle).Style(s.Of(
						s.FontSize(16),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Text),
						s.TextAlign(s.Center),
						s.AlignSelf(s.Center),
					))
					ui.Text(profileLoginCardHint).Style(s.Of(
						s.FontSize(14),
						s.TextColor(s.Palette.TextMuted),
						s.TextAlign(s.Center),
						s.AlignSelf(s.Center),
					))
				})
				ui.DynamicOn(func() profileLoginKey {
					return profileLoginKey{
						Qr:     st.qr.Get(),
						Image:  st.qrImage.Get(),
						Failed: st.loginError.Get(),
					}
				}, func(current profileLoginKey) {
					profileLoginBody(st, current)
				})
			},
		})
	})
}

func profileLoginCentered(child func()) ui.Element {
	return ui.Row().Style(s.Of(
		s.AlignSelf(s.Center),
		s.Align(s.Center),
		s.Justify(s.Center),
	)).Children(child)
}

func profileLoginBody(st *profileState, current profileLoginKey) {
	showing := current.Qr == profileQrWaiting || current.Qr == profileQrScanned || current.Qr == profileQrExchanging
	if showing {
		if current.Image != "" {
			if bitmap := profileQrBitmap(current.Image); bitmap != nil {
				profileLoginCentered(func() {
					ui.Box().Style(s.Of(
						s.NoShrink(true),
						s.Padding(8),
						s.Radius(16),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Background(s.Palette.Background),
					)).Children(func() {
						ui.Image(bitmap).Fit(ui.Contain).Style(s.Of(
							s.Width(profileQrSize),
							s.Height(profileQrSize),
						))
					})
				})
			}
		}
		ui.Text(profileQrHint(current.Qr)).Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
			s.TextAlign(s.Center),
			s.AlignSelf(s.Center),
		))
		if current.Qr != profileQrExchanging {
			profileLoginCentered(func() {
				button.Outline(profileLoginRefresh, st.startQrLogin)
				button.Ghost(profileLoginCancel, st.cancelLogin)
			})
		}
	}
	if current.Qr == profileQrRequesting {
		profileLoginCentered(func() {
			feedback.Spin(profileQrRequestingHint, feedback.SpinOptions{Size: feedback.SpinLarge})
		})
		ui.Text(profileQrRequestingHint).Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
			s.TextAlign(s.Center),
			s.AlignSelf(s.Center),
		))
	}
	if current.Qr == profileQrIdle || current.Qr == profileQrExpired || current.Qr == profileQrCancelled {
		label := profileLoginButton
		if current.Qr != profileQrIdle {
			label = profileLoginAgain
		}
		profileLoginCentered(func() {
			button.Solid(label, st.startQrLogin)
		})
	}
	if current.Failed != "" {
		ui.Text(current.Failed).Style(s.Of(
			s.FontSize(14),
			s.TextColor(app.Tokens.Down),
			s.TextAlign(s.Center),
			s.AlignSelf(s.Center),
		))
	}
}

func profileCandidateName(user data.ZmUser) string {
	if user.UserName != "" {
		return user.UserName
	}
	return user.UserID
}

func profileCandidateDesc(user data.ZmUser) string {
	if user.UserDesc != "" {
		return user.UserDesc
	}
	if user.UserAppNum != "" {
		return "ID " + user.UserAppNum
	}
	return ""
}

func profileCandidateRow(user data.ZmUser, st *profileState) ui.Element {
	name := profileCandidateName(user)
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(10, 12),
		s.Radius(10),
		s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)).Label(profileBindChoose + name).OnClick(func() {
		st.chooseBind(user)
	}).Children(func() {
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(name).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			if desc := profileCandidateDesc(user); desc != "" {
				ui.Text(desc).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			}
		})
		ui.Icon(icon.Must("chevron-right")).Style(s.Of(
			s.Width(16),
			s.Height(16),
			s.NoShrink(true),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func profileBindView(st *profileState) {
	components.PageHeader(components.Head{
		Title:    profileBindTitle,
		Eyebrow:  profileEyebrow,
		Subtitle: profileBindSubtitle,
		Actions: func() {
			button.Ghost(profileLogout, st.logout)
		},
	})
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Align(s.Start),
		s.Padding(16, 24, 24, 24),
	)).Children(func() {
		components.Panel(components.PanelProps{
			Extra: []s.Attr{s.MaxWidth(profileBindWidth), s.Grow(1), s.Gap(12), s.Padding(16)},
			Children: func() {
				ui.Show(func() bool { return st.dataError.Get() != "" }, func() {
					ui.Text(func() string { return st.dataError.Get() }).Style(s.Of(
						s.FontSize(14),
						s.TextColor(app.Tokens.Down),
					))
				})
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
					ui.Box().Style(s.Of(s.MinWidth(192), s.Grow(1))).Children(func() {
						ui.SearchField(st.keyword).Placeholder(profileBindPlaceholder).Label(profileBindSearchLabel)
					})
					button.LoadingButton(profileBindSearch, st.bindLoading, st.searchBind)
				})
				ui.Show(func() bool { return st.bindError.Get() != "" }, func() {
					ui.Text(func() string { return st.bindError.Get() }).Style(s.Of(
						s.FontSize(14),
						s.TextColor(app.Tokens.Down),
					))
				})
				ui.For(st.candidates, func(user data.ZmUser) string { return user.UserID }, func(user data.ZmUser) {
					profileCandidateRow(user, st)
				})
			},
		})
	})
}

func profileLoadingView() {
	ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(12),
	)).Children(func() {
		feedback.Spin(profileLoadingLabel, feedback.SpinOptions{Size: feedback.SpinLarge})
		ui.Text(profileLoadingNote).Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func profileErrorView(st *profileState, message string) {
	components.PageHeader(components.Head{Title: profileTitle, Eyebrow: profileFailEyebrow})
	ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Gap(12),
		s.Padding(0, 24, 24, 24),
	)).Children(func() {
		feedback.Alert(feedback.ToneDanger, profileFailTitle, message)
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
			button.Outline(profileRetry, st.loadProfile)
			button.Ghost(profileLogout, st.logout)
		})
	})
}

func profileDashboardView(st *profileState, snapshot profileSnapshot, binding *data.ZmBinding) {
	season := deref(st.seasonResource().loaded())
	total, top1, top4 := profileTotals(snapshot.Stat)
	top4Rate := profileRate(top4, total)
	firstRate := profileRate(top1, total)
	components.PageHeader(components.Head{
		Title: profileTitle,
		Actions: func() {
			button.Ghost(profileRefresh, st.loadProfile)
			button.Ghost(profileChangeBinding, st.changeBinding)
			button.Ghost(profileLogout, st.logout)
		},
	})
	ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill),
			s.Gap(16),
			s.Padding(16, 24, 24, 24),
		)).Children(func() {
			profileIdentityPanel(snapshot, binding)
			components.StatStrip(components.StatStripProps{Items: []components.StatStripItem{
				{Label: profileStatTotal, Value: components.FormatInt(&total)},
				{Label: profileStatTop1, Value: components.FormatInt(&top1)},
				{Label: profileStatTop4, Value: components.FormatInt(&top4)},
				{Label: profileStatTop4Rate, Value: components.FormatPercent(top4Rate)},
				{Label: profileStatFirstRate, Value: components.FormatPercent(firstRate)},
			}})
			if len(snapshot.Battles) == 0 {
				components.EmptyHint(components.EmptyHintProps{Text: profileNoBattles})
				return
			}
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
				count := float64(len(snapshot.Battles))
				components.Panel(components.PanelProps{
					Extra: []s.Attr{s.MinWidth(profilePanelMin), s.Grow(1), s.Gap(12), s.Padding(16)},
					Children: func() {
						components.SectionHeader(components.SectionHeaderProps{Title: profileDistTitle})
						components.DistributionBars(components.DistributionBarsProps{
							Entries:     profilePlacementEntries(snapshot.Battles),
							SampleCount: &count,
						})
					},
				})
				components.Panel(components.PanelProps{
					Extra: []s.Attr{s.MinWidth(profilePanelMin), s.Grow(1), s.Gap(12), s.Padding(16)},
					Children: func() {
						components.SectionHeader(components.SectionHeaderProps{Title: profileRecentTitle})
						profilePlacementPanel(snapshot.Battles)
					},
				})
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
				components.Panel(components.PanelProps{
					Extra: []s.Attr{s.MinWidth(profileHeroesMin), s.Grow(1), s.Gap(12), s.Padding(16)},
					Children: func() {
						components.SectionHeader(components.SectionHeaderProps{Title: profileHeroesTitle})
						profileHeroPanel(snapshot.Battles, season)
					},
				})
				components.Panel(components.PanelProps{
					Extra: []s.Attr{s.MinWidth(profileRatesMin), s.Grow(1), s.Gap(12), s.Padding(16)},
					Children: func() {
						components.SectionHeader(components.SectionHeaderProps{Title: profileRatesTitle})
						profileRatesPanel(top4Rate, firstRate)
					},
				})
			})
			components.Panel(components.PanelProps{
				Extra: []s.Attr{s.Width(s.Fill), s.Gap(8), s.Padding(16)},
				Children: func() {
					components.SectionHeader(components.SectionHeaderProps{Title: profileBattlesTitle})
					profileBattleList(snapshot.Battles, season)
				},
			})
		})
	})
}

func profileIdentityPanel(snapshot profileSnapshot, binding *data.ZmBinding) ui.Element {
	basic := snapshot.Basic
	nickname := basic.NickName
	if nickname == "" && binding != nil {
		nickname = binding.GameNickName
	}
	if nickname == "" {
		nickname = profileDefaultNickname
	}
	parts := make([]string, 0, 3)
	area := basic.AreaName
	if area == "" && binding != nil {
		area = binding.AreaName
	}
	if area != "" {
		parts = append(parts, area)
	}
	if basic.Level != nil && *basic.Level > 0 {
		parts = append(parts, profileLevelPrefix+strconv.Itoa(*basic.Level))
	}
	if basic.Tier != "" {
		parts = append(parts, basic.Tier)
	}
	rankTitle := ""
	if snapshot.Stat.GameRank != nil {
		rankTitle = snapshot.Stat.GameRank.FullRankTitle
	}
	if rankTitle == "" {
		rankTitle = basic.Tier
	}
	rankIcon := ""
	if snapshot.Stat.GameRank != nil {
		rankIcon = snapshot.Stat.GameRank.RankURL
	}
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Width(s.Fill), s.Gap(16), s.Padding(20)},
		Children: func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(20))).Children(func() {
				ui.Box().Style(s.Of(
					s.Width(profileAvatarSize),
					s.Height(profileAvatarSize),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Radius(999),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.SurfaceHover),
					s.Overflow(s.Clip),
				)).Children(func() {
					if basic.IconURL != "" {
						netimage.Image(basic.IconURL, netimage.Options{
							Placeholder: s.Palette.SurfaceHover,
							Fit:         ui.Cover,
							MaxSide:     192,
						}).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
						return
					}
					ui.Text(components.FirstChar(nickname)).Style(s.Of(
						s.FontSize(18),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.TextMuted),
					))
				})
				ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(4))).Children(func() {
					ui.Text(nickname).Style(s.Of(
						s.FontSize(20),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Text),
						s.SingleLine(true),
					))
					if len(parts) > 0 {
						ui.Text(strings.Join(parts, profileJoinGap)).Style(s.Of(
							s.FontSize(14),
							s.TextColor(s.Palette.TextMuted),
							s.SingleLine(true),
						))
					}
					if rankTitle != "" {
						ui.Text(rankTitle).Style(s.Of(
							s.FontSize(14),
							s.FontWeight(s.Medium),
							s.TextColor(app.Tokens.Gold),
							s.SingleLine(true),
						))
					}
				})
				if rankIcon != "" {
					ui.Box().Style(s.Of(
						s.Width(profileRankSize),
						s.Height(profileRankSize),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Radius(16),
						s.Background(s.Palette.Background),
						s.Overflow(s.Clip),
					)).Children(func() {
						netimage.Image(rankIcon, netimage.Options{
							Placeholder: s.Palette.Background,
							Fit:         ui.Contain,
							MaxSide:     168,
						}).Style(s.Of(s.Width(profileRankIconSize), s.Height(profileRankIconSize)))
					})
				}
			})
			if len(basic.Achievements) == 0 {
				return
			}
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(8),
				s.Padding(12, 0, 0, 0),
				s.BorderWidth(s.Pad(1, 0, 0, 0)),
				s.BorderColor(s.Palette.Border),
			)).Children(func() {
				ui.Text(profileAchievement).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.Padding(0, 0, 0, 4),
				))
				for _, achievement := range basic.Achievements {
					name := achievement.Name
					if name == "" {
						name = profileAchievementName
					}
					components.GameIcon(components.IconProps{
						Name:    name,
						Picture: achievement.Icon,
						Size:    profileAchievementSize,
					}).Tooltip(name)
				}
			})
		},
	})
}

func profilePlacementPanel(battles []profileBattle) ui.Element {
	recent := profileRecentBattles(battles)
	if len(recent) == 0 {
		return ui.Text(profilePlacementGone).Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
		))
	}
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(6))).Children(func() {
			for _, battle := range recent {
				item := battle
				tone := profileRankColor(item.Ranking)
				ui.Box().Style(s.Of(
					s.Width(profileTileSize),
					s.Height(profileTileSize),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Radius(10),
					s.BorderWidth(1),
					s.BorderColor(tone.Alpha(0.4)),
					s.Background(tone.Alpha(0.15)),
				)).Label(profileRankLabelText(item.Ranking)).Children(func() {
					ui.Text(strconv.Itoa(item.Ranking)).Style(s.Of(
						s.FontSize(14),
						s.FontWeight(s.Semibold),
						s.TextColor(tone),
					))
				})
			}
		})
		ui.Text(profileDistNote).Style(s.Of(
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func profileHeroPanel(battles []profileBattle, season *data.OfficialSeason) ui.Element {
	usage := profileHeroUsage(battles)
	if len(usage) == 0 {
		return ui.Text(profileNoHeroes).Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
		))
	}
	return ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(12))).Children(func() {
		for _, entry := range usage {
			item := entry
			picture, price := profileHeroMeta(season, item.Name)
			ui.Column().Style(s.Of(s.Width(profileHeroColumn), s.Align(s.Center), s.Gap(4))).Children(func() {
				components.EntityHover(components.EntityHoverProps{
					Season: season,
					Entity: components.EntityRef{
						Kind:    components.EntityHero,
						Name:    item.Name,
						Picture: picture,
						Price:   price,
					},
					Trigger: func() {
						components.HeroPortrait(components.HeroPortraitProps{
							Name:    item.Name,
							Picture: picture,
							Price:   price,
							Size:    profileHeroSize,
						})
					},
				})
				ui.Text(item.Name).Style(s.Of(
					s.Width(s.Fill),
					s.FontSize(12),
					s.TextColor(s.Palette.Text),
					s.TextAlign(s.Center),
					s.SingleLine(true),
				))
				ui.Text(strconv.Itoa(item.Games) + profileHeroGamesTail).Style(s.Of(
					s.FontSize(12),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
				))
			})
		}
	})
}

func profileRatesPanel(top4Rate *float64, firstRate *float64) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
		components.SegmentMeter(components.SegmentMeterProps{
			Label: profileRateTop4,
			Value: top4Rate,
			Tone:  app.Tokens.Chart[0],
		})
		components.SegmentMeter(components.SegmentMeterProps{
			Label: profileRateFirst,
			Value: firstRate,
			Tone:  app.Tokens.Chart[1],
		})
	})
}

func profileBattleList(battles []profileBattle, season *data.OfficialSeason) ui.Element {
	visible := battles
	if len(visible) > profileBattleVisible {
		visible = visible[:profileBattleVisible]
	}
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(0))).Children(func() {
		for _, battle := range visible {
			profileBattleRow(battle, season)
		}
	})
}

func profileBattleRow(battle profileBattle, season *data.OfficialSeason) ui.Element {
	mode := battle.Mode
	if mode == "" {
		mode = profileModeDash
	}
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(8, 0),
		s.BorderWidth(s.Pad(0, 0, 1, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(profileRankBox),
			s.Height(profileRankBox),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(8),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.SurfaceHover),
		)).Children(func() {
			ui.Text(strconv.Itoa(battle.Ranking)).Style(s.Of(
				s.FontSize(12),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			))
		})
		ui.Column().Style(s.Of(s.Width(profileDateWidth), s.NoShrink(true), s.Gap(2))).Children(func() {
			ui.Text(profileBattleDate(battle.StartTime)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
			ui.Text(mode).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
		ui.Row().Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Gap(4),
			s.Overflow(s.Clip),
		)).Children(func() {
			if len(battle.Units) == 0 {
				ui.Text(profileNoUnits).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				))
				return
			}
			for _, unit := range battle.Units[:min(len(battle.Units), profileBattleUnits)] {
				entry := unit
				picture, price := profileHeroMeta(season, entry.Name)
				components.EntityHover(components.EntityHoverProps{
					Season: season,
					Entity: components.EntityRef{
						Kind:    components.EntityHero,
						Name:    entry.Name,
						Picture: picture,
						Price:   price,
					},
					Trigger: func() {
						components.HeroPortrait(components.HeroPortraitProps{
							Name:    entry.Name,
							Picture: picture,
							Price:   price,
							Star:    entry.Star,
							Size:    profileBattleHero,
						})
					},
				})
			}
		})
		ui.Text(components.FormatDelta(battle.LpDelta, 0)).Style(s.Of(
			s.Width(profileDeltaWidth),
			s.NoShrink(true),
			s.TextAlign(s.End),
			s.FontSize(12),
			s.TextColor(profileDeltaTone(battle.LpDelta)),
		))
	})
}
