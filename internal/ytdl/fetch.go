package ytdl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lrstanley/go-ytdlp"
)

const maxThumbnailBytes = 5 * 1024 * 1024

var httpClient = &http.Client{
	Timeout: 12 * time.Second,
}

func IsYouTubeURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	host = strings.TrimPrefix(host, "m.")
	switch host {
	case "youtu.be":
		return len(strings.Trim(u.Path, "/")) > 0
	case "youtube.com", "music.youtube.com":
		return (u.Path == "/watch" && u.Query().Get("v") != "") ||
			(strings.HasPrefix(u.Path, "/shorts/") && len(strings.TrimPrefix(u.Path, "/shorts/")) > 0)
	default:
		return false
	}
}

func Fetch(ctx context.Context, rawURL string) (*Result, error) {
	dl := ytdlp.New().
		DumpSingleJSON().
		NoPlaylist().
		NoWarnings().
		NoCheckCertificates()

	res, err := dl.Run(ctx, strings.TrimSpace(rawURL))
	if err != nil {
		return nil, err
	}

	var info VideoInfo
	if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
		return nil, fmt.Errorf("parse metadata: %w", err)
	}

	videoFormats, audioFormats := groupFormats(info.Formats)

	return &Result{
		ID:           info.ID,
		Title:        info.Title,
		Uploader:     info.Uploader,
		UploadDate:   formatUploadDate(info.UploadDate),
		DurationText: formatDuration(info.Duration),
		ViewsText:    formatViews(info.ViewCount),
		Description:  trimDescription(info.Description),
		ThumbnailURL: pickThumbnailURL(&info),
		VideoFormats: videoFormats,
		AudioFormats: audioFormats,
	}, nil
}

func FetchThumbnail(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("thumbnail HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxThumbnailBytes))
}
