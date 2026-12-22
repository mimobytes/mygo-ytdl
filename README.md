# ytdlr

A lightweight native desktop YouTube downloader written in Go using [MyGo UI](https://github.com/egoist/mygo) and [go-ytdlp](https://github.com/lrstanley/go-ytdlp). Built as a learning project to explore MyGo.

<img width="1920" height="1080" alt="image" src="https://github.com/user-attachments/assets/43fb7a49-0402-4552-a145-5e774fba8c5e" />


It supports **metadata fetching**, **video and audio downloads** (with automatic `ffmpeg` merging), a **native folder picker**, **live progress tracking** with **cancellation and temp cache cleanup**, and a **light/dark theme toggle**.

## Requirements

Go and `ffmpeg` in your `PATH` (needed to merge video and audio streams):

- Linux (Arch/CachyOS): `sudo pacman -S ffmpeg`
- Linux (Debian/Ubuntu): `sudo apt install ffmpeg`
- Windows: put `ffmpeg.exe` in the same folder as `ytdlr.exe` or add it to `PATH`

`yt-dlp` is downloaded automatically on first launch by `go-ytdlp`.

## Running

```bash
git clone https://github.com/mimobytes/mygo-ytdl/
cd mygo-ytdl
go run .
```

Or with the MyGo CLI:

```bash
mygo dev
```

## Compiling

### MyGo CLI

```bash
# Linux
mygo build

# Windows (cross-compiled from Linux)
GOOS=windows GOARCH=amd64 mygo build
```

### Go directly

```bash
# Linux
go build -trimpath -ldflags="-s -w" -o dist/ytdlr-linux-amd64 .

# Windows (no console window)
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist/ytdlr-windows-amd64.exe .
```
