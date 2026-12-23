/*
 * Mogger Music - pictures of the private chat
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * The /start banner and the title strips above the help pages: one flat colour, black
 * type and a sound wave bent into a sun. There are five colourways, so people get
 * their own. Regenerate the README's copy with
 *   BANNER_OUT=$PWD/assets go test ./internal/thumb -run TestBanner
 */

package thumb

import (
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	xdraw "golang.org/x/image/draw"
)

// StripW and StripH are the size of a page strip. Telegram on Android shows photos at
// least 120dp high and cuts the sides off anything slimmer, so don't go below 1280x580.
const (
	StripW = 1280
	StripH = 600
)

type colorway struct{ bg, disc, mark color.NRGBA }

var (
	press     = rgba(14, 12, 16, 255)
	colorways = []colorway{
		{rgba(255, 96, 58, 255), rgba(255, 226, 190, 255), rgba(14, 12, 16, 255)},
		{rgba(150, 134, 255, 255), rgba(212, 246, 92, 255), rgba(14, 12, 16, 255)},
		{rgba(74, 218, 182, 255), rgba(255, 108, 76, 255), rgba(14, 12, 16, 255)},
		{rgba(255, 200, 56, 255), rgba(92, 70, 255, 255), rgba(255, 255, 255, 255)},
		{rgba(255, 138, 190, 255), rgba(14, 12, 16, 255), rgba(255, 138, 190, 255)},
	}
)

// burst is a waveform around a circle: bars pointing outwards from radius r.
type burst struct {
	cx, cy, r, length, width float64
	bars                     []float64 // 0..1
}

func (b burst) ColorModel() color.Model { return color.AlphaModel }
func (b burst) Bounds() image.Rectangle {
	k := b.r + b.length + 2
	return image.Rect(int(b.cx-k), int(b.cy-k), int(b.cx+k)+1, int(b.cy+k)+1)
}
func (b burst) At(x, y int) color.Color {
	dx, dy := float64(x)+0.5-b.cx, float64(y)+0.5-b.cy
	d := math.Hypot(dx, dy)
	if d < b.r-1 || d > b.r+b.length+1 {
		return color.Alpha{}
	}
	step := 2 * math.Pi / float64(len(b.bars))
	i := math.Round(math.Atan2(dy, dx) / step)
	n := len(b.bars)
	end := b.r + b.bars[((int(i)%n)+n)%n]*b.length
	sin, cos := math.Sincos(i * step)
	along, across := dx*cos+dy*sin, math.Abs(dy*cos-dx*sin)
	half := b.width / 2
	// Distance to a line with round ends.
	over := max(b.r+half-along, along-(end-half), 0)
	a := half + 0.5 - math.Hypot(over, across)
	return color.Alpha{A: uint8(255 * min(max(a, 0), 1))}
}

// sunBars is the brand's own waveform: a few swells, always the same.
func sunBars(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		a := float64(i) / float64(n) * 2 * math.Pi
		v := 0.46 + 0.20*math.Sin(3*a+0.7) + 0.14*math.Sin(7*a+2.1) + 0.12*math.Sin(23*a) + 0.08*math.Sin(41*a+1)
		out[i] = min(max(v, 0.10), 1)
	}
	return out
}

// sun draws the bent waveform with its disc and a play sign.
func sun(dst *image.RGBA, cx, cy, r, length float64, n int, w colorway) {
	fill(dst, burst{cx, cy, r * 1.16, length, 2 * math.Pi * r * 1.16 / float64(n) * 0.60, sunBars(n)}, solid(press))
	fill(dst, circle{cx, cy, r}, solid(w.disc))
	drawIcon(dst, "play", cx, cy, r*0.36, w.mark)
}

func wayOf(seed int64) colorway {
	return colorways[int(uint64(seed)%uint64(len(colorways)))]
}

// RenderBanner draws the /start picture; seed picks the colourway.
func RenderBanner(seed int64) *image.RGBA {
	fontMu.Lock()
	defer fontMu.Unlock()
	w := wayOf(seed)
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	xdraw.Draw(dst, dst.Bounds(), solid(w.bg), image.Point{}, xdraw.Src)
	sun(dst, 930, 360, 150, 205, 84, w)

	big := stack(Heavy, 112)
	drawText(dst, big, "mogger", 90, 352, solid(press), -3)
	drawText(dst, big, "music", 90, 466, solid(press), -3)
	drawText(dst, stack(Semi, 34), "for your voice chat", 94, 540, solid(press), 0)
	return dst
}

// RenderStrip draws the header of a page.
func RenderStrip(title string, seed int64) *image.RGBA {
	fontMu.Lock()
	defer fontMu.Unlock()
	w := wayOf(seed)
	dst := image.NewRGBA(image.Rect(0, 0, StripW, StripH))
	xdraw.Draw(dst, dst.Bounds(), solid(w.bg), image.Point{}, xdraw.Src)
	sun(dst, 1000, 300, 112, 150, 72, w)
	drawText(dst, stack(Semi, 34), "mogger music", 92, 248, solid(press), 0)
	size := 92.0
	for size > 60 && textWidth(stack(Heavy, size), title, -2) > 600 {
		size -= 4
	}
	drawText(dst, stack(Heavy, size), title, 90, 350, solid(press), -2)
	return dst
}

// Picture returns the file of the banner (empty title) or of a page strip. Files are
// drawn once per colourway and then reused.
func Picture(title string, seed int64, dir string) (string, error) {
	name := "home"
	if title != "" {
		name = "page-" + strings.ToLower(strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return r
			}
			return -1
		}, title))
	}
	path, err := filepath.Abs(filepath.Join(dir, "dm4-"+name+"-"+strconv.FormatUint(uint64(seed)%uint64(len(colorways)), 10)+".jpg"))
	if err != nil {
		return "", err
	}
	if _, err = os.Stat(path); err == nil {
		return path, nil
	}
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	img := RenderBanner(seed)
	if title != "" {
		img = RenderStrip(title, seed)
	}
	f, err := os.CreateTemp(dir, "dm_*.tmp")
	if err != nil {
		return "", err
	}
	err = jpeg.Encode(f, img, &jpeg.Options{Quality: 93})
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
