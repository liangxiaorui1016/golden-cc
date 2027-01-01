package data

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestFetchTextDefaultsAndHeaders(t *testing.T) {
	var mu sync.Mutex
	var accepts []string
	var custom []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		accepts = append(accepts, r.Header.Get("Accept"))
		custom = append(custom, r.Header.Get("X-Test"))
		mu.Unlock()
		_, _ = w.Write([]byte("hello"))
	}))
	defer server.Close()

	text, err := FetchText(context.Background(), server.URL, FetchOptions{})
	if err != nil {
		t.Fatalf("请求失败：%v", err)
	}
	if text != "hello" {
		t.Fatalf("响应文本错误：%q", text)
	}
	if _, err := FetchText(context.Background(), server.URL, FetchOptions{Headers: map[string]string{"Accept": "text/html", "X-Test": "1"}}); err != nil {
		t.Fatalf("请求失败：%v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if accepts[0] != "*/*" {
		t.Fatalf("默认 Accept 应为 */*，实际 %q", accepts[0])
	}
	if accepts[1] != "text/html" {
		t.Fatalf("自定义 Accept 应覆盖默认值：%q", accepts[1])
	}
	if custom[0] != "" || custom[1] != "1" {
		t.Fatalf("自定义头错误：%v", custom)
	}
}

func TestFetchTextNoRetryOn404(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	_, err := FetchText(context.Background(), server.URL, FetchOptions{})
	if err == nil {
		t.Fatalf("404 应报错")
	}
	if want := "HTTP 404：" + server.URL; err.Error() != want {
		t.Fatalf("错误文案应为 %q，实际 %q", want, err.Error())
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("404 不应重试，实际请求 %d 次", got)
	}
}

func TestFetchTextRetriesRetryableStatus(t *testing.T) {
	var hits atomic.Int32
	var mu sync.Mutex
	var accepts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		accepts = append(accepts, r.Header.Get("Accept"))
		mu.Unlock()
		if hits.Add(1) < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte("recovered"))
	}))
	defer server.Close()
	text, err := FetchText(context.Background(), server.URL, FetchOptions{})
	if err != nil {
		t.Fatalf("重试后应成功：%v", err)
	}
	if text != "recovered" {
		t.Fatalf("响应文本错误：%q", text)
	}
	if got := hits.Load(); got != 3 {
		t.Fatalf("429 应重试到第 3 次成功，实际请求 %d 次", got)
	}
	if len(accepts) != 3 {
		t.Fatalf("重试次数记录错误：%v", accepts)
	}
}

func TestFetchTextGivesUpAfterMaxRetries(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	if _, err := FetchText(context.Background(), server.URL, FetchOptions{}); err == nil {
		t.Fatalf("持续 502 应报错")
	}
	if got := hits.Load(); got != 3 {
		t.Fatalf("最多请求 3 次（首次 + 2 次重试），实际 %d 次", got)
	}
}

func TestFetchTextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("x"))
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := FetchText(ctx, server.URL, FetchOptions{})
	if err == nil || err.Error() != "请求已取消" {
		t.Fatalf("已取消应返回指定错误：%v", err)
	}
}

func TestFetchJSONInvalidBody(t *testing.T) {
	var accept atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accept.Store(r.Header.Get("Accept"))
		_, _ = w.Write([]byte("<html>not json</html>"))
	}))
	defer server.Close()
	var out map[string]any
	err := FetchJSON(context.Background(), server.URL, FetchOptions{}, &out)
	if err == nil || !strings.HasPrefix(err.Error(), "响应不是合法 JSON：") {
		t.Fatalf("非法 JSON 应报指定错误：%v", err)
	}
	if got := accept.Load(); got != "application/json" {
		t.Fatalf("JSON 请求默认 Accept 应为 application/json，实际 %v", got)
	}
}

func TestFetchJSONRoundTrip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":200,"data":{"name":"琴女17"}}`))
	}))
	defer server.Close()
	var payload envelope
	if err := FetchJSON(context.Background(), server.URL, FetchOptions{}, &payload); err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if !payload.Code.Valid || payload.Code.Value != 200 {
		t.Fatalf("code 解析错误：%+v", payload.Code)
	}
	if string(payload.Data) != `{"name":"琴女17"}` {
		t.Fatalf("data 原文错误：%s", payload.Data)
	}
}
