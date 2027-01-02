package components

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type StatDetailRow struct {
	Name         string
	Picture      string
	Icon         string
	EntityID     string
	AvgPlacement *float64
	Top4Rate     *float64
	PlayRate     *float64
}

func StatRowFromEquip(row data.EquipStatsRow) StatDetailRow {
	return StatDetailRow{
		Name:         row.Name,
		Picture:      row.Picture,
		EntityID:     string(row.EquipID),
		AvgPlacement: row.AvgPlacement.Ptr(),
		Top4Rate:     row.Top4Rate.Ptr(),
		PlayRate:     row.PlayRate.Ptr(),
	}
}

func StatRowFromHex(row data.HexStatsRow) StatDetailRow {
	return StatDetailRow{
		Name:         row.Name,
		Icon:         row.Icon,
		EntityID:     string(row.HexID),
		AvgPlacement: row.AvgPlacement.Ptr(),
		Top4Rate:     row.Top4Rate.Ptr(),
		PlayRate:     row.PlayRate.Ptr(),
	}
}

func StatRowFromTrait(row data.TraitStatsRow) StatDetailRow {
	return StatDetailRow{
		Name:         row.Name,
		Picture:      row.Picture,
		EntityID:     string(row.TraitID),
		AvgPlacement: row.AvgPlacement.Ptr(),
		Top4Rate:     row.Top4Rate.Ptr(),
		PlayRate:     row.PlayRate.Ptr(),
	}
}

type StatsPreviewProps struct {
	Kind   data.StatsKind
	Row    StatDetailRow
	Season *data.OfficialSeason
	Size   float32
}

func statsPreviewMeta(props StatsPreviewProps) (string, string) {
	switch props.Kind {
	case data.StatsEquip:
		entry := data.EquipEntry(props.Season, props.Row.EntityID, props.Row.Name)
		typeText := entry.Text("type")
		if typeText == "" {
			typeText = "装备"
		}
		return typeText, data.EquipDescription(entry)
	case data.StatsHex:
		entry := data.HexEntry(props.Season, props.Row.EntityID, props.Row.Name)
		if statDetailTft() {
			label := data.TftHexQuality(props.Season, props.Row.EntityID, props.Row.Name)
			if label == "" {
				label = statDetailHexTft
			}
			return label, data.HexDescription(entry)
		}
		level := entry.Text("level")
		if level == "" {
			level = "海克斯"
		} else {
			level = "强化等级 " + level
		}
		return level, data.HexDescription(entry)
	}
	rows := data.TraitTierEntries(props.Season, props.Row.EntityID, props.Row.Name)
	category := "羁绊"
	if len(rows) > 0 {
		if numList := rows[0].Text("numList"); numList != "" {
			category = "激活档位 " + strings.Join(strings.Split(numList, "|"), " / ")
		}
	}
	return category, data.TraitDescription(rows)
}

func StatsPreview(props StatsPreviewProps) ui.Element {
	size := props.Size
	if size <= 0 {
		size = 52
	}
	meta, description := statsPreviewMeta(props)
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(10))).Children(func() {
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(12))).Children(func() {
			switch props.Kind {
			case data.StatsEquip:
				GameIcon(IconProps{Name: props.Row.Name, Picture: props.Row.Picture, Size: size})
			case data.StatsHex:
				GameIcon(IconProps{Name: props.Row.Name, Picture: props.Row.Icon, Size: size})
			default:
				TraitIcon(IconProps{Name: props.Row.Name, Picture: props.Row.Picture, Size: size})
			}
			ui.Column().Style(s.Of(s.Grow(1), s.Gap(2))).Children(func() {
				ui.Text(props.Row.Name).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				ui.Text(meta).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			})
		})
		if text := data.ShortenText(description, 72); text != "" || props.Kind != data.StatsHex || !statDetailTft() {
			ui.Text(firstNonEmpty(text, "暂无说明")).Style(s.Of(
				s.Width(s.Fill),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		}
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Gap(8),
			s.PaddingTop(8),
			s.BorderWidth(s.Pad(1, 0, 0, 0)),
			s.BorderColor(s.Palette.Border),
		)).Children(func() {
			statsPreviewMetric("均排", FormatNumber(props.Row.AvgPlacement))
			statsPreviewMetric("前四", FormatPercent(props.Row.Top4Rate))
			statsPreviewMetric("登场", FormatPlayRate(props.Row.PlayRate))
		})
	})
}

func statsPreviewMetric(label, value string) {
	ui.Column().Style(s.Of(s.Grow(1), s.Gap(2))).Children(func() {
		ui.Text(label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		ui.Text(value).Style(s.Of(
			s.FontSize(14),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.Text),
		))
	})
}
