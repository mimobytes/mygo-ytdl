package uiapp

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"ytdlr/internal/ytdl"
)

type App struct {
	win *mygo.Window

	darkMode bool

	link     string
	fetching bool
	status   string
	errorMsg string

	picking        bool
	lastDir        string
	downloading    bool
	dlLabel        string
	dlProgress     ytdl.DownloadProgress
	cancelDownload context.CancelFunc
	dlCacheDir     string

	result *ytdl.Result
	thumb  ui.ImageSource

	cancelFetch context.CancelFunc
}

func New() *App {
	return &App{
		darkMode: true,
	}
}

func (a *App) SetWindow(w *mygo.Window) {
	a.win = w
}

func (a *App) ToggleTheme() {
	a.darkMode = !a.darkMode
}

func (a *App) Cleanup() {
	if a.cancelFetch != nil {
		a.cancelFetch()
		a.cancelFetch = nil
	}
	if a.cancelDownload != nil {
		a.cancelDownload()
		a.cancelDownload = nil
	}
	if a.dlCacheDir != "" {
		_ = os.RemoveAll(a.dlCacheDir)
		a.dlCacheDir = ""
	}
}

func (a *App) updateUI(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	fn()
}

func (a *App) OpenDownload(item ytdl.QualityItem) {
	if a.downloading || a.picking {
		return
	}
	if err := ytdl.OpenURL(item.URL); err != nil {
		a.errorMsg = "Could not open browser: " + err.Error()
		a.status = ""
		return
	}
	a.errorMsg = ""
	a.status = "Opened " + item.Label + " in browser"
}

func (a *App) CancelDownload() {
	if !a.downloading {
		return
	}
	if a.cancelDownload != nil {
		a.cancelDownload()
		a.cancelDownload = nil
	}
	if a.dlCacheDir != "" {
		_ = os.RemoveAll(a.dlCacheDir)
		a.dlCacheDir = ""
	}
	a.downloading = false
	a.dlLabel = ""
	a.dlProgress = ytdl.DownloadProgress{}
	a.errorMsg = ""
	a.status = "Download cancelled and cache deleted"
}

func (a *App) StartDownload(item ytdl.QualityItem) {
	if a.downloading || a.picking || a.result == nil {
		return
	}

	pageURL := strings.TrimSpace(a.link)
	defaultDir := a.lastDir
	if defaultDir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			defaultDir = home
		}
	}

	a.picking = true
	a.errorMsg = ""

	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:            a.win,
			Title:             "Select download folder",
			DefaultPath:       defaultDir,
			ButtonLabel:       "Save Here",
			Directory:         true,
			CreateDirectories: true,
		})
		if err != nil {
			a.updateUI(func() {
				a.picking = false
				a.errorMsg = "Could not open folder picker: " + err.Error()
			})
			return
		}
		if len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
			a.updateUI(func() {
				a.picking = false
			})
			return
		}

		outDir := paths[0]
		cacheDir := filepath.Join(os.TempDir(), fmt.Sprintf("ytdlr-dl-%d", time.Now().UnixNano()))
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()

		a.updateUI(func() {
			a.picking = false
			a.lastDir = outDir
			a.downloading = true
			a.dlLabel = item.Label
			a.dlCacheDir = cacheDir
			a.cancelDownload = cancel
			a.dlProgress = ytdl.DownloadProgress{
				Percent: 0,
				Phase:   "Starting download...",
			}
			a.errorMsg = ""
			a.status = ""
		})

		savedPath, err := ytdl.DownloadMuxed(ctx, pageURL, item, outDir, cacheDir, func(p ytdl.DownloadProgress) {
			a.updateUI(func() {
				if a.dlCacheDir != cacheDir || !a.downloading || ctx.Err() != nil {
					return
				}
				a.dlProgress = p
			})
		})

		a.updateUI(func() {
			if a.dlCacheDir != cacheDir {
				return
			}
			a.downloading = false
			a.cancelDownload = nil
			a.dlCacheDir = ""
			a.dlLabel = ""
			a.dlProgress = ytdl.DownloadProgress{}

			if ctx.Err() == context.Canceled {
				return
			}
			if err != nil {
				log.Println("download error:", err)
				a.status = ""
				a.errorMsg = "Download failed: " + err.Error()
				return
			}
			a.errorMsg = ""
			a.status = "Saved to " + filepath.Dir(savedPath)
		})
	}()
}

func (a *App) StartFetch() {
	if a.downloading || a.picking {
		return
	}
	link := strings.TrimSpace(a.link)
	if !ytdl.IsYouTubeURL(link) {
		return
	}

	if a.cancelFetch != nil {
		a.cancelFetch()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	a.cancelFetch = cancel

	a.fetching = true
	a.errorMsg = ""
	a.status = "Fetching metadata..."
	a.result = nil
	a.thumb = nil

	go func() {
		defer cancel()

		res, err := ytdl.Fetch(ctx, link)
		if err != nil {
			if ctx.Err() == context.Canceled {
				return
			}
			a.updateUI(func() {
				a.fetching = false
				a.status = ""
				a.errorMsg = "Fetch failed: " + err.Error()
			})
			return
		}

		a.updateUI(func() {
			if ctx.Err() != nil {
				return
			}
			a.result = res
			a.status = "Loading thumbnail..."
		})

		var decoded ui.ImageSource
		if res.ThumbnailURL != "" {
			if data, err := ytdl.FetchThumbnail(ctx, res.ThumbnailURL); err == nil {
				if img, err := ui.DecodeImage(data); err == nil {
					decoded = img
				}
			}
		}

		if ctx.Err() != nil {
			return
		}

		a.updateUI(func() {
			a.fetching = false
			a.status = "Ready"
			a.thumb = decoded
		})
	}()
}
