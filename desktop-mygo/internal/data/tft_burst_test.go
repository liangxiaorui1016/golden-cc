package data

import (
	"context"
	"sync"
	"testing"
	"time"
)

const tftBurstParamsKey = "100593,100602|10516,2|100602|10560,2"

func tftBurstDetailParams() TftDetailParams {
	return TftDetailParams{Champions: "100593,100602", MainTraits: "10516,2", Carry: "100602", Minors: "10560,2"}
}

func TestPlatformDetailPositionBurstConcurrent(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_all_detail", tftDetailEnvelope)
	stub.setAlias("tft_lineup_position", tftPositionEnvelope)
	SetPlatformSource(func() Platform { return PlatformTft })
	ResetTftCaches()
	SetTftMinInterval(600 * time.Millisecond)
	ctx := context.Background()
	query := PlatformQuery{Platform: PlatformTft}
	start := time.Now()
	var group sync.WaitGroup
	group.Add(2)
	var detail PlatformCompDetailResult
	var detailErr error
	var position TftCompPositionResult
	var positionErr error
	go func() {
		defer group.Done()
		detail, detailErr = PlatformCompDetail(ctx, query, PlatformDetailRequest{Params: tftBurstDetailParams()})
	}()
	go func() {
		defer group.Done()
		position, positionErr = PlatformCompPosition(ctx, query, tftBurstParamsKey)
	}()
	group.Wait()
	elapsed := time.Since(start)
	if detailErr != nil {
		t.Fatalf("云顶阵容详情失败：%v", detailErr)
	}
	if positionErr != nil {
		t.Fatalf("云顶站位失败：%v", positionErr)
	}
	if elapsed >= 400*time.Millisecond {
		t.Fatalf("详情与站位并发应免排队，实际耗时 %s", elapsed)
	}
	if !detail.Found || detail.Detail.Name != "爵士乐 烬" {
		t.Fatalf("云顶阵容详情内容错误：%+v", detail)
	}
	if cells := TftPositionCells(position); len(cells) != 3 || cells["100593"] != "2,5" {
		t.Fatalf("云顶站位内容错误：%v", cells)
	}
	if len(stub.proxyParams("tft_lineup_all_detail")) != 1 || len(stub.proxyParams("tft_lineup_position")) != 1 {
		t.Fatalf("详情与站位应各请求一次")
	}
}

func TestTftThrottleProtectsNonBurst(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_all_detail", tftDetailEnvelope)
	stub.setAlias("tft_lineup_position", tftPositionEnvelope)
	SetPlatformSource(func() Platform { return PlatformTft })
	ResetTftCaches()
	SetTftMinInterval(200 * time.Millisecond)
	ctx := context.Background()
	if !tftBurstRequested(withTftBurst(ctx)) || tftBurstRequested(ctx) {
		t.Fatalf("burst 上下文标记错误")
	}
	query := tftDetailQuery(TftDetailRequestOf(tftBurstDetailParams()))
	start := time.Now()
	if _, err := PlatformCompPosition(ctx, PlatformQuery{Platform: PlatformTft}, tftBurstParamsKey); err != nil {
		t.Fatalf("云顶站位失败：%v", err)
	}
	if _, err := TftProxy(ctx, TftAliasPosition, query, TftVersionID); err != nil {
		t.Fatalf("站位代理失败：%v", err)
	}
	if elapsed := time.Since(start); elapsed < 160*time.Millisecond {
		t.Fatalf("非 burst 调用应继续限速，实际 %s", elapsed)
	}
	start = time.Now()
	if _, err := TftProxy(ctx, TftAliasPosition, query, TftVersionID); err != nil {
		t.Fatalf("站位代理失败：%v", err)
	}
	if _, err := TftProxy(ctx, TftAliasAllDetail, query, TftVersionID); err != nil {
		t.Fatalf("详情代理失败：%v", err)
	}
	if elapsed := time.Since(start); elapsed < 160*time.Millisecond {
		t.Fatalf("连续非 burst 调用应继续限速，实际 %s", elapsed)
	}
}

func TestPlatformDetailPositionBurstErrors(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_all_detail", `{"result":101,"err_msg":"白名单未放开"}`)
	stub.setAlias("tft_lineup_position", tftPositionEnvelope)
	SetPlatformSource(func() Platform { return PlatformTft })
	ResetTftCaches()
	SetTftMinInterval(time.Second)
	ctx := context.Background()
	query := PlatformQuery{Platform: PlatformTft}
	var group sync.WaitGroup
	group.Add(2)
	var detailErr error
	var positionErr error
	var position TftCompPositionResult
	go func() {
		defer group.Done()
		_, detailErr = PlatformCompDetail(ctx, query, PlatformDetailRequest{Params: tftBurstDetailParams()})
	}()
	go func() {
		defer group.Done()
		position, positionErr = PlatformCompPosition(ctx, query, tftBurstParamsKey)
	}()
	group.Wait()
	if detailErr == nil || TftErrorKindOf(detailErr) != TftErrorUnavailable {
		t.Fatalf("详情白名单错误应返回：%v", detailErr)
	}
	if positionErr != nil || len(TftPositionCells(position)) != 3 {
		t.Fatalf("站位不应被详情错误影响：%v %+v", positionErr, position)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := PlatformCompPosition(canceled, query, "100593,100602|10516,2|100602|10550,1"); err == nil {
		t.Fatalf("burst 取消上下文应报错")
	}
}
