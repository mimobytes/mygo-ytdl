package ytdl

type Thumbnail struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Ext    string `json:"ext"`
}

type Format struct {
	FormatID   string  `json:"format_id"`
	URL        string  `json:"url"`
	Ext        string  `json:"ext"`
	Height     int     `json:"height"`
	FPS        float64 `json:"fps"`
	ABR        float64 `json:"abr"`
	VCodec     string  `json:"vcodec"`
	ACodec     string  `json:"acodec"`
	Filesize   int64   `json:"filesize"`
	FilesizeAp int64   `json:"filesize_approx"`
}

type VideoInfo struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Uploader    string      `json:"uploader"`
	UploadDate  string      `json:"upload_date"`
	Duration    float64     `json:"duration"`
	ViewCount   int64       `json:"view_count"`
	Description string      `json:"description"`
	Thumbnail   string      `json:"thumbnail"`
	Thumbnails  []Thumbnail `json:"thumbnails"`
	Formats     []Format    `json:"formats"`
}

type QualityItem struct {
	Label    string
	Meta     string
	FormatID string
	URL      string
	Height   int
	HasAudio bool
	IsAudio  bool
}

type Result struct {
	ID           string
	Title        string
	Uploader     string
	UploadDate   string
	DurationText string
	ViewsText    string
	Description  string
	ThumbnailURL string
	VideoFormats []QualityItem
	AudioFormats []QualityItem
}

type DownloadProgress struct {
	Percent float64
	Speed   string
	ETA     string
	Phase   string
}
