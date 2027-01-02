package data

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"sync"
)

const (
	TftAugmentStoragePrefix = "golden-cc.tft.augment.v1."
	tftAugmentIndexKey      = "golden-cc.tft.augment.keys"
	tftAugmentTTLMs         = int64(24 * 60 * 60 * 1000)
)

type TftAugmentTask struct {
	Running bool   `json:"running"`
	Done    int    `json:"done"`
	Total   int    `json:"total"`
	Error   string `json:"error"`
	Stamp   int64  `json:"stamp"`
}

type TftAugmentBoard struct {
	Version    string        `json:"version"`
	Date       string        `json:"date"`
	TotalGames Number        `json:"totalGames"`
	UpdatedAt  int64         `json:"updatedAt"`
	Rows       []HexStatsRow `json:"rows"`
}

type tftAugmentRun struct {
	done   chan struct{}
	cancel context.CancelFunc
	board  TftAugmentBoard
	err    error
}

var (
	tftAugmentMu       sync.Mutex
	tftAugmentState    = TftAugmentTask{}
	tftAugmentInflight *tftAugmentRun
)

func TftAugmentTaskState() TftAugmentTask {
	tftAugmentMu.Lock()
	defer tftAugmentMu.Unlock()
	return tftAugmentState
}

func ResetTftAugmentTask() {
	tftAugmentMu.Lock()
	running := tftAugmentInflight
	tftAugmentInflight = nil
	tftAugmentState = TftAugmentTask{}
	tftAugmentMu.Unlock()
	if running != nil && running.cancel != nil {
		running.cancel()
	}
}

func TftAugmentRarityLabel(value any) string {
	code, ok := tftIntValue(value)
	if !ok {
		return ""
	}
	return TftAugmentRarityLabels[strconv.Itoa(int(code))]
}

func TftHexQuality(season *OfficialSeason, hexID any, name string) string {
	return TftAugmentRarityLabel(HexEntry(season, hexID, name).Value("level"))
}

func TftAugmentFilterOption(key string) string {
	encoded, err := json.Marshal([]TftFilterOption{{Type: "augment", Key: key}})
	if err != nil {
		return ""
	}
	return string(encoded)
}

func tftAugmentRowOf(raw map[string]any) (HexStatsRow, bool) {
	key := jsString(raw["augmentId"])
	if key == "" {
		key = jsString(raw["hexId"])
	}
	if key == "" {
		return HexStatsRow{}, false
	}
	name := jsString(raw["name"])
	if name == "" {
		name = key
	}
	sample, hasSample := tftIntValue(raw["sampleCount"])
	playRate, hasPlayRate := tftFloatDigits(raw["playRate"], 2)
	avgPlacement, hasAvgPlacement := tftFloatDigits(raw["avgPlacement"], 3)
	top4Rate, hasTop4Rate := tftFloatDigits(raw["top4Rate"], 2)
	topRate, hasTopRate := tftFloatDigits(raw["topRate"], 2)
	return HexStatsRow{
		RowMetrics: RowMetrics{
			SampleCount:  tftNum(sample, hasSample),
			PlayRate:     tftNum(playRate, hasPlayRate),
			AvgPlacement: tftNum(avgPlacement, hasAvgPlacement),
			Top4Rate:     tftNum(top4Rate, hasTop4Rate),
			TopRate:      tftNum(topRate, hasTopRate),
		},
		HexID: FlexID(key),
		Name:  name,
		Icon:  jsString(raw["icon"]),
	}, true
}

func TftAugmentRows(raw any) []HexStatsRow {
	records := tftRecords(raw)
	out := make([]HexStatsRow, 0, len(records))
	for _, record := range records {
		row, ok := tftAugmentRowOf(record)
		if !ok {
			continue
		}
		out = append(out, row)
	}
	return out
}

func tftAugmentStorageKey(version string, date string) string {
	return TftAugmentStoragePrefix + version + "-" + date
}

func tftAugmentIndexKeys() []string {
	raw := storageGet(tftAugmentIndexKey)
	if raw == "" {
		return nil
	}
	var keys []string
	if err := json.Unmarshal([]byte(raw), &keys); err != nil {
		return nil
	}
	return keys
}

func tftAugmentEntryOf(raw string) map[string]any {
	if raw == "" {
		return nil
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(raw), &entry); err != nil {
		return nil
	}
	return entry
}

func tftAugmentEntryFresh(entry map[string]any, now int64) bool {
	if entry == nil {
		return false
	}
	at, has := tftNumber(entry["updatedAt"])
	if !has || at <= 0 {
		return false
	}
	if now-int64(at) > tftAugmentTTLMs {
		return false
	}
	return len(TftAugmentRows(entry["rows"])) > 0
}

func TftAugmentCache() []HexStatsRow {
	now := nowMs()
	var bestAt int64
	var best []HexStatsRow
	for _, key := range tftAugmentIndexKeys() {
		raw, ok := currentStorage().Get(key)
		if !ok || raw == "" {
			continue
		}
		entry := tftAugmentEntryOf(raw)
		if !tftAugmentEntryFresh(entry, now) {
			continue
		}
		at, _ := tftNumber(entry["updatedAt"])
		if int64(at) <= bestAt {
			continue
		}
		bestAt = int64(at)
		best = TftAugmentRows(entry["rows"])
	}
	if best == nil {
		return nil
	}
	return best
}

func tftAugmentCacheWrite(board TftAugmentBoard) error {
	encoded, err := json.Marshal(board)
	if err != nil {
		return err
	}
	key := tftAugmentStorageKey(board.Version, board.Date)
	kv := currentStorage()
	if err := kv.Set(key, string(encoded)); err != nil {
		return err
	}
	now := nowMs()
	keys := make([]string, 0, 8)
	seen := false
	for _, item := range tftAugmentIndexKeys() {
		if item == key {
			seen = true
			keys = append(keys, item)
			continue
		}
		raw, ok := kv.Get(item)
		if !ok || !tftAugmentEntryFresh(tftAugmentEntryOf(raw), now) {
			_ = kv.Delete(item)
			continue
		}
		keys = append(keys, item)
	}
	if !seen {
		keys = append(keys, key)
	}
	encodedKeys, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	return kv.Set(tftAugmentIndexKey, string(encodedKeys))
}

func tftAugmentOverview(ctx context.Context, window TftWindow, filterOptions string) (map[string]any, error) {
	params := tftWithParams(tftCubeParams(window.Version, window.Date, window.Date), map[string]string{
		"filterOptions": filterOptions,
	})
	payload, err := tftCachedProxy(ctx, TftAliasMatchOverview, params, tftStatTTL, TftVersionID)
	if err != nil {
		return nil, err
	}
	if rows := tftRecords(payload); len(rows) > 0 {
		return rows[0], nil
	}
	if record, ok := payload.(map[string]any); ok {
		return record, nil
	}
	return map[string]any{}, nil
}

func tftAugmentSortRows(rows []HexStatsRow) []HexStatsRow {
	out := make([]HexStatsRow, len(rows))
	copy(out, rows)
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		if left.AvgPlacement.Valid != right.AvgPlacement.Valid {
			return !left.AvgPlacement.Valid
		}
		if left.AvgPlacement.Valid && left.AvgPlacement.Value != right.AvgPlacement.Value {
			return left.AvgPlacement.Value < right.AvgPlacement.Value
		}
		leftSample, rightSample := -1.0, -1.0
		if left.SampleCount.Valid {
			leftSample = left.SampleCount.Value
		}
		if right.SampleCount.Valid {
			rightSample = right.SampleCount.Value
		}
		if leftSample != rightSample {
			return leftSample > rightSample
		}
		return string(left.HexID) < string(right.HexID)
	})
	return out
}

func tftAugmentProgress(done int, total int, stamp int64) {
	tftAugmentMu.Lock()
	tftAugmentState = TftAugmentTask{Running: true, Done: done, Total: total, Stamp: stamp}
	tftAugmentMu.Unlock()
}

func tftAugmentClaim(parent context.Context) (*tftAugmentRun, context.Context) {
	ctx, cancel := context.WithCancel(parent)
	run := &tftAugmentRun{done: make(chan struct{}), cancel: cancel}
	tftAugmentInflight = run
	tftAugmentState = TftAugmentTask{Running: true, Stamp: tftAugmentState.Stamp}
	return run, ctx
}

func tftAugmentFinish(run *tftAugmentRun, board TftAugmentBoard, err error) {
	run.board = board
	run.err = err
	tftAugmentMu.Lock()
	current := tftAugmentInflight == run
	if current {
		tftAugmentInflight = nil
		state := tftAugmentState
		state.Running = false
		if err != nil {
			state.Error = err.Error()
		} else {
			state.Error = ""
			state.Done = state.Total
			state.Stamp = nowMs()
		}
		tftAugmentState = state
	}
	tftAugmentMu.Unlock()
	run.cancel()
	close(run.done)
}

func tftAugmentCompute(ctx context.Context) (TftAugmentBoard, error) {
	window, err := TftResolveWindow(ctx, TftWindowOptions{})
	if err != nil {
		return TftAugmentBoard{}, err
	}
	season, err := TftSeason(ctx, false)
	if err != nil {
		return TftAugmentBoard{}, err
	}
	entries := make([]OfficialSeasonEntry, 0, len(season.Hexes))
	for _, key := range tftSortedKeys(season.Hexes) {
		entry := season.Hexes[key]
		if jsString(entry.Value("id")) == "" {
			continue
		}
		entries = append(entries, entry)
	}
	total := len(entries)
	if total == 0 {
		return TftAugmentBoard{}, tftErrorf("官方静态表里没有取到强化符文列表，无法统计强化符文排行")
	}
	stamp := TftAugmentTaskState().Stamp
	tftAugmentProgress(0, total, stamp)
	baselineRow, err := tftAugmentOverview(ctx, window, "")
	if err != nil {
		return TftAugmentBoard{}, err
	}
	baseline, _ := tftIntValue(baselineRow["total_games"])
	if baseline <= 0 {
		return TftAugmentBoard{}, tftErrorf("版本 %s 的 %s 没有对局统计，无法统计强化符文排行", window.Version, window.Date)
	}
	rows := make([]HexStatsRow, 0, total)
	done := 0
	for _, entry := range entries {
		key := jsString(entry.Value("id"))
		payload, err := tftAugmentOverview(ctx, window, TftAugmentFilterOption(key))
		if err != nil {
			return TftAugmentBoard{}, err
		}
		done++
		sample, _ := tftIntValue(payload["total_games"])
		if sample > 0 {
			name := jsString(entry.Value("name"))
			if name == "" {
				name = key
			}
			rows = append(rows, HexStatsRow{
				RowMetrics: RowMetrics{
					SampleCount:  Num(sample),
					PlayRate:     Num(tftRound(sample/baseline*100, 2)),
					AvgPlacement: tftNum(tftFloatDigits(payload["avg_rank"], 3)),
					Top4Rate:     tftNum(tftRate(payload["top4_cnt"], sample)),
					TopRate:      tftNum(tftRate(payload["top1_cnt"], sample)),
				},
				HexID: FlexID(key),
				Name:  name,
				Icon:  firstNonEmpty(jsString(entry.Value("icon")), jsString(entry.Value("picture"))),
			})
		}
		tftAugmentProgress(done, total, stamp)
	}
	board := TftAugmentBoard{
		Version:    window.Version,
		Date:       window.Date,
		TotalGames: Num(baseline),
		UpdatedAt:  nowMs(),
		Rows:       tftAugmentSortRows(rows),
	}
	if err := tftAugmentCacheWrite(board); err != nil && len(board.Rows) == 0 {
		return TftAugmentBoard{}, tftErrorf("强化符文排行写入本机失败，本机存储空间可能已满")
	}
	return board, nil
}

func TftAugmentBoardRun(ctx context.Context) (TftAugmentBoard, error) {
	tftAugmentMu.Lock()
	if running := tftAugmentInflight; running != nil {
		tftAugmentMu.Unlock()
		<-running.done
		return running.board, running.err
	}
	run, runCtx := tftAugmentClaim(ctx)
	tftAugmentMu.Unlock()
	board, err := tftAugmentCompute(runCtx)
	tftAugmentFinish(run, board, err)
	return board, err
}

func TftAugmentBoardStart() bool {
	tftAugmentMu.Lock()
	if tftAugmentInflight != nil {
		tftAugmentMu.Unlock()
		return false
	}
	run, runCtx := tftAugmentClaim(context.Background())
	tftAugmentMu.Unlock()
	go func() {
		board, err := tftAugmentCompute(runCtx)
		tftAugmentFinish(run, board, err)
	}()
	return true
}
