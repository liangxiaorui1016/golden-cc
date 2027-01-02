package components

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

func TestHeroPortraitGeometry(t *testing.T) {
	cases := []struct {
		size   float32
		height float32
		border float32
		inner  float32
	}{
		{0, 51, 2, 40},
		{44, 51, 2, 40},
		{60, 69, 3, 54},
		{22, 25, 2, 18},
	}
	for _, c := range cases {
		size := portraitSize(c.size)
		if got := portraitHeight(size); got != c.height {
			t.Errorf("height(%v) = %v, want %v", size, got, c.height)
		}
		border := portraitBorder(size)
		if border != c.border {
			t.Errorf("border(%v) = %v, want %v", size, border, c.border)
		}
		if got := size - 2*border; got != c.inner {
			t.Errorf("inner(%v) = %v, want %v", size, got, c.inner)
		}
	}
	if HexRatio != 1.1547 {
		t.Errorf("hex ratio = %v", HexRatio)
	}
	if got := portraitSize(0); got != DefaultPortraitSize {
		t.Errorf("default size = %v", got)
	}
}

func TestHeroPortraitFallback(t *testing.T) {
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:  "瑟提",
			Price: 3,
			Star:  2,
			Items: []GearRef{{Key: "2", Name: "无尽之刃"}},
			Size:  44,
		})
	}, 200, 200)
	if !tt.HasExactText("瑟") {
		t.Fatalf("portrait fallback missing, texts %q", tt.Texts())
	}
	if !tt.HasExactText("无") {
		t.Fatalf("gear fallback missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Logf("untracked reads: %v", u)
	}
}

func TestHeroPortraitClampsStarsAndGears(t *testing.T) {
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:  "盖伦",
			Star:  9,
			Items: []GearRef{{Name: "甲"}, {Name: "乙"}, {Name: "丙"}, {Name: "丁"}},
			Size:  44,
		})
	}, 200, 200)
	if len(tt.Texts()) != 4 {
		t.Fatalf("gear badges should cap at 3, texts %q", tt.Texts())
	}
}

type portraitTransport struct {
	data []byte
	err  error
}

func (tr portraitTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if tr.err != nil {
		return nil, tr.err
	}
	return &http.Response{
		Status:     "200 OK",
		StatusCode: 200,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{"Cache-Control": {"max-age=3600"}},
		Body:       io.NopCloser(bytes.NewReader(tr.data)),
		Request:    r,
	}, nil
}

func portraitPNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func portraitRed(c color.RGBA) bool {
	return c.A > 200 && c.R > 180 && c.G < 100 && c.B < 100
}

func portraitRedBox(img *image.RGBA) (count, minX, minY, maxX, maxY int) {
	b := img.Bounds()
	minX, minY = b.Max.X, b.Max.Y
	maxX, maxY = -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if !portraitRed(color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), uint8(a >> 8)}) {
				continue
			}
			count++
			minX, maxX = min(minX, x), max(maxX, x)
			minY, maxY = min(minY, y), max(maxY, y)
		}
	}
	return count, minX, minY, maxX, maxY
}

func TestHeroPortraitImageFillsHex(t *testing.T) {
	netimage.SetClient(&http.Client{Transport: portraitTransport{data: portraitPNG(t, 32, 32, color.RGBA{255, 0, 0, 255})}})
	t.Cleanup(func() { netimage.SetClient(nil) })
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:    "瑟提",
			Picture: "https://portrait.test/fill.png",
			Price:   3,
			Size:    44,
		})
	}, 200, 200)
	var img *image.RGBA
	var count int
	deadline := time.Now().Add(2 * time.Second)
	for {
		tt.Frame()
		img = tt.Image()
		count, _, _, _, _ = portraitRedBox(img)
		if count > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if count == 0 {
		t.Fatalf("portrait picture never painted")
	}
	scale := float32(img.Bounds().Dx()) / 200
	innerW, innerH := float32(40)*scale, float32(47)*scale
	want := int(0.78 * 0.75 * innerW * innerH)
	if count < want {
		t.Fatalf("picture covers %d pixels, want at least %d (inner hex %vx%v at scale %v)", count, want, innerW, innerH, scale)
	}
	_, minX, minY, maxX, maxY := portraitRedBox(img)
	if got := float32(maxX-minX+1) + 4; got < innerW {
		t.Fatalf("picture width %v, want about inner width %v", float32(maxX-minX+1), innerW)
	}
	if got := float32(maxY-minY+1) + 4; got < innerH {
		t.Fatalf("picture height %v, want about inner height %v", float32(maxY-minY+1), innerH)
	}
	left, top := int((16+2)*scale), int((16+2)*scale)
	c := img.RGBAAt(left+1, top+1)
	if portraitRed(c) {
		t.Fatalf("picture shows outside the inner hex at its corner: %v", c)
	}
	if tt.HasExactText("瑟") {
		t.Fatalf("initial letter still shown with a picture, texts %q", tt.Texts())
	}
}

func portraitFrames(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	var count int
	deadline := time.Now().Add(2 * time.Second)
	for {
		tt.Frame()
		count, _, _, _, _ = portraitRedBox(tt.Image())
		if count > 0 || time.Now().After(deadline) {
			return count
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestHeroPortraitSmallImageFillsHex(t *testing.T) {
	netimage.SetClient(&http.Client{Transport: portraitTransport{data: portraitPNG(t, 32, 32, color.RGBA{255, 0, 0, 255})}})
	t.Cleanup(func() { netimage.SetClient(nil) })
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:    "纳尔",
			Picture: "https://portrait.test/small.png",
			Price:   3,
			Star:    2,
			Size:    28,
		})
	}, 200, 200)
	count := portraitFrames(t, tt)
	if count == 0 {
		t.Fatalf("small portrait picture never painted, texts %q", tt.Texts())
	}
	if tt.HasExactText("纳") {
		t.Fatalf("initial letter still shown with a picture, texts %q", tt.Texts())
	}
}

func TestHeroPortraitMidImageFillsHex(t *testing.T) {
	netimage.SetClient(&http.Client{Transport: portraitTransport{data: portraitPNG(t, 32, 32, color.RGBA{255, 0, 0, 255})}})
	t.Cleanup(func() { netimage.SetClient(nil) })
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:    "纳尔",
			Picture: "https://portrait.test/mid.png",
			Price:   3,
			Star:    2,
			Size:    30,
		})
	}, 200, 200)
	count := portraitFrames(t, tt)
	if count == 0 {
		t.Fatalf("mid portrait picture never painted, texts %q", tt.Texts())
	}
	if tt.HasExactText("纳") {
		t.Fatalf("initial letter still shown with a picture, texts %q", tt.Texts())
	}
}

func TestHeroPortraitInitialWhilePictureFails(t *testing.T) {
	netimage.SetClient(&http.Client{Transport: portraitTransport{err: errors.New("no picture")}})
	t.Cleanup(func() { netimage.SetClient(nil) })
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:    "瑟提",
			Picture: "https://portrait.test/broken.png",
			Price:   3,
			Size:    44,
		})
	}, 200, 200)
	tt.Frame()
	if !tt.HasExactText("瑟") {
		t.Fatalf("initial letter missing without a picture, texts %q", tt.Texts())
	}
	if count, _, _, _, _ := portraitRedBox(tt.Image()); count != 0 {
		t.Fatalf("painted %d red pixels without a picture", count)
	}
}
