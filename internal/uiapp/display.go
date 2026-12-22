package uiapp

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"ytdlr/internal/ytdl"
)

func (a *App) displaySection(c *ui.Context, p *palette) {
	if a.result == nil {
		if !a.fetching {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Text(c, "Paste a YouTube video or Shorts URL and click Fetch.").
					TextColor(p.textMuted).
					FontSize(14)
			})
		}
		return
	}

	sb := ui.ScrollbarStyle{
		TrackWidth: 12,
		ThumbWidth: 5,
		Radius:     3,
		MinLength:  28,
		Track:      ui.RGBA(0, 0, 0, 0),
		Thumb:      ui.RGBA(154, 165, 206, 0.30),
		Hover:      ui.RGBA(154, 165, 206, 0.55),
		Active:     p.primary,
	}
	if !a.darkMode {
		sb.Thumb = ui.RGBA(84, 91, 112, 0.30)
		sb.Hover = ui.RGBA(84, 91, 112, 0.55)
	}

	ui.Scroll(c).Fill().ScrollbarStyle(sb).Children(func() {
		ui.Column(c).
			FillWidth().
			Gap(12).
			Padding(0, 14, 0, 0).
			Children(func() {
				a.overviewCard(c, p, a.result)
				a.descriptionCard(c, p, a.result.Description)
				a.formatsSection(c, p, a.result)

				ui.Row(c).FillWidth().Height(90)
			})
	})
}

func (a *App) overviewCard(c *ui.Context, p *palette, res *ytdl.Result) {
	ui.Row(c).
		FillWidth().
		Padding(12).
		Gap(14).
		Radius(7).
		BorderWidth(1).
		BorderColor(p.border).
		Background(p.subCardBg).
		Children(func() {
			if a.thumb != nil {
				ui.Image(c, a.thumb).
					MaxWidth(240).
					Radius(6).
					BorderWidth(2).
					BorderColor(p.imgBorder)
			}

			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, res.Title).FontSize(17).FontWeight(700).TextColor(p.textMain)
				ui.Text(c, res.Uploader).FontSize(14).FontWeight(600).TextColor(p.brandBlue)

				parts := []string{res.DurationText}
				if res.ViewsText != "" {
					parts = append(parts, res.ViewsText)
				}
				if res.UploadDate != "" {
					parts = append(parts, res.UploadDate)
				}
				ui.Text(c, strings.Join(parts, "  •  ")).FontSize(13).TextColor(p.textMuted)
			})
		})
}

func (a *App) descriptionCard(c *ui.Context, p *palette, desc string) {
	ui.Column(c).
		FillWidth().
		Radius(7).
		BorderWidth(1).
		BorderColor(p.border).
		Background(p.subCardBg).
		Children(func() {
			ui.Row(c).FillWidth().Height(3).Radius(7).Background(p.brandPink)

			ui.Column(c).FillWidth().Padding(12, 14).Gap(8).Children(func() {
				ui.Row(c).FillWidth().Gap(8).Children(func() {
					ui.Text(c, "DESCRIPTION").
						FontSize(11).
						FontWeight(800).
						TextColor(p.brandPink)
					ui.Text(c, "Video details & links").
						FontSize(11).
						TextColor(p.textMuted)
				})

				ui.Row(c).FillWidth().Height(1).Background(p.divider)

				ui.Text(c, desc).
					FontSize(13).
					TextColor(p.textMain)
			})
		})
}

func (a *App) formatsSection(c *ui.Context, p *palette, res *ytdl.Result) {
	maxRows := len(res.VideoFormats)
	if len(res.AudioFormats) > maxRows {
		maxRows = len(res.AudioFormats)
	}

	ui.Row(c).FillWidth().Gap(12).Children(func() {
		a.formatColumn(c, p, "Video Qualities", res.VideoFormats, maxRows)
		a.formatColumn(c, p, "Audio Streams", res.AudioFormats, maxRows)
	})
}

func (a *App) formatColumn(c *ui.Context, p *palette, heading string, items []ytdl.QualityItem, targetRows int) {
	ui.Column(c).
		FillWidth().
		Padding(12).
		Gap(10).
		Radius(7).
		BorderWidth(1).
		BorderColor(p.border).
		Background(p.subCardBg).
		Children(func() {
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				ui.Text(c, heading).FontSize(13).FontWeight(700).TextColor(p.textMain)

				ui.Row(c).
					Padding(2, 7).
					Radius(10).
					Background(p.countBg).
					Children(func() {
						ui.Text(c, fmt.Sprintf("%d", len(items))).
							FontSize(11).
							FontWeight(700).
							TextColor(p.textMuted)
					})
			})

			ui.Row(c).FillWidth().Height(1).Background(p.divider)

			if len(items) == 0 {
				ui.Text(c, "No direct streams found").FontSize(12).TextColor(p.textMuted)
				return
			}

			ui.Column(c).FillWidth().Gap(7).Children(func() {
				for _, item := range items {
					a.formatRow(c, p, item)
				}

				for i := len(items); i < targetRows; i++ {
					ui.Row(c).FillWidth().Height(38)
				}
			})
		})
}

func (a *App) formatRow(c *ui.Context, p *palette, item ytdl.QualityItem) {
	it := item

	row := ui.Row(c).
		FillWidth().
		Height(38).
		Padding(0, 10).
		Radius(5).
		BorderWidth(1).
		BorderColor(p.border).
		Background(p.rowBg).
		Gap(10).
		Cursor(ui.CursorPointer)

	if !a.downloading {
		if row.Pressed() {
			row.Background(p.rowPress)
		} else if row.Hovered() {
			row.Background(p.rowHover)
		}
	}

	row.Children(func() {
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, it.Label).FontSize(13).FontWeight(700).TextColor(p.textMain)
			ui.Text(c, it.Meta).FontSize(12).TextColor(p.textMuted)
		})

		badgeText, badgeBg, badgeFg := "Video", p.badgeMuxedBg, p.badgeMuxedFg
		if it.IsAudio {
			badgeText, badgeBg, badgeFg = "Audio", p.badgeAudioBg, p.badgeAudioFg
		}

		ui.Row(c).
			Width(58).
			Center().
			Padding(2, 6).
			Radius(4).
			Background(badgeBg).
			Children(func() {
				ui.Text(c, badgeText).FontSize(11).FontWeight(700).TextColor(badgeFg)
			})

		btn := ui.Button(c, "Save").
			BorderWidth(0).
			Radius(4).
			Padding(5, 12).
			FontSize(12).
			FontWeight(700).
			TextColor(p.onAccent).
			Cursor(ui.CursorPointer)

		if a.downloading {
			btn.Disabled(true)
		}

		switch {
		case btn.Pressed():
			btn.Background(p.primaryPrs)
		case btn.Hovered():
			btn.Background(p.primaryHov)
		default:
			btn.Background(p.primary)
		}

		if btn.Clicked() {
			a.StartDownload(it)
		}
	})
}
