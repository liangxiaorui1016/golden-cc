package pages

import (
	"context"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	newsDetailTitle     = "公告"
	newsDetailBackLabel = "返回公告"
	newsDetailWaiting   = "读取公告正文…"
	newsDetailLoading   = "正在读取公告正文…"
	newsDetailFailTitle = "公告正文加载失败"
	newsDetailNoText    = "这份公告没有可读取的文本内容。"
	newsDetailWidth     = 672
	newsDetailBodyWidth = 15
	newsDetailLineHigh  = 1.6
)

type newsDetailKey struct {
	Detail *data.OfficialNewsDetail
	Err    error
}

func newsDetailParagraphs(text string) []string {
	out := make([]string, 0, 8)
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func newsDetailHeader(current newsDetailKey, title string, back func()) ui.Element {
	name := title
	meta := newsDetailWaiting
	if current.Detail != nil {
		if current.Detail.Title != "" {
			name = current.Detail.Title
		}
		stamp := current.Detail.PublishTime
		if stamp == "" {
			stamp = current.Detail.Created
		}
		meta = components.TimeShort(stamp)
	}
	if name == "" {
		name = newsDetailTitle
	}
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(16, 24, 16, 24),
		s.BorderWidth(s.Pad(0, 0, 1, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		button.IconButton(newsDetailBackLabel, "chevron-left", back)
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(name).Style(s.Of(
				s.FontSize(20),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(meta).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
		})
	})
}

func newsDetailBody(current newsDetailKey, reload func()) {
	ui.Show(func() bool { return current.Err != nil }, func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(16, 24, 0, 24))).Children(func() {
			pageAlert(newsDetailFailTitle, current.Err, reload)
		})
	}, func() {
		if current.Detail == nil {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Grow(1),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Gap(12),
			)).Children(func() {
				feedback.Spin(newsDetailLoading, feedback.SpinOptions{Size: feedback.SpinLarge})
				ui.Text(newsDetailLoading).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
			})
			return
		}
		paragraphs := newsDetailParagraphs(current.Detail.Text)
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Padding(16, 24, 24, 24))).Children(func() {
				ui.Column().Style(s.Of(
					s.MaxWidth(newsDetailWidth),
					s.Gap(12),
					s.Padding(24),
					s.Radius(16),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Surface),
				)).Children(func() {
					if len(paragraphs) == 0 {
						ui.Text(newsDetailNoText).Style(s.Of(
							s.FontSize(14),
							s.TextColor(s.Palette.TextMuted),
						))
						return
					}
					for _, line := range paragraphs {
						ui.Text(line).Style(s.Of(
							s.FontSize(newsDetailBodyWidth),
							s.LineHeight(newsDetailLineHigh),
							s.TextColor(s.Palette.Text),
						))
					}
				})
			})
		})
	})
}

func NewsDetail(a *app.App) ui.Element {
	route := a.Current()
	docID := route.DocID
	title := route.Title
	detail := newResource(func(ctx context.Context) (data.OfficialNewsDetail, error) {
		return data.FetchOfficialNewsDetail(ctx, docID)
	})
	state := func() newsDetailKey {
		return newsDetailKey{Detail: detail.loaded(), Err: detail.failed()}
	}
	return components.PageEnter(func() {
		ui.DynamicOn(state, func(current newsDetailKey) {
			newsDetailHeader(current, title, a.News)
		})
		ui.DynamicOn(state, func(current newsDetailKey) {
			newsDetailBody(current, detail.reload)
		})
	})
}
