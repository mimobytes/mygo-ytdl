package ytdl

import (
	"fmt"
	"sort"
	"strings"
)

const maxDescriptionRunes = 240

func formatDuration(sec float64) string {
	total := int(sec)
	if total <= 0 {
		return "0:00"
	}
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatBytes(b int64) string {
	if b <= 0 {
		return "size n/a"
	}
	const mb = 1024 * 1024
	if b >= mb {
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	}
	return fmt.Sprintf("%.0f KB", float64(b)/1024.0)
}

func formatViews(v int64) string {
	if v <= 0 {
		return ""
	}
	switch {
	case v >= 1_000_000:
		return fmt.Sprintf("%.1fM views", float64(v)/1_000_000)
	case v >= 1_000:
		return fmt.Sprintf("%.1fK views", float64(v)/1_000)
	default:
		return fmt.Sprintf("%d views", v)
	}
}

func formatUploadDate(raw string) string {
	if len(raw) != 8 {
		return ""
	}
	return raw[0:4] + "-" + raw[4:6] + "-" + raw[6:8]
}

func trimDescription(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "No description provided."
	}

	lines := strings.Split(s, "\n")
	if len(lines) > 3 {
		s = strings.Join(lines[:3], "\n")
		s = strings.TrimSpace(s) + "..."
	}

	r := []rune(s)
	if len(r) > maxDescriptionRunes {
		return strings.TrimSpace(string(r[:maxDescriptionRunes])) + "..."
	}
	return s
}

func pickThumbnailURL(info *VideoInfo) string {
	bestURL := ""
	bestWidth := -1
	for _, t := range info.Thumbnails {
		ext := strings.ToLower(t.Ext)
		lowerURL := strings.ToLower(t.URL)
		isRaster := ext == "jpg" || ext == "jpeg" || ext == "png" ||
			strings.Contains(lowerURL, ".jpg") || strings.Contains(lowerURL, ".png")
		if isRaster && t.Width >= bestWidth {
			bestWidth = t.Width
			bestURL = t.URL
		}
	}
	if bestURL != "" {
		return bestURL
	}
	return info.Thumbnail
}

func hasAudioTrack(acodec string) bool {
	return acodec != "" && acodec != "none"
}

func groupFormats(formats []Format) (video []QualityItem, audio []QualityItem) {
	type keyedItem struct {
		sortKey float64
		item    QualityItem
	}

	seenHeights := make(map[int]Format, 8)
	var bestAudio []keyedItem
	seenABR := make(map[int]bool, 8)

	for _, f := range formats {
		if f.URL == "" {
			continue
		}

		if f.VCodec != "none" && f.Height > 0 {
			prev, exists := seenHeights[f.Height]
			currMuxed := hasAudioTrack(f.ACodec)
			prevMuxed := hasAudioTrack(prev.ACodec)

			better := !exists ||
				(currMuxed && !prevMuxed) ||
				(currMuxed == prevMuxed && f.FPS > prev.FPS) ||
				(currMuxed == prevMuxed && f.FPS == prev.FPS && f.Filesize > prev.Filesize)
			if better {
				seenHeights[f.Height] = f
			}
			continue
		}

		if f.VCodec == "none" && hasAudioTrack(f.ACodec) && f.ABR > 0 {
			bucket := int(f.ABR)
			if seenABR[bucket] {
				continue
			}
			seenABR[bucket] = true
			size := f.Filesize
			if size == 0 {
				size = f.FilesizeAp
			}
			bestAudio = append(bestAudio, keyedItem{
				sortKey: f.ABR,
				item: QualityItem{
					Label:    fmt.Sprintf("%.0f kbps", f.ABR),
					Meta:     fmt.Sprintf("%s  •  %s", strings.ToUpper(f.Ext), formatBytes(size)),
					FormatID: f.FormatID,
					URL:      f.URL,
					HasAudio: true,
					IsAudio:  true,
				},
			})
		}
	}

	videoKeyed := make([]keyedItem, 0, len(seenHeights))
	for h, f := range seenHeights {
		size := f.Filesize
		if size == 0 {
			size = f.FilesizeAp
		}
		fpsText := ""
		if f.FPS > 30 {
			fpsText = fmt.Sprintf(" %.0ffps", f.FPS)
		}
		videoKeyed = append(videoKeyed, keyedItem{
			sortKey: float64(h),
			item: QualityItem{
				Label:    fmt.Sprintf("%dp%s", h, fpsText),
				Meta:     fmt.Sprintf("%s  •  %s", strings.ToUpper(f.Ext), formatBytes(size)),
				FormatID: f.FormatID,
				URL:      f.URL,
				Height:   h,
				HasAudio: hasAudioTrack(f.ACodec),
				IsAudio:  false,
			},
		})
	}

	sort.Slice(videoKeyed, func(i, j int) bool { return videoKeyed[i].sortKey > videoKeyed[j].sortKey })
	sort.Slice(bestAudio, func(i, j int) bool { return bestAudio[i].sortKey > bestAudio[j].sortKey })

	video = make([]QualityItem, len(videoKeyed))
	for i, k := range videoKeyed {
		video[i] = k.item
	}
	if len(bestAudio) > 6 {
		bestAudio = bestAudio[:6]
	}
	audio = make([]QualityItem, len(bestAudio))
	for i, k := range bestAudio {
		audio[i] = k.item
	}
	return video, audio
}
