package data

import (
	"context"
	"os"
	"testing"
	"time"
)

func liveContext(t *testing.T, seconds int) context.Context {
	t.Helper()
	if os.Getenv("JCC_LIVE") != "1" {
		t.Skip("设置 JCC_LIVE=1 才访问真实接口")
	}
	SetStorage(newTestKV())
	ResetOfficialSeasonCache()
	t.Cleanup(ResetOfficialSeasonCache)
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestLiveOfficialSeason(t *testing.T) {
	ctx := liveContext(t, 90)
	season, err := LoadOfficialSeason(ctx, true)
	if err != nil {
		t.Fatalf("拉官方赛季失败：%v", err)
	}
	t.Logf("赛季 mode=%s season=%s channel=%s officialVersion=%s seasonName=%q seasonStartAt=%q oldSeasonNames=%d heroes=%d equips=%d traits=%d hexes=%d",
		season.Mode, season.Season, season.Channel, season.OfficialVersion, season.SeasonName,
		season.SeasonStartAt, len(season.OldSeasonNames), len(season.Heroes), len(season.Equips), len(season.Traits), len(season.Hexes))
	if len(season.Heroes) == 0 || len(season.Equips) == 0 || len(season.Traits) == 0 || len(season.Hexes) == 0 {
		t.Fatalf("官方赛季资料有空表：%+v", season)
	}
	heroKey := sortedKeys(season.Heroes)[0]
	hero := season.Heroes[heroKey]
	t.Logf("首个英雄 id=%q name=%q price=%v picture=%q icon=%q skillDesc 长度=%d",
		hero.ID(), hero.Name(), hero.Num("price"), hero.Str("picture"), hero.Str("icon"), len([]rune(hero.Text("skillDesc"))))
	if season.HeroPictureByOfficialID(hero.ID()) == "" {
		t.Fatalf("官方英雄头像缺失：%q", hero.ID())
	}
	equipKey := sortedKeys(season.Equips)[0]
	equip := season.Equips[equipKey]
	t.Logf("首件装备 id=%q name=%q picture=%q type=%q",
		equip.ID(), equip.Name(), equip.Str("picture"), equip.Str("type"))
	if season.EquipPicture(equip.ID()) == "" {
		t.Fatalf("官方装备图缺失：%q", equip.ID())
	}
	traitKey := sortedKeys(season.Traits)[0]
	trait := season.Traits[traitKey]
	t.Logf("首个羁绊 id=%q name=%q picture=%q checkId=%q level=%v",
		trait.ID(), trait.Name(), trait.Str("picture"), trait.Str("checkId"), trait.Num("level"))
	hexKey := sortedKeys(season.Hexes)[0]
	hex := season.Hexes[hexKey]
	t.Logf("首个海克斯 id=%q name=%q icon=%q level=%v",
		hex.ID(), hex.Name(), hex.Str("icon"), textOf(hex.Value("level")))
	snapshot := SerializeOfficialSeasonSnapshot(season, nowMs())
	if snapshot == "" || ParseOfficialSeasonSnapshot(snapshot, nowMs(), SeasonStorageTTLMs) == nil {
		t.Fatalf("赛季快照无法往返：%d 字节", len(snapshot))
	}
	t.Logf("赛季精简快照=%d 字节 图集条数=%d", len(snapshot), len(SeasonArtworkURLs(season)))

	lineups, err := LoadOfficialLineups(ctx)
	if err != nil {
		t.Fatalf("拉官方阵容失败：%v", err)
	}
	if len(lineups.Items) == 0 {
		t.Fatalf("官方阵容为空")
	}
	first := lineups.Items[0]
	units := mainUnitsOf(first)
	t.Logf("官方阵容 time=%q url=%q 条数=%d 首条 id=%q name=%q author=%q shareCode=%q 主战单位=%d",
		lineups.Time, lineups.URL, len(lineups.Items), first.ID, first.Name, first.Author, first.ShareCode, len(units))
	if len(units) == 0 {
		t.Fatalf("首条官方阵容没有主战单位")
	}
	t.Logf("首条阵容单位样例 hero_id=%q equipment_id=%q location=%q hexbuff.recomm=%q",
		units[0].HeroID, units[0].EquipmentID, units[0].Location, first.Detail.Hexbuff.Recomm)
}

func TestLiveOfficialNews(t *testing.T) {
	ctx := liveContext(t, 60)
	news, err := FetchOfficialNews(ctx, 0, 5)
	if err != nil {
		t.Fatalf("拉公告列表失败：%v", err)
	}
	if len(news.Items) == 0 {
		t.Fatalf("公告列表为空")
	}
	total := -1.0
	if news.Total != nil {
		total = *news.Total
	}
	t.Logf("公告列表 total=%v start=%d limit=%d 条数=%d 首条 id=%q title=%q author=%q publishTime=%q",
		total, news.Start, news.Limit, len(news.Items), news.Items[0].ID, news.Items[0].Title, news.Items[0].Author, news.Items[0].PublishTime)
	target := news.Items[0]
	if target.Author == "" {
		for _, item := range news.Items {
			if item.PublishTime != "" {
				target = item
				break
			}
		}
	}
	detail, err := FetchOfficialNewsDetail(ctx, target.ID)
	if err != nil {
		t.Fatalf("拉公告正文失败：%v", err)
	}
	t.Logf("公告正文 id=%s title=%q html=%d 字节 text=%d 字 摘要=%q",
		detail.ID, detail.Title, len(detail.HTML), len([]rune(detail.Text)), ShortenText(detail.Text, 40))
	if detail.Title == "" || detail.Text == "" {
		t.Fatalf("公告正文解析为空：%+v", detail)
	}
	if ok := NewsSign(1700000000); ok != "3e06467dbc0740a71310fa0b57c7ea16" {
		t.Fatalf("公告签名与本地固定值不一致：%s", ok)
	}
}

func TestLiveVersionChanges(t *testing.T) {
	ctx := liveContext(t, 120)
	result, err := LoadVersionChanges(ctx)
	if err != nil {
		t.Fatalf("拉版本变动失败：%v", err)
	}
	t.Logf("版本变动 %s → %s 条目=%d 提示=%d 公告=%v",
		result.From.Version, result.To.Version, len(result.Items), len(result.Warnings), result.To.Announcement != nil)
	for _, warning := range result.Warnings {
		t.Logf("提示：%s", warning)
	}
	if result.To.Announcement != nil {
		t.Logf("目标版本文档 id=%s title=%q label=%q date=%s",
			result.To.Announcement.ID, result.To.Announcement.Title, result.To.Announcement.Label, result.To.Announcement.Date)
	}
	if len(result.Items) == 0 {
		t.Fatalf("版本变动条目为空")
	}
	first := result.Items[0]
	t.Logf("首条变动 id=%q category=%s change=%s name=%q direction=%s confidence=%s numeric=%v 差异=%d 来源=%d picture=%q",
		first.ID, first.Category, first.Change, first.Name, first.Direction, first.Confidence, first.Numeric,
		len(first.Changes), len(first.Sources), first.Picture)
	counts := map[ChangeCategory]int{}
	withPicture := 0
	for _, item := range result.Items {
		counts[item.Category]++
		if item.Picture != "" {
			withPicture++
		}
	}
	t.Logf("条目分类 %v 带美术=%d", counts, withPicture)
	if withPicture == 0 {
		t.Fatalf("版本变动条目都没有美术资源")
	}
}

func TestLiveMediaSearch(t *testing.T) {
	ctx := liveContext(t, 60)
	hits, err := SearchVideos(ctx, MediaEquip, "石像鬼石板甲", nil)
	if err != nil {
		t.Fatalf("B 站检索失败：%v", err)
	}
	t.Logf("视频检索命中=%d", len(hits))
	for index, hit := range hits {
		if index >= 2 {
			break
		}
		t.Logf("命中 %d bvid=%s title=%q author=%q duration=%q play=%d pageUrl=%s",
			index, hit.BVID, hit.Title, hit.Author, hit.Duration, hit.PlayCount, hit.PageURL)
	}
	if len(hits) == 0 {
		t.Logf("本次关键词被硬门禁全部过滤，属外部检索排名波动，不计失败")
		return
	}
	playback, err := ResolveVideoPlayback(ctx, hits[0].BVID)
	if err != nil {
		t.Logf("直链解析失败（调用方用 pageUrl 兜底）：%v", err)
		return
	}
	t.Logf("直链解析 bvid=%s url=%q pageUrl=%q", hits[0].BVID, ShortenText(playback.URL, 60), playback.PageURL)
}

func TestLiveZmQr(t *testing.T) {
	ctx := liveContext(t, 60)
	qr, err := RequestWxQr(ctx)
	if err != nil {
		t.Fatalf("取登录二维码失败：%v", err)
	}
	t.Logf("登录二维码 uuid=%s appName=%q image=%d 字节 前缀=%q",
		qr.UUID, qr.AppName, len(qr.Image), ShortenText(qr.Image, 32))
	if qr.UUID == "" || qr.Image == "" {
		t.Fatalf("二维码结果为空：%+v", qr)
	}
	poll := PollWxQr(ctx, qr.UUID, nil)
	if poll.Errcode == nil {
		t.Logf("轮询未返回 wx_errcode，code=%q", poll.Code)
		return
	}
	t.Logf("首次轮询 errcode=%d code=%q", *poll.Errcode, poll.Code)
}
