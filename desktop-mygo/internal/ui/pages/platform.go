package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	pendingEyebrow = app.PlatformLabelTft
	pendingText    = "云顶之弈的数据还在接入，先切回金铲铲之战查看"
)

func platformLocal(r app.Route) bool {
	switch r.Name {
	case app.NavSettings, app.NavAbout, app.NavFavorites, app.NavAiSkills, app.NavAiSkill, app.NavAiMcp:
		return true
	}
	return false
}

func PlatformPending(p app.Platform, r app.Route) bool {
	if p != app.PlatformTft {
		return false
	}
	return !platformLocal(r)
}

func PlatformPlaceholder(r app.Route) ui.Element {
	title := r.Title
	if title == "" {
		title = app.NavLabel(app.NavKey(r))
	}
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: title, Eyebrow: pendingEyebrow})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 24, 24))).Children(func() {
				components.EmptyHint(components.EmptyHintProps{Text: pendingText})
			})
		})
	})
}
