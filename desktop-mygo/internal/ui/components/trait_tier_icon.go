package components

import (
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

type TraitTone string

const (
	TraitBronze    TraitTone = "bronze"
	TraitSilver    TraitTone = "silver"
	TraitGold      TraitTone = "gold"
	TraitPrismatic TraitTone = "prismatic"
)

type TraitTierAssets struct {
	Bronze    []byte
	Silver    []byte
	Gold      []byte
	Prismatic []byte
}

var (
	traitAssetsMu sync.RWMutex
	traitAssets   TraitTierAssets
	traitBitmaps  = map[TraitTone]*ui.Bitmap{}
)

func SetTraitTierAssets(assets TraitTierAssets) {
	traitAssetsMu.Lock()
	traitAssets = assets
	traitBitmaps = map[TraitTone]*ui.Bitmap{}
	traitAssetsMu.Unlock()
}

func traitBitmap(tone TraitTone) *ui.Bitmap {
	traitAssetsMu.RLock()
	cached := traitBitmaps[tone]
	assets := traitAssets
	traitAssetsMu.RUnlock()
	if cached != nil {
		return cached
	}
	var data []byte
	switch tone {
	case TraitBronze:
		data = assets.Bronze
	case TraitSilver:
		data = assets.Silver
	case TraitGold:
		data = assets.Gold
	case TraitPrismatic:
		data = assets.Prismatic
	}
	if len(data) == 0 {
		return nil
	}
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	traitAssetsMu.Lock()
	traitBitmaps[tone] = bitmap
	traitAssetsMu.Unlock()
	return bitmap
}

func TraitTierTone(color string) TraitTone {
	switch strings.TrimSpace(color) {
	case "1":
		return TraitBronze
	case "2":
		return TraitSilver
	case "3":
		return TraitGold
	}
	return TraitPrismatic
}

func TraitTierLabel(color string) string {
	switch TraitTierTone(color) {
	case TraitBronze:
		return "青铜"
	case TraitSilver:
		return "白银"
	case TraitGold:
		return "黄金"
	}
	return "棱彩"
}

func traitToneColor(tone TraitTone) s.Color {
	switch tone {
	case TraitBronze:
		return app.Tokens.Bronze
	case TraitSilver:
		return app.Tokens.Silver
	case TraitGold:
		return app.Tokens.Gold
	}
	return app.Tokens.Prismatic
}

func traitToneInk(tone TraitTone) s.Color {
	if tone == TraitPrismatic {
		return app.Tokens.Hero.From
	}
	return app.Tokens.Hero.Foreground
}

type TraitTierIconProps struct {
	Threshold string
	Color     string
	Size      float32
}

func TraitTierIcon(props TraitTierIconProps) ui.Element {
	height := props.Size
	if height <= 0 {
		height = 40
	}
	width := round(height * 0.875)
	tone := TraitTierTone(props.Color)
	label := TraitTierLabel(props.Color) + "档"
	return ui.Box().Style(s.Of(
		s.Width(width),
		s.Height(height),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Position(s.Relative),
	)).Label(label).Draw(func(p *ui.Painter, r ui.Rect) {
		if bitmap := traitBitmap(tone); bitmap != nil {
			return
		}
		p.FillPath(badgePath(r.X, r.Y, r.W, r.H), traitToneColor(tone).Alpha(0.22))
		p.StrokePath(badgePath(r.X, r.Y, r.W, r.H), 1, traitToneColor(tone))
	}).Children(func() {
		if bitmap := traitBitmap(tone); bitmap != nil {
			ui.Image(bitmap).Fit(ui.Contain).Style(s.Of(
				s.Position(s.Absolute),
				s.Left(0),
				s.Top(0),
				s.Width(width),
				s.Height(height),
			))
		}
		ui.Text(props.Threshold).Style(
			s.FontSize(14),
			s.FontWeight(s.Semibold),
			s.TextColor(traitToneInk(tone)),
			s.SingleLine(true),
		)
	})
}
