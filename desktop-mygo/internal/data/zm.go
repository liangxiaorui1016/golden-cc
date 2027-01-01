package data

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ZmOrigin    = "https://mlol.qt.qq.com"
	ZmQrConnect = "https://open.weixin.qq.com/connect/sdk/qrconnect"
	ZmQrPollURL = "https://long.open.weixin.qq.com/connect/l/qrconnect"
)

const (
	zmUserAgent  = "lolapp/12.8.1 (Android)"
	WxAppID      = "wx5a4a8ac0fd48303a"
	zmAnonCookie = "clientType=9; openid=null; access_token=null"
	SessionKey   = "golden-cc.session.v1"
	BindingKey   = "golden-cc.binding.v1"
)

type ZmErrorCode string

const (
	ZmErrorCodeNetwork    ZmErrorCode = "network"
	ZmErrorCodeExpired    ZmErrorCode = "expired"
	ZmErrorCodeLimited    ZmErrorCode = "limited"
	ZmErrorCodeRestricted ZmErrorCode = "restricted"
	ZmErrorCodeUnknown    ZmErrorCode = "unknown"
)

type ZmError struct {
	Code    ZmErrorCode
	Message string
}

func (e *ZmError) Error() string {
	return e.Message
}

func zmError(code ZmErrorCode, message string) *ZmError {
	return &ZmError{Code: code, Message: message}
}

func ZmErrorCodeOf(err error) ZmErrorCode {
	var target *ZmError
	if errors.As(err, &target) {
		return target.Code
	}
	return ZmErrorCodeUnknown
}

type ZmSession struct {
	Channel        string `json:"channel"`
	AppID          string `json:"appid"`
	AccountType    string `json:"acctype"`
	AccountTypeNum int    `json:"account_type"`
	OpenID         string `json:"openid"`
	AccessToken    string `json:"access_token"`
	Ct             string `json:"ct"`
	Wt             string `json:"wt"`
	Uin            string `json:"uin"`
	UserID         string `json:"user_id"`
	RefreshCtSpan  int    `json:"refresh_ct_span"`
	RefreshWtSpan  int    `json:"refresh_wt_span"`
	RefreshAtSpan  int    `json:"refresh_at_span"`
	LoggedInAt     string `json:"logged_in_at"`
	CtAt           int64  `json:"ct_at"`
	WtAt           int64  `json:"wt_at"`
	AtAt           int64  `json:"at_at"`
}

type ZmCard struct {
	GameNickName string `json:"gameNickName,omitempty"`
	AreaName     string `json:"areaName,omitempty"`
	AreaID       *int   `json:"areaId,omitempty"`
	Level        *int   `json:"level,omitempty"`
	Intent       string `json:"intent,omitempty"`
	FullRankText string `json:"fullRankTitle,omitempty"`
	RankURL      string `json:"rankUrl,omitempty"`
	GameID       string `json:"gameId,omitempty"`
	GameName     string `json:"gameName,omitempty"`
	GameIconURL  string `json:"gameIconUrl,omitempty"`
}

type ZmBinding struct {
	UserID       string `json:"userId"`
	AppID        string `json:"appId,omitempty"`
	Scene        string `json:"scene"`
	GameNickName string `json:"gameNickName"`
	AreaName     string `json:"areaName"`
	AreaID       *int   `json:"areaId,omitempty"`
	GameID       string `json:"gameId,omitempty"`
}

type ZmUser struct {
	UserID     string `json:"userId"`
	UserName   string `json:"userName,omitempty"`
	UserAppNum string `json:"userAppNum,omitempty"`
	UserDesc   string `json:"userDesc,omitempty"`
	UserIcon   string `json:"userIcon,omitempty"`
}

type ZmUserList struct {
	UserList []ZmUser `json:"userList"`
}

type ZmAchievement struct {
	Icon        string `json:"icon,omitempty"`
	Name        string `json:"name,omitempty"`
	QualityIcon string `json:"quality_icon,omitempty"`
	ID          string `json:"id,omitempty"`
}

type ZmBasic struct {
	NickName     string          `json:"nickname,omitempty"`
	AreaName     string          `json:"area_name,omitempty"`
	AreaID       *int            `json:"area_id,omitempty"`
	IconURL      string          `json:"icon_url,omitempty"`
	Level        *int            `json:"level,omitempty"`
	Tier         string          `json:"tier,omitempty"`
	Achievements []ZmAchievement `json:"achievements,omitempty"`
}

type ZmGameRank struct {
	FullRankTitle string `json:"full_rank_title,omitempty"`
	RankURL       string `json:"rank_url,omitempty"`
	TierRankText  string `json:"tier_rank_text,omitempty"`
}

type ZmBadge struct {
	BadgeID     *int   `json:"badge_id,omitempty"`
	Count       *int   `json:"count,omitempty"`
	Desc        string `json:"desc,omitempty"`
	HasAcquired *bool  `json:"has_acquired,omitempty"`
	Name        string `json:"name,omitempty"`
}

type ZmStatList struct {
	Top1        *float64 `json:"top1,omitempty"`
	Top4        *float64 `json:"top4,omitempty"`
	TopFourRate *float64 `json:"top_four_rate,omitempty"`
	Total       *float64 `json:"total,omitempty"`
	WinRate     *float64 `json:"win_rate,omitempty"`
}

type ZmStatEntry struct {
	StatList  *ZmStatList `json:"stat_list,omitempty"`
	GameRank  *ZmGameRank `json:"game_rank,omitempty"`
	BadgeList []ZmBadge   `json:"badge_list,omitempty"`
}

type ZmPiece struct {
	HeroName    string `json:"hero_name,omitempty"`
	StarNum     *int   `json:"star_num,omitempty"`
	FullPicture string `json:"full_picture,omitempty"`
	Picture     string `json:"picture,omitempty"`
}

type ZmSpecificBattle struct {
	Ranking   json.RawMessage `json:"ranking,omitempty"`
	LpDelta   json.RawMessage `json:"lp_delta,omitempty"`
	PieceList []ZmPiece       `json:"piece_list,omitempty"`
}

type ZmRawBattle struct {
	BattleID       FlexID            `json:"battle_id,omitempty"`
	SetName        string            `json:"set_name,omitempty"`
	MatchTypeName  string            `json:"game_match_type_name,omitempty"`
	EndTime        *float64          `json:"end_time,omitempty"`
	SpecificBattle *ZmSpecificBattle `json:"specific_user_battle,omitempty"`
}

type ZmBattlePage struct {
	BattleList   []ZmRawBattle   `json:"battle_list,omitempty"`
	NextBaton    string          `json:"next_baton,omitempty"`
	IsHideBattle json.RawMessage `json:"is_hide_battle,omitempty"`
}

type zmEnvelope struct {
	Result  any             `json:"result"`
	Data    json.RawMessage `json:"data"`
	Msg     any             `json:"msg"`
	ErrMsg  any             `json:"err_msg"`
	ErrMsg2 any             `json:"errMsg"`
}

func (e zmEnvelope) resultNumber() (float64, bool) {
	switch typed := e.Result.(type) {
	case float64:
		return typed, true
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func parseLooseObject(text string) ([]byte, bool) {
	isObject := func() bool {
		var probe any
		if err := json.Unmarshal([]byte(text), &probe); err != nil {
			return false
		}
		_, ok := probe.(map[string]any)
		return ok
	}
	if isObject() {
		return []byte(text), true
	}
	split := strings.Index(text, "}{")
	if split > 0 {
		head := text[:split+1]
		var probe any
		if err := json.Unmarshal([]byte(head), &probe); err == nil {
			if _, ok := probe.(map[string]any); ok {
				return []byte(head), true
			}
		}
	}
	return nil, false
}

type zmResponse struct {
	OK     bool
	Status int
	Text   string
}

func zmSend(ctx context.Context, link string, options FetchOptions, networkMessage string) (zmResponse, error) {
	text, err := FetchText(ctx, link, options)
	if err == nil {
		return zmResponse{OK: true, Status: 200, Text: text}, nil
	}
	var statusErr *HTTPStatusError
	if errors.As(err, &statusErr) {
		return zmResponse{OK: false, Status: statusErr.Status}, nil
	}
	if networkMessage == "" {
		networkMessage = "请检查网络连接后重试。"
	}
	return zmResponse{}, zmError(ZmErrorCodeNetwork, networkMessage)
}

func zmTruthy(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return false
	}
	var value any
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return false
	}
	return zmTruthyValue(value)
}

func zmTruthyValue(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case bool:
		return typed
	case float64:
		return typed != 0
	case string:
		return typed != ""
	default:
		return true
	}
}

func failFrom(env zmEnvelope) error {
	if result, ok := env.resultNumber(); ok {
		if result == 1001 {
			return zmError(ZmErrorCodeExpired, "登录已失效，请重新扫码登录。")
		}
		if result == 100 {
			return zmError(ZmErrorCodeRestricted, "该账号的近期战绩未公开。")
		}
	}
	message := ""
	for _, candidate := range []any{env.ErrMsg, env.ErrMsg2, env.Msg} {
		if candidate != nil {
			message = textOf(candidate)
			break
		}
	}
	if strings.Contains(strings.ToLower(message), "search limit") {
		return zmError(ZmErrorCodeLimited, "搜索太频繁，请稍后再试。")
	}
	return zmError(ZmErrorCodeUnknown, "请求失败，请稍后重试。")
}

func requireData(env zmEnvelope) (json.RawMessage, error) {
	if result, ok := env.resultNumber(); ok && result == 0 && zmTruthy(env.Data) {
		return env.Data, nil
	}
	return nil, failFrom(env)
}

func zmPost(ctx context.Context, route string, body any, cookie string) (zmEnvelope, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return zmEnvelope{}, zmError(ZmErrorCodeUnknown, "请求失败，请稍后重试。")
	}
	headers := map[string]string{
		"content-type": "application/json",
		"user-agent":   zmUserAgent,
	}
	if cookie != "" {
		headers["cookie"] = cookie
	}
	result, err := zmSend(ctx, ZmOrigin+route, FetchOptions{Method: "POST", Headers: headers, Body: string(payload)}, "请检查网络连接后重试。")
	if err != nil {
		return zmEnvelope{}, err
	}
	if !result.OK {
		if result.Status >= 500 {
			return zmEnvelope{}, zmError(ZmErrorCodeNetwork, "服务暂时不可用，请稍后重试。")
		}
		return zmEnvelope{}, zmError(ZmErrorCodeUnknown, "请求失败，请稍后重试。")
	}
	cleaned, ok := parseLooseObject(result.Text)
	if !ok {
		return zmEnvelope{}, zmError(ZmErrorCodeUnknown, "响应格式异常，请稍后重试。")
	}
	var env zmEnvelope
	if err := json.Unmarshal(cleaned, &env); err != nil {
		return zmEnvelope{}, zmError(ZmErrorCodeUnknown, "响应格式异常，请稍后重试。")
	}
	return env, nil
}

func SessionCookie(session ZmSession) string {
	appID := session.AppID
	if appID == "" {
		appID = WxAppID
	}
	accessToken := session.AccessToken
	if accessToken == "" {
		accessToken = session.Wt
	}
	accountType := session.AccountTypeNum
	if accountType == 0 {
		accountType = 5
	}
	pairs := [][2]string{
		{"clientType", "9"},
		{"appid", appID},
		{"acctype", "wx"},
		{"openid", session.OpenID},
		{"access_token", accessToken},
		{"userId", session.UserID},
		{"accountType", strconv.Itoa(accountType)},
		{"tid", session.Wt},
	}
	parts := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		parts = append(parts, pair[0]+"="+pair[1])
	}
	return strings.Join(parts, "; ") + ";"
}

func wxQrSignature(appID string, nonce string, ticket string, timestamp string) string {
	sum := sha1.Sum([]byte("appid=" + appID + "&noncestr=" + nonce + "&sdk_ticket=" + ticket + "&timestamp=" + timestamp))
	return hex.EncodeToString(sum[:])
}

func buildQuery(base string, params []param) string {
	parts := make([]string, 0, len(params))
	for _, item := range params {
		parts = append(parts, encodeURIComponent(item.Key)+"="+encodeURIComponent(item.Value))
	}
	return base + "?" + strings.Join(parts, "&")
}

type WxQr struct {
	UUID    string
	Image   string
	AppName string
}

func RequestWxQr(ctx context.Context) (WxQr, error) {
	env, err := zmPost(ctx, "/go/auth/get_sdk_ticket", map[string]any{
		"clienttype":    9,
		"config_params": map[string]any{"client_dev_name": "Mac", "lang_type": 0},
	}, zmAnonCookie)
	if err != nil {
		return WxQr{}, err
	}
	data, err := requireData(env)
	if err != nil {
		return WxQr{}, err
	}
	var ticketPayload struct {
		Ticket string `json:"ticket"`
	}
	_ = json.Unmarshal(data, &ticketPayload)
	ticket := ticketPayload.Ticket
	if ticket == "" {
		return WxQr{}, zmError(ZmErrorCodeUnknown, "获取二维码失败，请稍后重试。")
	}
	nonceBytes := make([]byte, 8)
	if _, err := rand.Read(nonceBytes); err != nil {
		return WxQr{}, zmError(ZmErrorCodeUnknown, "获取二维码失败，请稍后重试。")
	}
	nonce := hex.EncodeToString(nonceBytes)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := wxQrSignature(WxAppID, nonce, ticket, timestamp)
	link := buildQuery(ZmQrConnect, []param{
		{Key: "appid", Value: WxAppID},
		{Key: "noncestr", Value: nonce},
		{Key: "timestamp", Value: timestamp},
		{Key: "scope", Value: "snsapi_userinfo"},
		{Key: "signature", Value: signature},
	})
	result, err := zmSend(ctx, link, FetchOptions{Headers: map[string]string{"user-agent": zmUserAgent}}, "")
	if err != nil {
		return WxQr{}, err
	}
	if !result.OK {
		return WxQr{}, zmError(ZmErrorCodeUnknown, "获取二维码失败，请稍后重试。")
	}
	var payload struct {
		Errcode *float64 `json:"errcode"`
		UUID    string   `json:"uuid"`
		AppName string   `json:"appname"`
		QRCode  struct {
			QRCodeBase64 string `json:"qrcodebase64"`
		} `json:"qrcode"`
	}
	cleaned, ok := parseLooseObject(result.Text)
	if ok {
		_ = json.Unmarshal(cleaned, &payload)
	}
	if payload.Errcode == nil || *payload.Errcode != 0 || payload.UUID == "" || payload.QRCode.QRCodeBase64 == "" {
		return WxQr{}, zmError(ZmErrorCodeUnknown, "获取二维码失败，请稍后重试。")
	}
	return WxQr{
		UUID:    payload.UUID,
		Image:   "data:image/jpeg;base64," + payload.QRCode.QRCodeBase64,
		AppName: payload.AppName,
	}, nil
}

type WxQrPoll struct {
	Errcode *int
	Code    string
}

var (
	wxErrCodeQuotedRe = regexp.MustCompile(`"wx_errcode"\s*:\s*(\d+)`)
	wxErrCodePlainRe  = regexp.MustCompile(`wx_errcode=(\d+)`)
	wxCodeQuotedRe    = regexp.MustCompile(`"wx_code"\s*:\s*"([^"]*)"`)
	wxCodePlainRe     = regexp.MustCompile(`wx_code=['"]([^'"]*)['"]`)
)

func PollWxQr(ctx context.Context, uuid string, last *int) WxQrPoll {
	params := []param{
		{Key: "f", Value: "json"},
		{Key: "uuid", Value: uuid},
	}
	if last != nil {
		params = append(params, param{Key: "last", Value: strconv.Itoa(*last)})
	}
	params = append(params, param{Key: "_", Value: strconv.FormatInt(nowMs(), 10)})
	text, err := FetchText(ctx, buildQuery(ZmQrPollURL, params), FetchOptions{Headers: map[string]string{"user-agent": zmUserAgent}})
	if err != nil {
		return WxQrPoll{Code: ""}
	}
	match := wxErrCodeQuotedRe.FindStringSubmatch(text)
	if match == nil {
		match = wxErrCodePlainRe.FindStringSubmatch(text)
	}
	out := WxQrPoll{}
	if match != nil {
		if parsed, err := strconv.Atoi(match[1]); err == nil {
			out.Errcode = &parsed
		}
	}
	codeMatch := wxCodeQuotedRe.FindStringSubmatch(text)
	if codeMatch == nil {
		codeMatch = wxCodePlainRe.FindStringSubmatch(text)
	}
	if codeMatch != nil {
		out.Code = codeMatch[1]
	}
	return out
}

func pickValue(sources []map[string]any, keys ...string) string {
	for _, source := range sources {
		for _, key := range keys {
			value, ok := source[key]
			if !ok || value == nil {
				continue
			}
			text := textOf(value)
			if text != "" && text != "*" {
				return text
			}
		}
	}
	return ""
}

func utfTime(ms int64) string {
	return time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05.000Z")
}

func ExchangeWxCode(ctx context.Context, code string) (ZmSession, error) {
	env, err := zmPost(ctx, "/go/auth/login_by_wechat", map[string]any{
		"clienttype":    9,
		"mappid":        10011,
		"config_params": map[string]any{"client_dev_name": "Mac", "lang_type": 0},
		"login_info": map[string]any{
			"appid":            WxAppID,
			"check_third_type": 1,
			"code":             code,
			"wx_info_type":     1,
		},
	}, zmAnonCookie)
	if err != nil {
		return ZmSession{}, err
	}
	data := map[string]any{}
	if !isJSONNull(env.Data) {
		_ = json.Unmarshal(env.Data, &data)
	}
	info := data
	if raw, ok := data["login_info"]; ok && raw != nil {
		if typed, ok := raw.(map[string]any); ok {
			info = typed
		}
	}
	result, _ := env.resultNumber()
	if result != 0 || !zmTruthyValue(info["ct"]) || !zmTruthyValue(info["user_id"]) {
		return ZmSession{}, zmError(ZmErrorCodeUnknown, "登录失败，请重新扫码。")
	}
	sources := []map[string]any{info, data}
	openID := pickValue(sources, "third_openid", "openid", "open_id", "third_userid")
	var tokens []string
	seen := map[string]bool{}
	for _, candidate := range []string{
		pickValue(sources, "access_token", "accessToken", "token"),
		pickValue(sources, "wt", "wtoken"),
		pickValue(sources, "sk"),
	} {
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		tokens = append(tokens, candidate)
	}
	now := nowMs()
	accessToken := ""
	if len(tokens) > 0 {
		accessToken = tokens[0]
	}
	uin := ""
	if zmTruthyValue(info["uin"]) {
		uin = textOf(info["uin"])
	}
	ctSpan := jsNumber(info["refresh_ct_span"])
	wtSpan := jsNumber(info["refresh_wt_span"])
	base := ZmSession{
		Channel:        "wx",
		AppID:          WxAppID,
		AccountType:    "wx",
		AccountTypeNum: 5,
		OpenID:         openID,
		AccessToken:    accessToken,
		Ct:             textOf(info["ct"]),
		Wt:             textOf(info["wt"]),
		Uin:            uin,
		UserID:         textOf(info["user_id"]),
		RefreshCtSpan:  int(ctSpan),
		RefreshWtSpan:  int(wtSpan),
		RefreshAtSpan:  3600,
		LoggedInAt:     utfTime(now),
		CtAt:           now,
		WtAt:           now,
		AtAt:           now,
	}
	candidates := tokens
	if len(candidates) == 0 {
		candidates = []string{""}
	}
	for _, accountType := range []int{5, 2} {
		for _, token := range candidates {
			candidate := base
			candidate.AccountTypeNum = accountType
			candidate.AccessToken = token
			check, err := zmPost(ctx, "/go/auth/get_web_ticket", map[string]any{
				"config_params": map[string]any{"lang_type": 0},
				"ct":            candidate.Ct,
				"user_id":       candidate.UserID,
			}, SessionCookie(candidate))
			if err != nil {
				continue
			}
			checkResult, _ := check.resultNumber()
			if checkResult != 0 {
				continue
			}
			var ticketData struct {
				Wt            json.RawMessage `json:"wt"`
				RefreshWtSpan json.RawMessage `json:"refresh_wt_span"`
			}
			if isJSONNull(check.Data) {
				continue
			}
			if err := json.Unmarshal(check.Data, &ticketData); err != nil {
				continue
			}
			if !zmTruthy(ticketData.Wt) {
				continue
			}
			candidate.Wt = textOf(zmRawValue(ticketData.Wt))
			if span := jsNumber(zmRawValue(ticketData.RefreshWtSpan)); span != 0 {
				candidate.RefreshWtSpan = int(span)
			}
			return candidate, nil
		}
	}
	return ZmSession{}, zmError(ZmErrorCodeUnknown, "登录校验失败，请重新扫码。")
}

func zmRawValue(raw json.RawMessage) any {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil
	}
	var value any
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return nil
	}
	return value
}

func sessionBaseTime(session ZmSession) int64 {
	if session.LoggedInAt == "" {
		return 0
	}
	parsed, err := time.Parse(time.RFC3339, session.LoggedInAt)
	if err != nil {
		if millis, err := strconv.ParseInt(session.LoggedInAt, 10, 64); err == nil {
			return millis
		}
		return 0
	}
	return parsed.UnixMilli()
}

func sessionDue(at int64, span int, base int64, now int64) bool {
	if span <= 0 {
		return false
	}
	start := at
	if start == 0 {
		start = base
	}
	return now >= start+int64(span)*800
}

func RefreshSession(ctx context.Context, session ZmSession) (ZmSession, error) {
	next := session
	base := sessionBaseTime(next)
	now := nowMs()
	changed := false
	if sessionDue(next.CtAt, next.RefreshCtSpan, base, now) {
		env, err := zmPost(ctx, "/go/auth/refresh_client_ticket", map[string]any{
			"config_params":     map[string]any{"lang_type": 0},
			"ct":                next.Ct,
			"user_id":           next.UserID,
			"local_is_new_user": 0,
		}, SessionCookie(next))
		if err != nil {
			return ZmSession{}, err
		}
		info, err := sessionTicketInfo(env)
		if err != nil {
			return ZmSession{}, err
		}
		result, _ := env.resultNumber()
		if result != 0 || !zmTruthyValue(info["ct"]) {
			return ZmSession{}, zmError(ZmErrorCodeExpired, "登录已失效，请重新扫码登录。")
		}
		next.Ct = textOf(info["ct"])
		next.CtAt = now
		if span := jsNumber(info["refresh_ct_span"]); span != 0 {
			next.RefreshCtSpan = int(span)
		}
		if zmTruthyValue(info["wt"]) {
			next.Wt = textOf(info["wt"])
			next.WtAt = now
		}
		changed = true
	}
	if sessionDue(next.WtAt, next.RefreshWtSpan, base, now) {
		env, err := zmPost(ctx, "/go/auth/get_web_ticket", map[string]any{
			"config_params": map[string]any{"lang_type": 0},
			"ct":            next.Ct,
			"user_id":       next.UserID,
		}, SessionCookie(next))
		if err != nil {
			return ZmSession{}, err
		}
		info, err := sessionTicketInfo(env)
		if err != nil {
			return ZmSession{}, err
		}
		result, _ := env.resultNumber()
		if result != 0 || !zmTruthyValue(info["wt"]) {
			return ZmSession{}, zmError(ZmErrorCodeExpired, "登录已失效，请重新扫码登录。")
		}
		next.Wt = textOf(info["wt"])
		next.WtAt = now
		if span := jsNumber(info["refresh_wt_span"]); span != 0 {
			next.RefreshWtSpan = int(span)
		}
		changed = true
	}
	atSpan := next.RefreshAtSpan
	if atSpan == 0 {
		atSpan = 3600
	}
	if next.OpenID != "" && sessionDue(next.AtAt, atSpan, base, now) {
		env, err := zmPost(ctx, "/go/auth/refresh_third_token", map[string]any{
			"type":   "wx",
			"uuid":   next.UserID,
			"openid": next.OpenID,
		}, SessionCookie(next))
		if err == nil {
			result, _ := env.resultNumber()
			var tokenData struct {
				AccessToken  json.RawMessage `json:"access_token"`
				TimeInterval json.RawMessage `json:"time_interval"`
			}
			if !isJSONNull(env.Data) && json.Unmarshal(env.Data, &tokenData) == nil {
				if result == 0 && zmTruthy(tokenData.AccessToken) {
					next.AccessToken = textOf(zmRawValue(tokenData.AccessToken))
					next.AtAt = now
					if interval := jsNumber(zmRawValue(tokenData.TimeInterval)); interval != 0 {
						next.RefreshAtSpan = int(interval)
					} else if next.RefreshAtSpan == 0 {
						next.RefreshAtSpan = 3600
					}
					changed = true
				}
			}
		}
	}
	if !changed {
		return session, nil
	}
	return next, nil
}

func sessionTicketInfo(env zmEnvelope) (map[string]any, error) {
	data := map[string]any{}
	if !isJSONNull(env.Data) {
		_ = json.Unmarshal(env.Data, &data)
	}
	if raw, ok := data["ct_info"]; ok && raw != nil {
		if typed, ok := raw.(map[string]any); ok {
			return typed, nil
		}
	}
	return data, nil
}

func LoadStoredSession() *ZmSession {
	raw := storageGet(SessionKey)
	if raw == "" {
		return nil
	}
	var parsed ZmSession
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil
	}
	if parsed.Ct == "" || parsed.UserID == "" {
		return nil
	}
	return &parsed
}

func SaveStoredSession(session ZmSession) error {
	payload, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return currentStorage().Set(SessionKey, string(payload))
}

func ClearStoredSession() {
	storageDelete(SessionKey)
}

func LoadStoredBinding() *ZmBinding {
	raw := storageGet(BindingKey)
	if raw == "" {
		return nil
	}
	var parsed ZmBinding
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil
	}
	if parsed.Scene == "" || parsed.UserID == "" {
		return nil
	}
	return &parsed
}

func SaveStoredBinding(binding ZmBinding) error {
	payload, err := json.Marshal(binding)
	if err != nil {
		return err
	}
	return currentStorage().Set(BindingKey, string(payload))
}

func ClearStoredBinding() {
	storageDelete(BindingKey)
}

var sceneQueryRe = regexp.MustCompile(`[?&]scene=([^&#]+)`)

func SceneFromIntent(intent string) string {
	if intent == "" {
		return ""
	}
	if parsed, err := url.Parse(intent); err == nil {
		if scene := parsed.Query().Get("scene"); scene != "" {
			return scene
		}
	}
	match := sceneQueryRe.FindStringSubmatch(intent)
	if match == nil {
		return ""
	}
	if decoded, err := url.PathUnescape(match[1]); err == nil {
		return decoded
	}
	return match[1]
}

func BindingFromCard(card *ZmCard, userID string, appID string) *ZmBinding {
	if card == nil {
		return nil
	}
	scene := SceneFromIntent(card.Intent)
	if scene == "" {
		return nil
	}
	return &ZmBinding{
		UserID:       userID,
		AppID:        appID,
		Scene:        scene,
		GameNickName: card.GameNickName,
		AreaName:     card.AreaName,
		AreaID:       card.AreaID,
		GameID:       card.GameID,
	}
}

func SearchZmUsers(ctx context.Context, cookie string, keyword string, gameID string) ([]ZmUser, error) {
	params := []param{
		{Key: "keyWord", Value: keyword},
		{Key: "searchType", Value: "1"},
		{Key: "page", Value: "0"},
		{Key: "pageSize", Value: "10"},
	}
	if gameID != "" {
		params = append(params, param{Key: "gameId", Value: gameID})
	}
	link := buildQuery(ZmOrigin+"/go/customize_search/search_type_keyword", params)
	result, err := zmSend(ctx, link, FetchOptions{Headers: map[string]string{
		"cookie":            cookie,
		"user-agent":        zmUserAgent,
		"if-modified-since": time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"),
		"accept":            "application/json",
		"content-type":      "application/text",
	}}, "请检查网络连接后重试。")
	if err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, zmError(ZmErrorCodeUnknown, "搜索失败，请稍后重试。")
	}
	cleaned, ok := parseLooseObject(result.Text)
	if !ok {
		return nil, zmError(ZmErrorCodeUnknown, "响应格式异常，请稍后重试。")
	}
	var env zmEnvelope
	if err := json.Unmarshal(cleaned, &env); err != nil {
		return nil, zmError(ZmErrorCodeUnknown, "响应格式异常，请稍后重试。")
	}
	data, err := requireData(env)
	if err != nil {
		return nil, err
	}
	var payload ZmUserList
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	if payload.UserList == nil {
		return []ZmUser{}, nil
	}
	return payload.UserList, nil
}

func ZmGetCard(ctx context.Context, cookie string, userID string) (*ZmCard, error) {
	env, err := zmPost(ctx, "/go/mine/card/get_list", map[string]any{
		"gameToken": "$GAME_TOKEN$",
		"scene":     "",
		"uuid":      userID,
	}, cookie)
	if err != nil {
		return nil, err
	}
	data, err := requireData(env)
	if err != nil {
		return nil, err
	}
	var payload struct {
		JgCard *ZmCard `json:"jgCard"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	return payload.JgCard, nil
}

func ZmBasicInfo(ctx context.Context, cookie string, scene string) (ZmBasic, error) {
	env, err := zmPost(ctx, "/go/jgame/get_basic_info", map[string]any{"scene": scene}, cookie)
	if err != nil {
		return ZmBasic{}, err
	}
	data, err := requireData(env)
	if err != nil {
		return ZmBasic{}, err
	}
	var payload ZmBasic
	if err := json.Unmarshal(data, &payload); err != nil {
		return ZmBasic{}, err
	}
	return payload, nil
}

func ZmBattleStat(ctx context.Context, cookie string, scene string) (ZmStatEntry, error) {
	env, err := zmPost(ctx, "/go/jgame/get_battle_stat_entry", map[string]any{"scene": scene}, cookie)
	if err != nil {
		return ZmStatEntry{}, err
	}
	data, err := requireData(env)
	if err != nil {
		return ZmStatEntry{}, err
	}
	var payload ZmStatEntry
	if err := json.Unmarshal(data, &payload); err != nil {
		return ZmStatEntry{}, err
	}
	return payload, nil
}

func ZmBattleList(ctx context.Context, cookie string, scene string, baton string) (ZmBattlePage, error) {
	body := map[string]any{"scene": scene, "filter": "all"}
	if baton != "" {
		body["baton"] = baton
	}
	env, err := zmPost(ctx, "/go/jgame/get_battle_list", body, cookie)
	if err != nil {
		return ZmBattlePage{}, err
	}
	data, err := requireData(env)
	if err != nil {
		return ZmBattlePage{}, err
	}
	var payload ZmBattlePage
	if err := json.Unmarshal(data, &payload); err != nil {
		return ZmBattlePage{}, err
	}
	return payload, nil
}
