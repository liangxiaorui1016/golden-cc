package components

import (
	"context"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	videoSectionTitle            = "视频讲解"
	videoCardWidth       float32 = 320
	videoCoverHeight     float32 = 180
	videoCardPadding     float32 = 8
	videoCardGap         float32 = 16
	videoPlaySize        float32 = 40
	videoPlayIcon                = "play"
	videoPlayPrefix              = "播放视频："
	videoPlayCountSuffix         = " 播放"
	videoCoverMaxSide            = 960
)

type VideoSectionProps struct {
	Kind   data.MediaKind
	Name   string
	Season *data.OfficialSeason
}

func VideoSection(props VideoSectionProps) {
	if props.Name == "" {
		return
	}
	load := newStatLoad(func(ctx context.Context) ([]data.VideoHit, error) {
		return data.SearchVideos(ctx, props.Kind, props.Name, props.Season)
	})
	ui.DynamicOn(func() *[]data.VideoHit { return load.loaded() }, func(videos *[]data.VideoHit) {
		if videos == nil || len(*videos) == 0 {
			return
		}
		videoSectionList(*videos, statMediaAccent(props.Kind))
	})
}

func statMediaAccent(kind data.MediaKind) s.Color {
	switch kind {
	case data.MediaEquip:
		return statKindAccent(data.StatsEquip)
	case data.MediaHex:
		return statKindAccent(data.StatsHex)
	}
	return statKindAccent(data.StatsTrait)
}

func videoSectionList(videos []data.VideoHit, accent s.Color) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
		SectionHeader(SectionHeaderProps{Title: videoSectionTitle, Accent: accent})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Align(s.Start), s.Gap(videoCardGap))).Children(func() {
			for _, video := range videos {
				videoCard(video)
			}
		})
	})
}

func videoCard(video data.VideoHit) ui.Element {
	return ui.Column().Style(s.Of(
		s.Width(videoCardWidth),
		s.NoShrink(true),
		s.Gap(8),
		s.Padding(videoCardPadding),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
	)).Label(videoPlayPrefix + video.Title).OnClick(func() {
		videoOpen(video)
	}).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill),
			s.Height(videoCoverHeight),
			s.Radius(12),
			s.Overflow(s.Clip),
			s.Position(s.Relative),
			s.Background(s.Palette.SurfaceHover),
		)).Children(func() {
			if video.Cover != "" {
				netimage.Image(video.Cover, netimage.Options{
					Placeholder: s.Palette.SurfaceHover,
					Fit:         ui.Cover,
					MaxSide:     videoCoverMaxSide,
				}).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
			}
			ui.Row().Style(s.Of(
				s.Position(s.Absolute),
				s.Left(0),
				s.Right(0),
				s.Top(0),
				s.Bottom(0),
				s.Align(s.Center),
				s.Justify(s.Center),
			)).Children(func() {
				ui.Box().Style(s.Of(
					s.Width(videoPlaySize),
					s.Height(videoPlaySize),
					s.Radius(videoPlaySize/2),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(s.Palette.Surface.Alpha(0.9)),
				)).Children(func() {
					ui.Icon(icon.Must(videoPlayIcon)).Style(s.Of(
						s.Width(16),
						s.Height(16),
						s.TextColor(s.Palette.Text),
					))
				})
			})
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4), s.Padding(0, 4, 4, 4))).Children(func() {
			ui.Text(video.Title).Style(s.Of(
				s.Width(s.Fill),
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.MaxLines(2),
			))
			ui.Text(videoMeta(video)).Style(s.Of(
				s.Width(s.Fill),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
	})
}

func videoMeta(video data.VideoHit) string {
	playCount := float64(video.PlayCount)
	return video.Author + " · " + FormatCompact(&playCount) + videoPlayCountSuffix
}

func videoOpen(video data.VideoHit) {
	url := video.PageURL
	if url == "" && video.BVID != "" {
		url = "https://www.bilibili.com/video/" + video.BVID + "/"
	}
	if url == "" {
		return
	}
	ui.Current().OpenURL(url)
}
