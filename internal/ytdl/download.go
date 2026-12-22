package ytdl

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lrstanley/go-ytdlp"
)

func audioSelectorForHeight(height int) string {
	switch {
	case height >= 1080:
		return "bestaudio[ext=m4a][abr>=128]/bestaudio[abr>=160]/bestaudio/best"
	case height >= 720:
		return "bestaudio[ext=m4a][abr>=96]/bestaudio[abr>=128]/bestaudio/best"
	default:
		return "bestaudio[abr>=64]/bestaudio/best"
	}
}

func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return os.Remove(src)
}

func DownloadMuxed(
	ctx context.Context,
	pageURL string,
	item QualityItem,
	outDir string,
	cacheDir string,
	onProgress func(DownloadProgress),
) (string, error) {
	if outDir == "" {
		return "", fmt.Errorf("no download folder selected")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("create cache dir: %w", err)
	}
	// Always wipe temp cache dir when this download finishes, fails, or is cancelled.
	defer os.RemoveAll(cacheDir)

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	outTmpl := filepath.Join(cacheDir, "%(title)s.%(ext)s")

	selector := item.FormatID
	if !item.IsAudio && !item.HasAudio {
		audioSel := audioSelectorForHeight(item.Height)
		selector = fmt.Sprintf("%s+%s/%s+bestaudio/best", item.FormatID, audioSel, item.FormatID)
	}

	dl := ytdlp.New().
		NoPlaylist().
		NoWarnings().
		NoPart().
		Format(selector).
		Output(outTmpl)

	if !item.IsAudio {
		dl = dl.MergeOutputFormat("mp4")
	}

	if onProgress != nil {
		dl = dl.ProgressFunc(0, func(update ytdlp.ProgressUpdate) {
			if ctx.Err() != nil {
				return
			}

			phase := "Downloading..."
			pct := update.Percent()

			switch update.Status {
			case ytdlp.ProgressStatusDownloading:
				if update.FragmentCount > 0 {
					phase = fmt.Sprintf("Downloading (%d/%d)...", update.FragmentIndex, update.FragmentCount)
				}
			case ytdlp.ProgressStatusPostProcessing:
				pct = 100
				switch update.PostProcessor {
				case "Merger":
					phase = "Merging video & audio..."
				case "MoveFiles":
					phase = "Finishing up..."
				default:
					phase = "Processing..."
				}
			case ytdlp.ProgressStatusFinished:
				pct = 100
				phase = "Finalizing..."
			}

			if pct < 0 {
				pct = 0
			}
			if pct > 100 {
				pct = 100
			}

			speed := ""
			if dur := update.Duration().Seconds(); dur > 0 && update.DownloadedBytes > 0 {
				bps := float64(update.DownloadedBytes) / dur
				speed = formatBytes(int64(bps)) + "/s"
			}

			eta := ""
			if d := update.ETA(); d > 0 {
				eta = "ETA " + formatDuration(d.Seconds())
			}

			onProgress(DownloadProgress{
				Percent: pct,
				Speed:   speed,
				ETA:     eta,
				Phase:   phase,
			})
		})
	}

	if _, err := dl.Run(ctx, strings.TrimSpace(pageURL)); err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return "", err
	}

	var finalPath string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".ytdl") {
			continue
		}
		src := filepath.Join(cacheDir, name)
		dst := filepath.Join(outDir, name)
		if err := moveFile(src, dst); err != nil {
			return "", err
		}
		finalPath = dst
		break
	}
	if finalPath == "" {
		return "", fmt.Errorf("no output file produced")
	}
	return finalPath, nil
}
