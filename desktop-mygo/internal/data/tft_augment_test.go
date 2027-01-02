package data

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

const tftAugmentHexBody = `{"data":[
{"augments":"DA_AdvancedLoan","name":"高级贷款","imgUrl":"http://img/loan.png","type":"3","description":"获得金币","hexId":"2001","isShow":"1"},
{"augments":"DA_GoldenEgg","name":"金蛋","imgUrl":"http://img/egg.png","type":"2","description":"孵化","hexId":"2002","isShow":"1"},
{"augments":"DA_ZeroSample","name":"零样本","imgUrl":"http://img/zero.png","type":"1","description":"没有对局","hexId":"2003","isShow":"1"}]}`

var tftAugmentSamples = map[string]string{
	"":                                          `{"total_games":"1000"}`,
	`[{"type":"augment","key":"DA_AdvancedLoan"}]`: `{"total_games":"500","avg_rank":"3.2","top4_cnt":"300","top1_cnt":"50"}`,
	`[{"type":"augment","key":"DA_GoldenEgg"}]`:    `{"total_games":"400","avg_rank":"4.4","top4_cnt":"200","top1_cnt":"40"}`,
	`[{"type":"augment","key":"DA_ZeroSample"}]`:   `{"total_games":"0"}`,
}

func tftAugmentEnvelope(filterOptions string) string {
	body, ok := tftAugmentSamples[filterOptions]
	if !ok {
		body = `{"total_games":"0"}`
	}
	return `{"result":0,"data":[` + body + `]}`
}

func newAugmentStub(t *testing.T) *tftStub {
	t.Helper()
	stub := newTftStub(t)
	stub.setFile("/hex", tftAugmentHexBody)
	stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
		if alias != TftAliasMatchOverview {
			return "", false
		}
		return tftAugmentEnvelope(params["filterOptions"]), true
	})
	return stub
}

func resetAugmentState(t *testing.T) *memoryKV {
	t.Helper()
	kv := newMemoryKV()
	SetStorage(kv)
	ResetTftAugmentTask()
	t.Cleanup(func() {
		SetStorage(newMemoryKV())
		ResetTftAugmentTask()
	})
	return kv
}

func waitAugmentTask(t *testing.T, ready func(TftAugmentTask) bool) TftAugmentTask {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		state := TftAugmentTaskState()
		if ready(state) {
			return state
		}
		if time.Now().After(deadline) {
			t.Fatalf("任务状态未达预期：%+v", state)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestTftAugmentBoardRunSortsAndCaches(t *testing.T) {
	stub := newAugmentStub(t)
	kv := resetAugmentState(t)
	board, err := TftAugmentBoardRun(context.Background())
	if err != nil {
		t.Fatalf("海克斯自算失败：%v", err)
	}
	if board.Version != "16.24" || board.Date == "" || board.TotalGames.Float() != 1000 {
		t.Fatalf("榜单头部错误：%+v", board)
	}
	if len(board.Rows) != 2 {
		t.Fatalf("应只有 2 个有效强化符文：%+v", board.Rows)
	}
	head := board.Rows[0]
	if string(head.HexID) != "DA_AdvancedLoan" || head.Name != "高级贷款" || head.Icon != "http://img/loan.png" {
		t.Fatalf("榜首强化符文错误：%+v", head)
	}
	if head.SampleCount.Float() != 500 || head.PlayRate.Float() != 50 || head.AvgPlacement.Float() != 3.2 ||
		head.Top4Rate.Float() != 60 || head.TopRate.Float() != 10 {
		t.Fatalf("榜首指标错误：%+v", head)
	}
	tail := board.Rows[1]
	if string(tail.HexID) != "DA_GoldenEgg" || tail.PlayRate.Float() != 40 || tail.AvgPlacement.Float() != 4.4 ||
		tail.Top4Rate.Float() != 50 || tail.TopRate.Float() != 10 {
		t.Fatalf("次席指标错误：%+v", tail)
	}
	state := TftAugmentTaskState()
	if state.Running || state.Error != "" || state.Done != 3 || state.Total != 3 || state.Stamp <= 0 {
		t.Fatalf("任务收尾状态错误：%+v", state)
	}
	key := TftAugmentStoragePrefix + board.Version + "-" + board.Date
	stored, ok := kv.Get(key)
	if !ok {
		t.Fatalf("未按版本日期落盘：%s", key)
	}
	if !strings.Contains(stored, "DA_AdvancedLoan") || strings.Contains(stored, "DA_ZeroSample") {
		t.Fatalf("落盘内容错误：%s", stored)
	}
	index, ok := kv.Get(tftAugmentIndexKey)
	if !ok || !strings.Contains(index, key) {
		t.Fatalf("索引未记录落盘键：%s", index)
	}
	cached := TftAugmentCache()
	if len(cached) != 2 || string(cached[0].HexID) != "DA_AdvancedLoan" || cached[0].PlayRate.Float() != 50 {
		t.Fatalf("缓存读取错误：%+v", cached)
	}
	params := stub.proxyParams(TftAliasMatchOverview)
	if len(params) != 4 {
		t.Fatalf("应查询 1 次基线 + 3 个强化符文，实际 %d 次", len(params))
	}
	baseline := params[0]
	if baseline["filterOptions"] != "" || baseline["version"] != "16.24" || baseline["queueId"] != `["1100"]` ||
		baseline["tier"] != "" || baseline["level"] != "" || baseline["stime"] != baseline["etime"] {
		t.Fatalf("基线查询参数错误：%+v", baseline)
	}
	filters := make([]string, 0, len(params)-1)
	for _, item := range params[1:] {
		filters = append(filters, item["filterOptions"])
	}
	want := []string{
		`[{"type":"augment","key":"DA_AdvancedLoan"}]`,
		`[{"type":"augment","key":"DA_GoldenEgg"}]`,
		`[{"type":"augment","key":"DA_ZeroSample"}]`,
	}
	if strings.Join(filters, "|") != strings.Join(want, "|") {
		t.Fatalf("逐项查询顺序错误：%v", filters)
	}
}

func TestTftAugmentCacheTTLAndNormalization(t *testing.T) {
	kv := resetAugmentState(t)
	writeBoard := func(key string, updatedAt int64) {
		board := map[string]any{
			"version": "16.24",
			"date":    "2026-12-31",
			"rows": []any{
				map[string]any{
					"augmentId":    "DA_AdvancedLoan",
					"name":         "高级贷款",
					"sampleCount":  "500",
					"playRate":     "50",
					"avgPlacement": "3.2567",
					"top4Rate":     "60",
					"topRate":      "10",
					"icon":         "http://img/loan.png",
				},
				map[string]any{"name": "无主键"},
			},
			"updatedAt": updatedAt,
		}
		raw, err := json.Marshal(board)
		if err != nil {
			t.Fatalf("序列化缓存失败：%v", err)
		}
		if err := kv.Set(key, string(raw)); err != nil {
			t.Fatalf("写入缓存失败：%v", err)
		}
		index, err := json.Marshal([]string{key})
		if err != nil {
			t.Fatalf("序列化索引失败：%v", err)
		}
		if err := kv.Set(tftAugmentIndexKey, string(index)); err != nil {
			t.Fatalf("写入索引失败：%v", err)
		}
	}
	staleKey := tftAugmentStorageKey("16.24", "2026-12-30")
	writeBoard(staleKey, nowMs()-tftAugmentTTLMs-1000)
	if cached := TftAugmentCache(); len(cached) != 0 {
		t.Fatalf("过期缓存应被丢弃：%+v", cached)
	}
	freshKey := tftAugmentStorageKey("16.24", "2026-12-31")
	writeBoard(freshKey, nowMs()-1000)
	cached := TftAugmentCache()
	if len(cached) != 1 {
		t.Fatalf("有效缓存应只剩 1 条：%+v", cached)
	}
	row := cached[0]
	if string(row.HexID) != "DA_AdvancedLoan" || row.Name != "高级贷款" || row.SampleCount.Float() != 500 ||
		row.PlayRate.Float() != 50 || row.AvgPlacement.Float() != 3.257 || row.Top4Rate.Float() != 60 ||
		row.TopRate.Float() != 10 || row.Icon != "http://img/loan.png" {
		t.Fatalf("缓存行归一化错误：%+v", row)
	}
}

func TestTftAugmentCachePicksFreshestAndPrunesExpiredOnWrite(t *testing.T) {
	kv := resetAugmentState(t)
	oldKey := tftAugmentStorageKey("16.23", "2026-12-01")
	oldRaw := `{"version":"16.23","date":"2026-12-01","updatedAt":` + jsNumberString(float64(nowMs()-5000)) + `,"rows":[{"hexId":"DA_Old","name":"旧版","sampleCount":10}]}`
	if err := kv.Set(oldKey, oldRaw); err != nil {
		t.Fatalf("写入旧缓存失败：%v", err)
	}
	index, _ := json.Marshal([]string{oldKey})
	if err := kv.Set(tftAugmentIndexKey, string(index)); err != nil {
		t.Fatalf("写入索引失败：%v", err)
	}
	newAugmentStub(t)
	board, err := TftAugmentBoardRun(context.Background())
	if err != nil {
		t.Fatalf("海克斯自算失败：%v", err)
	}
	cached := TftAugmentCache()
	if len(cached) != 2 || string(cached[0].HexID) != "DA_AdvancedLoan" {
		t.Fatalf("应取最新写入的榜单：%+v", cached)
	}
	if _, ok := kv.Get(oldKey); !ok {
		t.Fatalf("未过期的旧缓存不应被删：%s", oldKey)
	}
	staleKey := tftAugmentStorageKey("16.22", "2026-11-01")
	staleRaw := `{"version":"16.22","date":"2026-11-01","updatedAt":` + jsNumberString(float64(nowMs()-tftAugmentTTLMs-1000)) + `,"rows":[{"hexId":"DA_Stale","name":"过期","sampleCount":10}]}`
	if err := kv.Set(staleKey, staleRaw); err != nil {
		t.Fatalf("写入过期缓存失败：%v", err)
	}
	newKey := tftAugmentStorageKey(board.Version, board.Date)
	keys, _ := json.Marshal([]string{staleKey, oldKey, newKey})
	if err := kv.Set(tftAugmentIndexKey, string(keys)); err != nil {
		t.Fatalf("写入索引失败：%v", err)
	}
	if _, err := TftAugmentBoardRun(context.Background()); err != nil {
		t.Fatalf("重算失败：%v", err)
	}
	if _, ok := kv.Get(staleKey); ok {
		t.Fatalf("过期缓存应在写入时清理：%s", staleKey)
	}
	raw, ok := kv.Get(newKey)
	if !ok {
		t.Fatalf("新榜单未落盘：%s", newKey)
	}
	if _, err := parseAugmentBoard(raw); err != nil {
		t.Fatalf("落盘榜单无法解析：%v", err)
	}
}

func parseAugmentBoard(raw string) (map[string]any, error) {
	var board map[string]any
	if err := json.Unmarshal([]byte(raw), &board); err != nil {
		return nil, err
	}
	return board, nil
}

func TestTftAugmentStartReportsProgressAndRunsOnce(t *testing.T) {
	stub := newAugmentStub(t)
	resetAugmentState(t)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
		if alias != TftAliasMatchOverview {
			return "", false
		}
		if params["filterOptions"] != "" {
			started <- struct{}{}
			<-release
		}
		return tftAugmentEnvelope(params["filterOptions"]), true
	})
	if !TftAugmentBoardStart() {
		t.Fatal("首次启动应成功")
	}
	if TftAugmentBoardStart() {
		t.Fatal("统计进行中不应重复启动")
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("逐项查询未开始")
	}
	running := waitAugmentTask(t, func(state TftAugmentTask) bool {
		return state.Running && state.Total == 3
	})
	if running.Done != 0 {
		t.Fatalf("首项未完成前进度应为 0：%+v", running)
	}
	concurrent := make(chan TftAugmentBoard, 1)
	failed := make(chan error, 1)
	go func() {
		board, err := TftAugmentBoardRun(context.Background())
		if err != nil {
			failed <- err
			return
		}
		concurrent <- board
	}()
	time.Sleep(20 * time.Millisecond)
	close(release)
	select {
	case err := <-failed:
		t.Fatalf("并发调用应复用同一轮统计：%v", err)
	case board := <-concurrent:
		if len(board.Rows) != 2 {
			t.Fatalf("并发调用拿到的榜单错误：%+v", board.Rows)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("并发调用未返回")
	}
	done := waitAugmentTask(t, func(state TftAugmentTask) bool { return !state.Running })
	if done.Error != "" || done.Done != 3 || done.Total != 3 || done.Stamp <= 0 {
		t.Fatalf("统计完成状态错误：%+v", done)
	}
	params := stub.proxyParams(TftAliasMatchOverview)
	if len(params) != 4 {
		t.Fatalf("并发调用不应重复查询，实际 %d 次", len(params))
	}
}

func TestTftAugmentResetClearsTask(t *testing.T) {
	stub := newAugmentStub(t)
	resetAugmentState(t)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
		if alias != TftAliasMatchOverview {
			return "", false
		}
		if params["filterOptions"] != "" {
			started <- struct{}{}
			<-release
		}
		return tftAugmentEnvelope(params["filterOptions"]), true
	})
	if !TftAugmentBoardStart() {
		t.Fatal("启动失败")
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("逐项查询未开始")
	}
	ResetTftAugmentTask()
	if state := TftAugmentTaskState(); state.Running || state.Total != 0 || state.Done != 0 || state.Error != "" || state.Stamp != 0 {
		t.Fatalf("重置后任务状态未清空：%+v", state)
	}
	close(release)
	time.Sleep(50 * time.Millisecond)
	state := TftAugmentTaskState()
	if state.Running || state.Error != "" || state.Done != 0 || state.Stamp != 0 {
		t.Fatalf("重置后中断的任务不应写回状态：%+v", state)
	}
	if got := len(stub.proxyParams(TftAliasMatchOverview)); got >= 4 {
		t.Fatalf("重置后不应继续查询剩余强化符文，实际查询 %d 次", got)
	}
}

func TestTftAugmentRerunRecomputesAndRefreshesCache(t *testing.T) {
	stub := newAugmentStub(t)
	kv := resetAugmentState(t)
	first, err := TftAugmentBoardRun(context.Background())
	if err != nil {
		t.Fatalf("首轮统计失败：%v", err)
	}
	firstRaw, _ := kv.Get(tftAugmentStorageKey(first.Version, first.Date))
	stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
		if alias != TftAliasMatchOverview {
			return "", false
		}
		if params["filterOptions"] == "" {
			return `{"result":0,"data":[{"total_games":"2000"}]}`, true
		}
		return tftAugmentEnvelope(params["filterOptions"]), true
	})
	ResetTftCaches()
	time.Sleep(2 * time.Millisecond)
	second, err := TftAugmentBoardRun(context.Background())
	if err != nil {
		t.Fatalf("重算失败：%v", err)
	}
	if second.TotalGames.Float() != 2000 || second.Rows[0].PlayRate.Float() != 25 {
		t.Fatalf("重算未取新数据：%+v", second)
	}
	if second.UpdatedAt <= first.UpdatedAt {
		t.Fatalf("重算未刷新时间戳：%d <= %d", second.UpdatedAt, first.UpdatedAt)
	}
	secondRaw, _ := kv.Get(tftAugmentStorageKey(second.Version, second.Date))
	if secondRaw == firstRaw || !strings.Contains(secondRaw, "2000") {
		t.Fatalf("重算未覆盖落盘：%s", secondRaw)
	}
	if got := len(stub.proxyParams(TftAliasMatchOverview)); got != 8 {
		t.Fatalf("重算应再查 4 次，实际累计 %d 次", got)
	}
}

func TestTftAugmentErrors(t *testing.T) {
	t.Run("静态表没有强化符文", func(t *testing.T) {
		stub := newAugmentStub(t)
		resetAugmentState(t)
		stub.setFile("/hex", `{"data":[]}`)
		if _, err := TftAugmentBoardRun(context.Background()); err == nil ||
			!strings.Contains(err.Error(), "没有取到强化符文列表") {
			t.Fatalf("应报缺少强化符文列表：%v", err)
		}
		state := TftAugmentTaskState()
		if state.Running || !strings.Contains(state.Error, "强化符文") {
			t.Fatalf("任务应记录错误：%+v", state)
		}
	})
	t.Run("没有对局统计", func(t *testing.T) {
		stub := newAugmentStub(t)
		resetAugmentState(t)
		stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
			if alias != TftAliasMatchOverview {
				return "", false
			}
			return `{"result":0,"data":[{"total_games":"0"}]}`, true
		})
		if _, err := TftAugmentBoardRun(context.Background()); err == nil ||
			!strings.Contains(err.Error(), "没有对局统计") {
			t.Fatalf("应报没有对局统计：%v", err)
		}
		if state := TftAugmentTaskState(); state.Running || state.Error == "" {
			t.Fatalf("任务应记录错误：%+v", state)
		}
	})
	t.Run("上游受限", func(t *testing.T) {
		stub := newAugmentStub(t)
		resetAugmentState(t)
		stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
			if alias != TftAliasMatchOverview {
				return "", false
			}
			if params["filterOptions"] == "" {
				return tftAugmentEnvelope(""), true
			}
			return `{"result":101,"err_msg":"白名单未放开"}`, true
		})
		_, err := TftAugmentBoardRun(context.Background())
		if err == nil {
			t.Fatal("上游受限应报错")
		}
		if kind := TftErrorKindOf(err); kind != TftErrorUnavailable {
			t.Fatalf("应归到接口不可用档：%s", kind)
		}
		if state := TftAugmentTaskState(); state.Running || state.Error == "" {
			t.Fatalf("任务应记录错误：%+v", state)
		}
	})
}

func TestTftAugmentFiltersAndRarityLabels(t *testing.T) {
	if got := TftAugmentFilterOption("DA_GoldenEgg"); got != `[{"type":"augment","key":"DA_GoldenEgg"}]` {
		t.Fatalf("筛选项序列化错误：%s", got)
	}
	cases := map[any]string{1: "白银", 2: "黄金", 3: "棱彩", "2": "黄金", 9: "", nil: "", "": ""}
	for input, want := range cases {
		if got := TftAugmentRarityLabel(input); got != want {
			t.Fatalf("品质 %v 应为 %q，实际 %q", input, want, got)
		}
	}
	season := &OfficialSeason{Hexes: map[string]OfficialSeasonEntry{
		"DA_GoldenEgg": {"id": "DA_GoldenEgg", "name": "金蛋", "level": float64(2)},
	}}
	if got := TftHexQuality(season, "DA_GoldenEgg", "金蛋"); got != "黄金" {
		t.Fatalf("云顶海克斯品质标签错误：%q", got)
	}
	if got := TftHexQuality(season, "DA_Unknown", "未知"); got != "" {
		t.Fatalf("未收录海克斯不应有品质标签：%q", got)
	}
	if got := TftHexQuality(nil, "DA_GoldenEgg", "金蛋"); got != "" {
		t.Fatalf("无静态表不应有品质标签：%q", got)
	}
}

func TestTftAugmentPlatformHexStatsUsesCache(t *testing.T) {
	stubJccHooks(t)
	newAugmentStub(t)
	resetAugmentState(t)
	SetPlatformSource(func() Platform { return PlatformTft })
	t.Cleanup(func() { SetPlatformSource(nil) })
	rows, err := PlatformHexStats(context.Background(), PlatformQuery{})
	if err != nil {
		t.Fatalf("云顶海克斯统计不应报错：%v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("无缓存时应返回空列表：%+v", rows)
	}
	if _, err := TftAugmentBoardRun(context.Background()); err != nil {
		t.Fatalf("海克斯自算失败：%v", err)
	}
	rows, err = PlatformHexStats(context.Background(), PlatformQuery{})
	if err != nil {
		t.Fatalf("云顶海克斯统计失败：%v", err)
	}
	if len(rows) != 2 || string(rows[0].HexID) != "DA_AdvancedLoan" {
		t.Fatalf("有缓存时应直接出榜：%+v", rows)
	}
}

type augmentRaceKV struct {
	mu   sync.Mutex
	data map[string]string
}

func (k *augmentRaceKV) Get(key string) (string, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	value, ok := k.data[key]
	return value, ok
}

func (k *augmentRaceKV) Set(key, value string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.data[key] = value
	return nil
}

func (k *augmentRaceKV) Delete(key string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.data, key)
	return nil
}

func TestTftAugmentCacheSurvivesConcurrentWrites(t *testing.T) {
	newAugmentStub(t)
	kv := &augmentRaceKV{data: map[string]string{}}
	SetStorage(kv)
	ResetTftAugmentTask()
	t.Cleanup(func() {
		SetStorage(newMemoryKV())
		ResetTftAugmentTask()
	})
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = TftAugmentBoardRun(context.Background())
			_ = TftAugmentCache()
		}()
	}
	wg.Wait()
	if cached := TftAugmentCache(); len(cached) != 2 {
		t.Fatalf("并发后缓存损坏：%+v", cached)
	}
}
