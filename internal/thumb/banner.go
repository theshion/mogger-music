/*
 * Mogger Music - pictures of the private chat
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * The /start pictures and one picture per help page: dark photocopy collages made
 * with tools/dm-art and shipped inside the program.
 */

package thumb

import (
	"embed"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// StripW and StripH are the size of a page picture. Telegram on Android shows photos at
// least 120dp high and cuts the sides off anything slimmer, so don't go below 1280x580.
const (
	StripW = 1280
	StripH = 600
)

// Homes is how many different /start pictures there are.
const Homes = 3

//go:embed dm/*.jpg
var dmArt embed.FS

// Picture returns the file of a /start picture (empty title, any variant number) or of
// the page with that title. Telegram uploads from disk, so it is unpacked into dir once.
func Picture(title string, variant int, dir string) (string, error) {
	name := fmt.Sprintf("home%d", ((variant%Homes)+Homes)%Homes)
	if title != "" {
		name = strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(title), " + ", "-"), " ", "-")
	}
	data, err := dmArt.ReadFile("dm/" + name + ".jpg")
	if err != nil {
		return "", err
	}
	// The checksum keeps a file from an older version from being used.
	path, err := filepath.Abs(filepath.Join(dir, fmt.Sprintf("dm-%s-%08x.jpg", name, crc32.ChecksumIEEE(data))))
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(path); err == nil && info.Size() == int64(len(data)) {
		return path, nil
	}
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "dm_*.tmp")
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return path, nil
}

func ringAt(dst *image.RGBA, cx, cy, r float64, c color.NRGBA) {
	outer := circle{cx, cy, r}
	inner := circle{cx, cy, r - 1.6}
	b := outer.Bounds()
	mask := image.NewAlpha(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			a := outer.At(x, y).(color.Alpha).A
			i := inner.At(x, y).(color.Alpha).A
			if a > i {
				mask.SetAlpha(x, y, color.Alpha{A: a - i})
			}
		}
	}
	xdraw.DrawMask(dst, b, solid(c), image.Point{}, mask, b.Min, xdraw.Over)
}
