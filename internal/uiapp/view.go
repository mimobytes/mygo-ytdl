package uiapp

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"ytdlr/internal/ytdl"
)

func (a *App) MainView(c *ui.Context) {
	if a.darkMode {
		c.SetTheme(ui.DarkTheme())
	} else {
		c.SetTheme(ui.LightTheme())
	}

	p := a.pal()

	ui.Column(c).Fill().Padding(15).Gap(10).Children(func() {
		a.headerSection(c, p)

		ui.Column(c).
			Fill().
			Padding(15).
			Radius(8).
			BorderWidth(1).
			Gap(12).
			BorderColor(p.border).
			Background(p.cardBg).
			Children(func() {
				a.inputSection(c, p)
				a.progressSection(c, p)
				a.statusSection(c, p)
				a.displaySection(c, p)
			})
	})
}

func (a *App) headerSection(c *ui.Context, p *palette) {
	ui.Row(c).
		FillWidth().
		Padding(14, 16).
		Radius(8).
		BorderWidth(1).
		BorderColor(p.border).
		Background(p.cardBg).
		Gap(10).
		Children(func() {
			ui.Row(c).Width(84)

			ui.Column(c).FillWidth().Center().Children(func() {
				ui.Row(c).Gap(5).FontWeight(800).FontSize(26).Children(func() {
					ui.Text(c, "Youtube").TextColor(p.brandPink)
					ui.Text(c, "Downloader").TextColor(p.textMain)
				})
				ui.Row(c).Gap(5).FontSize(13).FontWeight(600).Children(func() {
					ui.Text(c, "Built By:").TextColor(p.brandBlue)
					ui.Text(c, "github.com/mimobytes").TextColor(p.textMuted)
				})
			})

			label := "Light"
			if !a.darkMode {
				label = "Dark"
			}
			toggle := ui.Button(c, label).
				Width(84).
				BorderWidth(1).
				BorderColor(p.border).
				Radius(6).
				Padding(6, 12).
				FontSize(12).
				FontWeight(700).
				TextColor(p.textMain).
				Cursor(ui.CursorPointer)

			if toggle.Hovered() || toggle.Pressed() {
				toggle.Background(p.toggleHov)
			} else {
				toggle.Background(p.toggleBg)
			}

			if toggle.Clicked() {
				a.ToggleTheme()
			}
		})
}

func (a *App) inputSection(c *ui.Context, p *palette) {
	ui.Row(c).Gap(10).Children(func() {
		linkInput := ui.TextInput(c, &a.link).
			FillWidth().
			Placeholder("Enter a valid YouTube Video/Shorts Link").
			BorderWidth(1).
			BorderColor(p.border).
			Radius(6).
			Padding(10).
			CaretColor(p.caret).
			CaretWidth(2).
			FontWeight(600)

		validURL := ytdl.IsYouTubeURL(a.link)
		if strings.TrimSpace(a.link) != "" && !validURL {
			linkInput.TextColor(p.error)
		}

		btnLabel := "Fetch"
		if a.fetching {
			btnLabel = "Fetching..."
		}

		fetchButton := ui.Button(c, btnLabel).
			BorderWidth(0).
			Radius(6).
			Padding(10).
			FontWeight(700).
			TextColor(p.onAccent).
			WidthPercent(18).
			Cursor(ui.CursorPointer)

		switch {
		case fetchButton.Pressed() || a.fetching:
			fetchButton.Background(p.primaryPrs)
		case fetchButton.Hovered():
			fetchButton.Background(p.primaryHov)
		default:
			fetchButton.Background(p.primary)
		}

		if !validURL || a.fetching || a.downloading {
			fetchButton.Disabled(true)
		}

		if fetchButton.Clicked() {
			a.StartFetch()
		}
	})
}

func (a *App) progressSection(c *ui.Context, p *palette) {
	if !a.downloading {
		return
	}

	ui.Column(c).
		FillWidth().
		Padding(12).
		Gap(8).
		Radius(7).
		BorderWidth(1).
		BorderColor(p.border).
		Background(p.subCardBg).
		Children(func() {
			ui.Row(c).FillWidth().Gap(10).Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					ui.Text(c, fmt.Sprintf("%s  •  %s", a.dlLabel, a.dlProgress.Phase)).
						FontSize(13).
						FontWeight(700).
						TextColor(p.textMain)

					meta := fmt.Sprintf("%.1f%%", a.dlProgress.Percent)
					if a.dlProgress.Speed != "" {
						meta += "  •  " + a.dlProgress.Speed
					}
					if a.dlProgress.ETA != "" {
						meta += "  •  " + a.dlProgress.ETA
					}
					ui.Text(c, meta).FontSize(12).TextColor(p.textMuted)
				})

				cancelBtn := ui.Button(c, "Cancel").
					BorderWidth(0).
					Radius(5).
					Padding(6, 14).
					FontSize(12).
					FontWeight(700).
					TextColor(p.onAccent).
					Cursor(ui.CursorPointer)

				switch {
				case cancelBtn.Pressed():
					cancelBtn.Background(p.dangerPrs)
				case cancelBtn.Hovered():
					cancelBtn.Background(p.dangerHov)
				default:
					cancelBtn.Background(p.danger)
				}

				if cancelBtn.Clicked() {
					a.CancelDownload()
				}
			})

			pct := float32(a.dlProgress.Percent)
			if pct < 0 {
				pct = 0
			}
			if pct > 100 {
				pct = 100
			}

			ui.Row(c).
				FillWidth().
				Height(8).
				Radius(4).
				Background(p.trackBg).
				Children(func() {
					if pct > 0 {
						ui.Row(c).
							WidthPercent(pct).
							Height(8).
							Radius(4).
							Background(p.primary)
					}
				})
		})
}

func (a *App) statusSection(c *ui.Context, p *palette) {
	if a.errorMsg != "" {
		ui.Text(c, a.errorMsg).TextColor(p.error).FontSize(13).FontWeight(600)
		return
	}
	if a.status != "" && !a.downloading {
		ui.Text(c, a.status).TextColor(p.success).FontSize(13).FontWeight(600)
	}
}
