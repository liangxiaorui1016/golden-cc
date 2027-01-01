package components

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/netimage"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	videoCookieBody = `{"code":0,"data":{"b_3":"b3","b_4":"b4"}}`
	videoEmptyBody  = `{"code":0,"data":{"result":[]}}`
	videoSearchBody = `{"code":0,"data":{"result":[{"bvid":"BV1TEST","title":"金铲铲 珠光莲花 海克斯讲解","description":"","tag":"金铲铲","pic":"//i0.hdslb.com/test.jpg","author":"铲铲君","duration":"03:25","play":12345,"pubdate":1766966400}]}}`
	videoHitTitle   = "金铲铲 珠光莲花 海克斯讲解"
	videoHitAuthor  = "铲铲君 · 1.2万 播放"
	videoHitPageURL = "https://www.bilibili.com/video/BV1TEST/"
)

type videoTransport struct {
	routes map[string]string
}

func (t *videoTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	url := req.URL.String()
	body, ok := t.routes[url]
	if !ok {
		for key, value := range t.routes {
			if strings.HasSuffix(key, "*") && strings.HasPrefix(url, strings.TrimSuffix(key, "*")) {
				body, ok = value, true
				break
			}
		}
	}
	if !ok {
		body = `{"code":-404}`
	}
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Request:    req,
	}, nil
}

func useVideoNetwork(t *testing.T, searchBody string) {
	t.Helper()
	previous := data.HTTPClient
	data.HTTPClient = &http.Client{Transport: &videoTransport{routes: map[string]string{
		data.BilibiliAPI + "/x/frontend/finger/spi":        videoCookieBody,
		data.BilibiliAPI + "/x/web-interface/search/type*": searchBody,
	}}}
	netimage.SetClient(&http.Client{Transport: &videoTransport{}})
	t.Cleanup(func() {
		data.HTTPClient = previous
		netimage.SetClient(nil)
	})
}

func settle(t *testing.T, tt interface {
	Advance(time.Duration)
}) {
	t.Helper()
	for i := 0; i < 20; i++ {
		tt.Advance(16 * time.Millisecond)
		time.Sleep(5 * time.Millisecond)
	}
}

func TestVideoSectionHiddenWithoutVideos(t *testing.T) {
	useVideoNetwork(t, videoEmptyBody)
	tt := testTester(t, func() {
		VideoSection(VideoSectionProps{Kind: data.MediaHex, Name: "珠光莲花"})
	}, 720, 320)
	settle(t, tt)
	if tt.HasExactText("视频讲解") {
		t.Errorf("video section shown without videos, texts %q", tt.Texts())
	}
}

func TestVideoSectionShowsVideo(t *testing.T) {
	useVideoNetwork(t, videoSearchBody)
	tt := testTester(t, func() {
		VideoSection(VideoSectionProps{Kind: data.MediaHex, Name: "珠光莲花"})
	}, 720, 320)
	deadline := time.Now().Add(3 * time.Second)
	for {
		if tt.HasExactText("视频讲解") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("video section missing, texts %q", tt.Texts())
		}
		tt.Advance(16 * time.Millisecond)
		time.Sleep(5 * time.Millisecond)
	}
	for _, want := range []string{"视频讲解", videoHitTitle, videoHitAuthor} {
		if !tt.HasExactText(want) {
			t.Errorf("video section text %q missing, texts %q", want, tt.Texts())
		}
	}
	if err := tt.Click("播放视频：" + videoHitTitle); err != nil {
		t.Fatalf("video click: %v", err)
	}
	opened := tt.OpenedURLs()
	if len(opened) == 0 || opened[0] != videoHitPageURL {
		t.Errorf("opened urls = %q, want %q", opened, videoHitPageURL)
	}
}
