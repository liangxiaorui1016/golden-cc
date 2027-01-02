package data

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	tftLineupCache    = newOrderCache[LineupResult](tftLineupTTL, 4)
	tftLineupInflight = newInflightGroup[LineupResult]()
)

func tftDecodeBlock(value any) string {
	text := tftDecodeUnicode(jsString(value))
	text = tftBrLineRe.ReplaceAllString(text, "\n")
	text = tftPCloseRe.ReplaceAllString(text, "\n")
	text = tftTagRe.ReplaceAllString(text, " ")
	lines := tftLineSplitRe.Split(text, -1)
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(tftLineSpaceRe.ReplaceAllString(line, " "))
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return strings.Join(out, "\n")
}

func tftLenientParse(raw any) map[string]any {
	if record, ok := raw.(map[string]any); ok {
		return record
	}
	text := strings.TrimSpace(jsString(raw))
	if text == "" {
		return map[string]any{}
	}
	var parsed any
	if err := json.Unmarshal([]byte(text), &parsed); err == nil {
		return tftRecord(parsed)
	}
	escaped := tftControlRe.ReplaceAllStringFunc(text, func(match string) string {
		encoded, err := json.Marshal(match)
		if err != nil || len(encoded) < 2 {
			return match
		}
		return string(encoded[1 : len(encoded)-1])
	})
	if err := json.Unmarshal([]byte(escaped), &parsed); err == nil {
		return tftRecord(parsed)
	}
	return map[string]any{}
}

func tftLineupUnitList(value any) []OfficialLineupUnit {
	rows := tftRecords(value)
	units := make([]OfficialLineupUnit, 0, len(rows))
	for _, item := range rows {
		heroID := strings.TrimSpace(jsString(item["hero_id"]))
		if heroID == "" {
			continue
		}
		unit := OfficialLineupUnit{
			HeroID:      FlexID(heroID),
			ChessType:   jsString(item["chess_type"]),
			EquipmentID: jsString(item["equipment_id"]),
			Location:    jsString(item["location"]),
		}
		if flag, ok := item["is_carry_hero"].(bool); ok {
			unit.IsCarryHero = flag
		}
		if star, ok := tftIntValue(item["numStar"]); ok {
			unit.NumStar = Num(star)
		}
		units = append(units, unit)
	}
	return units
}

func TftLineupDetailOf(raw map[string]any) OfficialLineupDetail {
	hexbuff := tftRecord(raw["hexbuff"])
	replace := tftRecord(raw["carry_hero_equip_replace"])
	primary := tftLineupUnitList(raw["hero_location"])
	levelMap := map[string][]OfficialLineupUnit{}
	for _, pair := range [][2]string{{"6", "hero_location_l6"}, {"8", "hero_location_l8"}, {"9", "hero_location_l9"}} {
		units := tftLineupUnitList(raw[pair[1]])
		if len(units) > 0 {
			levelMap[pair[0]] = units
		}
	}
	if _, ok := levelMap["9"]; !ok && len(primary) > 0 {
		levelMap["9"] = primary
	}
	contacts := tftRecords(raw["contact"])
	contactList := make([]OfficialLineupContact, 0, len(contacts))
	for _, item := range contacts {
		contact := OfficialLineupContact{
			ID:   jsString(item["id"]),
			Name: tftCleanText(item["name"]),
			Type: jsString(item["type"]),
		}
		if num, ok := tftIntValue(item["num"]); ok {
			contact.Num = Num(num)
		}
		contactList = append(contactList, contact)
	}
	replaceRows := tftRecords(raw["hero_replace"])
	heroReplace := make([]OfficialLineupHeroReplace, 0, len(replaceRows))
	for _, item := range replaceRows {
		heroReplace = append(heroReplace, OfficialLineupHeroReplace{
			HeroID:       FlexID(jsString(item["hero_id"])),
			ReplaceHeros: jsString(item["replace_heros"]),
		})
	}
	needLevel, hasNeedLevel := tftIntValue(raw["needLevel"])
	return OfficialLineupDetail{
		LineName:      tftCleanText(raw["line_name"]),
		LineTag:       tftCleanText(raw["line_tag"]),
		LineFeature:   tftCleanText(raw["line_feature"]),
		EarlyInfo:     tftDecodeBlock(raw["early_info"]),
		DTime:         tftDecodeBlock(raw["d_time"]),
		EquipmentInfo: tftDecodeBlock(raw["equipment_info"]),
		LocationInfo:  tftDecodeBlock(raw["location_info"]),
		EnemyInfo:     tftDecodeBlock(raw["enemy_info"]),
		HexInfo:       tftDecodeBlock(raw["hex_info"]),
		Hexbuff: OfficialLineupHexBuff{
			Recomm:  strings.TrimSpace(jsString(hexbuff["recomm"])),
			Replace: strings.TrimSpace(jsString(hexbuff["replace"])),
		},
		EquipmentOrder:    strings.TrimSpace(jsString(raw["equipment_order"])),
		HeroLocation:      primary,
		Y21EarlyHeros:     tftLineupUnitList(raw["y21_early_heros"]),
		Y21MetaphaseHeros: tftLineupUnitList(raw["y21_metaphase_heros"]),
		LevelMap:          levelMap,
		CarryHeroEquipReplace: OfficialLineupCarryReplace{
			Main:   strings.TrimSpace(jsString(replace["main"])),
			Backup: strings.TrimSpace(jsString(replace["backup"])),
		},
		HeroReplace:    heroReplace,
		Contact:        contactList,
		NeedLevel:      tftNum(needLevel, hasNeedLevel),
		EarlyRound:     tftCleanText(raw["early_round"]),
		MetaphaseRound: tftCleanText(raw["metaphase_round"]),
	}
}

func tftRawLike(value any) RawValue {
	if value == nil {
		return RawValue{}
	}
	if text, ok := value.(string); ok {
		if strings.TrimSpace(text) == "" {
			return RawValue{}
		}
		encoded, err := json.Marshal(text)
		if err != nil {
			return RawValue{}
		}
		return RawValue{Raw: string(encoded), Valid: true}
	}
	text := jsString(value)
	if strings.TrimSpace(text) == "" {
		return RawValue{}
	}
	return RawValue{Raw: text, Valid: true}
}

func tftLineupItems(payload any) []OfficialLineup {
	rows := tftRecords(tftRecord(payload)["lineup_list"])
	items := make([]OfficialLineup, 0, len(rows))
	for _, raw := range rows {
		id := strings.TrimSpace(jsString(raw["id"]))
		if id == "" {
			continue
		}
		detail := TftLineupDetailOf(tftLenientParse(raw["detail"]))
		author := tftRecord(raw["lineupauthor_data"])
		name := detail.LineName
		if name == "" {
			name = "阵容 " + id
		}
		lineup := OfficialLineup{
			ID:        FlexID(id),
			Name:      name,
			Author:    tftCleanText(author["name"]),
			RelTime:   jsString(raw["rel_time"]),
			Like:      tftRawLike(raw["like"]),
			ModeType:  jsString(raw["mode_type"]),
			Channel:   jsString(raw["channel"]),
			Quality:   tftCleanText(raw["quality"]),
			ShareCode: detail.ShareCode,
			Detail:    detail,
		}
		items = append(items, lineup)
	}
	return items
}

func tftLoadLineups(ctx context.Context) (LineupResult, error) {
	if hit, ok := tftLineupCache.get("total"); ok {
		return hit, nil
	}
	return tftLineupInflight.do("total", func() (LineupResult, error) {
		var payload any
		if err := FetchJSON(ctx, TftLineupURL, FetchOptions{}, &payload); err != nil {
			return LineupResult{}, err
		}
		value := LineupResult{URL: "", Items: tftLineupItems(payload)}
		tftLineupCache.set("total", value)
		return value, nil
	})
}

func TftOfficialLineups(ctx context.Context) (LineupResult, error) {
	return tftLoadLineups(ctx)
}

func TftOfficialLineup(ctx context.Context, lineupID string) (*OfficialLineup, error) {
	id := strings.TrimSpace(jsString(lineupID))
	if id == "" {
		return nil, nil
	}
	result, err := tftLoadLineups(ctx)
	if err != nil {
		return nil, err
	}
	for i := range result.Items {
		if string(result.Items[i].ID) == id {
			lineup := result.Items[i]
			return &lineup, nil
		}
	}
	return nil, nil
}

func TftNewsSign(timestamp int64) string {
	source := TftNewsSource
	if source == "" {
		source = "zm"
	}
	service := TftNewsServiceID
	if service == "" {
		service = "245"
	}
	sum := md5.Sum([]byte(source + source + service + strconv.FormatInt(timestamp, 10)))
	return hex.EncodeToString(sum[:])
}

func TftNewsList(ctx context.Context, start int, limit int) (OfficialNewsResult, error) {
	if start < 0 {
		start = 0
	}
	size := limit
	if size < 1 {
		size = TftNewsPageSize
	}
	source := TftNewsSource
	if source == "" {
		source = "zm"
	}
	service := TftNewsServiceID
	if service == "" {
		service = "245"
	}
	link := fmt.Sprintf("%s?serviceId=%s&source=%s&tagids=%s&typeids=%s&logic=and&start=%d&limit=%d",
		NewsListURL, service, source, TftNewsTagIDs, tftNewsType, start, size)
	var payload struct {
		Data json.RawMessage `json:"data"`
	}
	if err := FetchJSON(ctx, link, FetchOptions{Headers: map[string]string{
		"Referer": tftReferer,
	}}, &payload); err != nil {
		return OfficialNewsResult{}, err
	}
	var body struct {
		Total json.RawMessage `json:"total"`
		Items json.RawMessage `json:"items"`
	}
	if !isJSONNull(payload.Data) {
		_ = json.Unmarshal(payload.Data, &body)
	}
	result := OfficialNewsResult{Start: start, Limit: size, Items: []OfficialNewsItem{}}
	if !isJSONNull(body.Total) {
		var total float64
		if err := json.Unmarshal(body.Total, &total); err == nil {
			result.Total = &total
		}
	}
	if isJSONArray(body.Items) {
		var rows []map[string]any
		if err := json.Unmarshal(body.Items, &rows); err == nil {
			for _, row := range rows {
				id := strings.TrimSpace(jsString(row["iDocID"]))
				if id == "" {
					continue
				}
				result.Items = append(result.Items, OfficialNewsItem{
					ID:          id,
					Title:       tftCleanText(row["sTitle"]),
					Author:      tftCleanText(row["sAuthor"]),
					Created:     jsString(row["sCreated"]),
					PublishTime: jsString(row["sIdxTime"]),
				})
			}
		}
	}
	return result, nil
}

func TftNewsDetail(ctx context.Context, docID string) (OfficialNewsDetail, error) {
	id := strings.TrimSpace(jsString(docID))
	if id == "" {
		return OfficialNewsDetail{}, tftErrorCode(100, "缺少公告 id")
	}
	timestamp := time.Now().Unix()
	source := TftNewsSource
	if source == "" {
		source = "zm"
	}
	service := TftNewsServiceID
	if service == "" {
		service = "245"
	}
	link := fmt.Sprintf("%s?sign=%s&ibiz=%s&source=%s&subBiz=0&t=%d&id=%s&detailFlag=1",
		NewsDetailURL, TftNewsSign(timestamp), service, source, timestamp, encodeURIComponent(id))
	var payload struct {
		Data json.RawMessage `json:"data"`
	}
	if err := FetchJSON(ctx, link, FetchOptions{Headers: map[string]string{
		"Referer": tftReferer,
		"Origin":  tftOrigin,
	}}, &payload); err != nil {
		return OfficialNewsDetail{}, err
	}
	entry := payload.Data
	if isJSONArray(entry) {
		var items []json.RawMessage
		if err := json.Unmarshal(entry, &items); err == nil && len(items) > 0 {
			entry = items[0]
		} else {
			entry = nil
		}
	}
	if isJSONNull(entry) {
		return OfficialNewsDetail{}, tftErrorf("公告不存在或已下线")
	}
	var record map[string]any
	if err := json.Unmarshal(entry, &record); err != nil {
		return OfficialNewsDetail{}, tftErrorf("公告不存在或已下线")
	}
	html := jsString(record["sContent"])
	text := ""
	if html != "" {
		text = HTMLToText(html)
	} else {
		text = tftDecodeBlock(record["sDesc"])
	}
	return OfficialNewsDetail{
		ID:          id,
		Title:       tftCleanText(record["sTitle"]),
		Author:      tftCleanText(record["sAuthor"]),
		Created:     jsString(record["sCreated"]),
		PublishTime: jsString(record["sIdxTime"]),
		HTML:        html,
		Text:        text,
	}, nil
}
