package data

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testImage(name string) string {
	return "https://game.gtimg.cn/images/test/" + name + ".png"
}

func TestIsPrefetchableArtworkURL(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"gtimg 子域", "https://game.gtimg.cn/images/lol/act/x.png", true},
		{"gtimg 根域", "https://gtimg.cn/x.png", true},
		{"jcc.qq.com", "https://jcc.qq.com/data-js/basicConfig.js", true},
		{"q.qlogo.cn", "https://q.qlogo.cn/head/A.png", true},
		{"带端口", "https://game.gtimg.cn:443/x.png", true},
		{"大写主机", "https://JCC.QQ.COM/x.png", true},
		{"非 https", "http://game.gtimg.cn/x.png", false},
		{"前缀伪造", "https://evilgtimg.cn/x.png", false},
		{"后缀伪造", "https://gtimg.cn.evil.com/x.png", false},
		{"子域非白名单", "https://sub.jcc.qq.com/x.png", false},
		{"其它域名", "https://www.dataj.cc/x.png", false},
		{"空串", "", false},
		{"非字符串", 123, false},
		{"nil", nil, false},
		{"缺主机", "https:///x.png", false},
	}
	for _, item := range cases {
		if got := IsPrefetchableArtworkURL(item.value); got != item.want {
			t.Fatalf("%s：应为 %v，实际 %v", item.name, item.want, got)
		}
	}
}

func TestArtworkSchedulerConcurrencyAndDedupe(t *testing.T) {
	var mu sync.Mutex
	active := 0
	maxActive := 0
	counts := map[string]int{}
	release := make(chan struct{})
	scheduler := CreateArtworkScheduler(ArtworkSchedulerOptions{
		Prefetch: func(url string) error {
			mu.Lock()
			active++
			counts[url]++
			if active > maxActive {
				maxActive = active
			}
			mu.Unlock()
			<-release
			mu.Lock()
			active--
			mu.Unlock()
			return nil
		},
		Concurrency: 9,
	})
	scheduler.Enqueue([]string{testImage("a"), testImage("b"), testImage("c"), testImage("d")}, ArtworkPriorityLow)
	scheduler.Enqueue([]string{testImage("a"), testImage("b")}, ArtworkPriorityLow)
	idle := scheduler.WhenIdle()
	time.Sleep(60 * time.Millisecond)
	mu.Lock()
	peak := maxActive
	mu.Unlock()
	if peak != 4 {
		t.Fatalf("并发上限应被钳到 4，实际峰值 %d", peak)
	}
	close(release)
	<-idle
	mu.Lock()
	defer mu.Unlock()
	if len(counts) != 4 {
		t.Fatalf("应预取 4 个 URL：%v", counts)
	}
	for url, count := range counts {
		if count != 1 {
			t.Fatalf("%s 被重复预取 %d 次", url, count)
		}
	}
}

func TestArtworkSchedulerPriorityUpgrade(t *testing.T) {
	var mu sync.Mutex
	var order []string
	gate := make(chan struct{})
	started := make(chan struct{})
	scheduler := CreateArtworkScheduler(ArtworkSchedulerOptions{
		Prefetch: func(url string) error {
			mu.Lock()
			order = append(order, url)
			mu.Unlock()
			if url == testImage("1") {
				close(started)
				<-gate
			}
			return nil
		},
		Concurrency: 1,
	})
	scheduler.Enqueue([]string{testImage("1")}, ArtworkPriorityLow)
	<-started
	scheduler.Enqueue([]string{testImage("2"), testImage("3")}, ArtworkPriorityLow)
	scheduler.Enqueue([]string{testImage("3")}, ArtworkPriorityHigh)
	close(gate)
	<-scheduler.WhenIdle()
	mu.Lock()
	defer mu.Unlock()
	want := []string{testImage("1"), testImage("3"), testImage("2")}
	if len(order) != len(want) {
		t.Fatalf("预取顺序数量错误：%v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("第 %d 个应为 %s，实际 %s", i, want[i], order[i])
		}
	}
}

func TestArtworkSchedulerCooldown(t *testing.T) {
	var clock atomic.Int64
	clock.Store(time.Now().UnixNano())
	var attempts atomic.Int32
	scheduler := CreateArtworkScheduler(ArtworkSchedulerOptions{
		Prefetch: func(url string) error {
			attempts.Add(1)
			return errors.New("ERR_ACCESS_DENIED")
		},
		CooldownMs: 1000,
		Now: func() time.Time {
			return time.Unix(0, clock.Load())
		},
	})
	url := testImage("bad")
	scheduler.Enqueue([]string{url}, ArtworkPriorityLow)
	<-scheduler.WhenIdle()
	scheduler.Enqueue([]string{url}, ArtworkPriorityLow)
	<-scheduler.WhenIdle()
	if got := attempts.Load(); got != 1 {
		t.Fatalf("冷却期内不应重试，实际尝试 %d 次", got)
	}
	clock.Store(time.Now().Add(2 * time.Second).UnixNano())
	scheduler.Enqueue([]string{url}, ArtworkPriorityLow)
	<-scheduler.WhenIdle()
	if got := attempts.Load(); got != 2 {
		t.Fatalf("冷却结束后应重试，实际尝试 %d 次", got)
	}
	if got := scheduler.failedAt; len(got) != 1 {
		t.Fatalf("失败记录应保留：%v", got)
	}
}

func TestArtworkSchedulerSkipsNonWhitelisted(t *testing.T) {
	var calls atomic.Int32
	scheduler := CreateArtworkScheduler(ArtworkSchedulerOptions{
		Prefetch: func(url string) error {
			calls.Add(1)
			return nil
		},
	})
	scheduler.Enqueue([]string{"http://game.gtimg.cn/x.png", "https://evil.com/x.png", testImage("ok")}, ArtworkPriorityHigh)
	<-scheduler.WhenIdle()
	if got := calls.Load(); got != 1 {
		t.Fatalf("非白名单 URL 不应预取，实际 %d 次", got)
	}
}

func TestArtworkURLCollections(t *testing.T) {
	season := testSeason()
	seasonURLs := SeasonArtworkURLs(season)
	seasonSet := map[string]bool{}
	for _, url := range seasonURLs {
		seasonSet[url] = true
	}
	for _, want := range []string{
		"https://game.gtimg.cn/sona.png",
		"https://game.gtimg.cn/sona_i.png",
		"https://game.gtimg.cn/garen.png",
		"https://game.gtimg.cn/equip-2022.png",
		"https://game.gtimg.cn/equip-2001.png",
		"https://game.gtimg.cn/trait-1.png",
		"https://game.gtimg.cn/trait-2.png",
		"https://game.gtimg.cn/hex-3008.png",
	} {
		if !seasonSet[want] {
			t.Fatalf("赛季图集缺少 %s：%v", want, seasonURLs)
		}
	}
	if len(seasonURLs) != 8 {
		t.Fatalf("赛季图集应去重为 8 个：%v", seasonURLs)
	}
	if got := SeasonArtworkURLs(nil); len(got) != 0 {
		t.Fatalf("空 season 应为空：%v", got)
	}

	comps := []CompSummary{{
		CompID: "1",
		Heroes: []HeroRef{{HeroID: "7553"}},
		Traits: []TraitRef{{ID: "85760101"}},
		Equips: []EquipRef{{EquipID: "2022"}},
	}}
	compURLs := CompsArtworkURLs(comps, season)
	if len(compURLs) != 3 {
		t.Fatalf("阵容图集应为 3 个：%v", compURLs)
	}
	if got := CompsArtworkURLs(comps, nil); len(got) != 0 {
		t.Fatalf("空 season 应为空：%v", got)
	}

	heroRows := []HeroStatsRow{
		{Picture: testImage("hero"), RecommendedEquips: []RecommendedEquip{
			{Picture: testImage("equip")},
			{Picture: "https://evil.com/x.png"},
		}},
	}
	heroURLs := StatsArtworkURLs(heroRows)
	if len(heroURLs) != 2 {
		t.Fatalf("英雄统计图集应为 2 个：%v", heroURLs)
	}
	equipRows := []EquipStatsRow{{Picture: testImage("equip-2022"), RecommendedHeroes: []RecommendedHero{hairstylePicture()}}}
	if got := StatsArtworkURLs(equipRows); len(got) != 2 {
		t.Fatalf("装备统计图集应为 2 个：%v", got)
	}
	hexRows := []HexStatsRow{{Icon: testImage("hex")}}
	if got := StatsArtworkURLs(hexRows); len(got) != 1 {
		t.Fatalf("海克斯统计图集应为 1 个：%v", got)
	}
	traitRows := []TraitStatsRow{{Picture: testImage("trait")}}
	if got := StatsArtworkURLs(traitRows); len(got) != 1 {
		t.Fatalf("羁绊统计图集应为 1 个：%v", got)
	}
}

func hairstylePicture() RecommendedHero {
	return RecommendedHero{Name: "娑娜", Picture: testImage("hero-2")}
}

func TestOfficialLineupsArtworkURLs(t *testing.T) {
	season := testSeason()
	lineup := OfficialLineup{
		ID:   "1001",
		Name: "官方阵容",
		Detail: OfficialLineupDetail{
			LevelMap: map[string][]OfficialLineupUnit{
				"8": {{HeroID: "17553", EquipmentID: "2022, 2001"}},
				"9": {},
			},
			HeroLocation: []OfficialLineupUnit{{HeroID: "15563"}},
			Hexbuff:      OfficialLineupHexBuff{Recomm: "3008,", Replace: " "},
		},
	}
	urls := OfficialLineupsArtworkURLs([]OfficialLineup{lineup}, season)
	set := map[string]bool{}
	for _, url := range urls {
		set[url] = true
	}
	for _, want := range []string{
		"https://game.gtimg.cn/sona.png",
		"https://game.gtimg.cn/sona_i.png",
		"https://game.gtimg.cn/equip-2022.png",
		"https://game.gtimg.cn/equip-2001.png",
		"https://game.gtimg.cn/hex-3008.png",
	} {
		if !set[want] {
			t.Fatalf("官方阵容图集缺少 %s：%v", want, urls)
		}
	}
	if got := OfficialLineupsArtworkURLs([]OfficialLineup{lineup}, nil); len(got) != 0 {
		t.Fatalf("空 season 应为空：%v", got)
	}

	fallback := OfficialLineup{ID: "1002", Detail: OfficialLineupDetail{HeroLocation: []OfficialLineupUnit{{HeroID: "15563"}}}}
	if got := OfficialLineupsArtworkURLs([]OfficialLineup{fallback}, season); len(got) != 1 || got[0] != "https://game.gtimg.cn/garen.png" {
		t.Fatalf("levelMap 为空时应回落 hero_location：%v", got)
	}
}
