package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	newsListTitle       = "公告"
	newsListEyebrow     = "版本与活动"
	newsListWaiting     = "正在读取公告…"
	newsListSearchHint  = "搜索公告标题…"
	newsListSearchLabel = "搜索公告"
	newsListFailTitle   = "公告加载失败"
	newsListEmptyTitle  = "没有匹配的公告"
	newsListEmptyHint   = "换一个关键词，或清空搜索框。"
	newsListEmptyAction = "清空搜索"
	newsListRefresh     = "刷新"
	newsListCountTail   = " 条"
	newsListUpdatedPre  = "更新于 "
	newsListRowLabel    = "查看公告"
	newsListLimit       = 30
	newsListDateWidth   = 80
	newsListRadius      = 999
	newsListKindVersion = "版本更新"
	newsListKindFix     = "问题修复"
	newsListKindEvent   = "活动"
)

type newsListKey struct {
	Result *data.OfficialNewsResult
	Err    error
	Query  string
}

func newsBadgeKind(label string) string {
	switch {
	case strings.HasPrefix(label, newsListKindVersion):
		return "version"
	case label == newsListKindFix:
		return "fix"
	case label == newsListKindEvent:
		return "event"
	}
	return "notice"
}

func newsBadge(title string) ui.Element {
	label := homeNewsBadge(title)
	kind := newsBadgeKind(label)
	tone := s.Palette.TextMuted
	border := s.Palette.Border
	switch kind {
	case "version":
		tone = app.Tokens.Chart[1]
		border = tone.Alpha(0.4)
	case "fix":
		tone = app.Tokens.Up
		border = tone.Alpha(0.4)
	case "event":
		tone = app.Tokens.Gold
		border = tone.Alpha(0.4)
	}
	background := tone.Alpha(0.1)
	if kind == "notice" {
		background = s.Palette.SurfaceHover
	}
	return ui.Text(label).Style(s.Of(
		s.NoShrink(true),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.SingleLine(true),
		s.Padding(2, 8),
		s.Radius(newsListRadius),
		s.TextColor(tone),
		s.Background(background),
		s.BorderWidth(1),
		s.BorderColor(border),
	))
}

func newsStamp(item data.OfficialNewsItem) string {
	if item.PublishTime != "" {
		return item.PublishTime
	}
	return item.Created
}

func newsClock(value string) string {
	short := components.TimeShort(value)
	if len(short) < 16 {
		return short
	}
	return short[11:16]
}

func newsListItems(current newsListKey) []data.OfficialNewsItem {
	if current.Result == nil {
		return nil
	}
	query := strings.ToLower(strings.TrimSpace(current.Query))
	if query == "" {
		return current.Result.Items
	}
	out := make([]data.OfficialNewsItem, 0, len(current.Result.Items))
	for _, item := range current.Result.Items {
		if strings.Contains(strings.ToLower(item.Title), query) {
			out = append(out, item)
		}
	}
	return out
}

func newsListSubtitle(current newsListKey) string {
	if current.Err != nil || current.Result == nil {
		return newsListWaiting
	}
	total := len(current.Result.Items)
	if current.Result.Total != nil {
		total = int(*current.Result.Total)
	}
	return strconv.Itoa(total) + newsListCountTail
}

func newsListMeta(current newsListKey) string {
	if current.Err != nil || current.Result == nil {
		return ""
	}
	return newsListUpdatedPre + clockShort()
}

func newsListRow(item data.OfficialNewsItem, last bool, a *app.App) ui.Element {
	stamp := newsStamp(item)
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(12, 16),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	}
	if !last {
		attrs = append(attrs, s.BorderWidth(s.Pad(0, 0, 1, 0)), s.BorderColor(s.Palette.Border))
	}
	return ui.Row().Style(s.Of(attrs...)).Label(newsListRowLabel + item.Title).OnClick(func() {
		a.OpenNews(item.ID, item.Title)
	}).Children(func() {
		ui.Column().Style(s.Of(s.Width(newsListDateWidth), s.NoShrink(true), s.Gap(2))).Children(func() {
			ui.Text(components.DateShort(stamp)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
			ui.Text(newsClock(stamp)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
		newsBadge(item.Title)
		ui.Text(item.Title).Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.FontSize(14),
			s.FontWeight(s.Medium),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		ui.Icon(icon.Must("chevron-right")).Style(s.Of(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func newsListBody(current newsListKey, a *app.App, reload func(), clear func()) {
	ui.Show(func() bool { return current.Err != nil }, func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
			pageAlert(newsListFailTitle, current.Err, reload)
		})
	}, func() {
		if current.Result == nil {
			components.LoadingRows(0)
			return
		}
		items := newsListItems(current)
		if len(items) == 0 {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Grow(1),
				s.Align(s.Center),
				s.Justify(s.Center),
			)).Children(func() {
				feedback.EmptyState("search", newsListEmptyTitle, newsListEmptyHint, newsListEmptyAction, clear)
			})
			return
		}
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 24, 24))).Children(func() {
				components.Panel(components.PanelProps{
					Extra: []s.Attr{s.Overflow(s.Clip), s.Gap(0)},
					Children: func() {
						for index, item := range items {
							newsListRow(item, index == len(items)-1, a)
						}
					},
				})
			})
		})
	})
}

func NewsList(a *app.App) ui.Element {
	query := ui.NewSignal("")
	news := newResource(func(ctx context.Context) (data.OfficialNewsResult, error) {
		return data.FetchOfficialNews(ctx, 0, newsListLimit)
	})
	state := func() newsListKey {
		return newsListKey{Result: news.loaded(), Err: news.failed(), Query: query.Get()}
	}
	clear := func() { query.Set("") }
	return components.PageEnter(func() {
		ui.DynamicOn(state, func(current newsListKey) {
			components.PageHeader(components.Head{
				Title:    newsListTitle,
				Eyebrow:  newsListEyebrow,
				Subtitle: newsListSubtitle(current),
				Meta:     newsListMeta(current),
			})
		})
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Justify(s.End),
			s.Padding(0, 24, 0, 24),
		)).Children(func() {
			button.Ghost(newsListRefresh, news.reload)
		})
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(8),
			s.Padding(12, 24, 0, 24),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(192))).Children(func() {
				ui.SearchField(query).Placeholder(newsListSearchHint).Label(newsListSearchLabel)
			})
		})
		ui.DynamicOn(state, func(current newsListKey) {
			newsListBody(current, a, news.reload, clear)
		})
	})
}
