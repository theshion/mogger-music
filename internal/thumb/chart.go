/*
 * Mogger Music - the group chart (/top)
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * A 1080x1350 poster: the number one's cover on top, the five most played songs,
 * and the people who kept the vc going.
 */

package thumb

import (
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"

	xdraw "golang.org/x/image/draw"
)

const (
	ChartW = 1080
	ChartH = 1350
)

// ChartRow is a song or a person with how often they played.
type ChartRow struct {
	Name  string
	Sub   string // artist, for songs
	Plays int
	Cover string
}

// Chart is what goes on the poster.
type Chart struct {
	Group     string
	Period    string // "this week", "all time"
	Plays     int
	Minutes   int
	Songs     []ChartRow
	Listeners []ChartRow
}

// GenerateChart renders the chart into dir and returns the JPEG path. The file is
// meant to be sent once; the idle-file sweep removes it.
func GenerateChart(ctx context.Context, c Chart, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	var art image.Image
	if len(c.Songs) > 0 && c.Songs[0].Cover != "" {
		if img, err := FetchCover(ctx, c.Songs[0].Cover); err == nil {
			art = img
		}
	}
	img := RenderChart(c, art)
	f, err := os.CreateTemp(dir, "chart_"+strconv.FormatInt(time.Now().Unix(), 36)+"_*.jpg")
	if err != nil {
		return "", err
	}
	err = jpeg.Encode(f, img, &jpeg.Options{Quality: 92})
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return filepath.Abs(f.Name())
}

// RenderChart draws the poster. art is the number one's cover, or nil.
func RenderChart(c Chart, art image.Image) *image.RGBA {
	fontMu.Lock()
	defer fontMu.Unlock()

	seed := c.Group
	if len(c.Songs) > 0 {
		seed = c.Songs[0].Name
	}
	t := themeFor(art, seed)
	ink := t.stroke
	dst := image.NewRGBA(image.Rect(0, 0, ChartW, ChartH))
	xdraw.Draw(dst, dst.Bounds(), solid(t.flat), image.Point{}, xdraw.Src)

	pic := image.Rect(400, 0, ChartW, 383)
	if art != nil {
		cover(dst, pic, art, xdraw.CatmullRom)
	} else {
		posterArt(dst, pic, t, seed)
	}

	const l, r = 56.0, 1024.0
	drawBrand(dst, l, 78, ink, ink)
	small := stack(Semi, 28)
	big := stack(Heavy, 104)
	drawText(dst, big, "the", l-4, 214, solid(ink), -2)
	drawText(dst, big, "chart", l-4, 304, solid(ink), -2)
	drawText(dst, small, c.Period, l, 358, solid(withAlpha(ink, 185)), 0)

	group := stack(Semi, 34)
	totals := fmt.Sprintf("%s · %s", count(c.Plays, "play"), hours(c.Minutes))
	tw := textWidth(group, totals, 0)
	drawText(dst, group, fit(group, clean(group, c.Group), r-l-tw-40, 0), l, 444, solid(ink), 0)
	drawText(dst, group, totals, r-tw, 444, solid(ink), 0)

	// Songs: rank, title over artist, plays as a number and as a bar.
	y := 474.0
	rowH := 118.0
	numF, nameF, subF, cntF := stack(Heavy, 64), stack(Heavy, 44), stack(Regular, 28), stack(Heavy, 44)
	most := 1
	for _, s := range c.Songs {
		most = max(most, s.Plays)
	}
	for i, s := range c.Songs {
		if i == 5 {
			break
		}
		fill(dst, roundRect{image.Rect(int(l), int(y), int(r), int(y)+3), 0}, solid(ink))
		share := float64(s.Plays) / float64(most)
		bar := image.Rect(int(l), int(y)+3, int(l+(r-l)*share), int(y+rowH))
		fill(dst, roundRect{bar, 0}, solid(withAlpha(white, 74)))
		drawText(dst, numF, strconv.Itoa(i+1), l+14, y+82, solid(ink), 0)
		n := strconv.Itoa(s.Plays)
		nw := textWidth(cntF, n, 0)
		drawText(dst, cntF, n, r-14-nw, y+74, solid(ink), 0)
		width := r - nw - 50 - (l + 92)
		name := clean(nameF, s.Name)
		if name == "" {
			name = "Untitled track"
		}
		if sub := clean(subF, s.Sub); sub != "" {
			drawText(dst, nameF, fit(nameF, name, width, 0), l+92, y+58, solid(ink), -0.4)
			drawText(dst, subF, fit(subF, sub, width, 0), l+92, y+96, solid(withAlpha(ink, 200)), 0)
		} else {
			drawText(dst, nameF, fit(nameF, name, width, 0), l+92, y+76, solid(ink), -0.4)
		}
		y += rowH
	}
	fill(dst, roundRect{image.Rect(int(l), int(y), int(r), int(y)+3), 0}, solid(ink))

	// The people, on a black footer.
	foot := image.Rect(0, 1106, ChartW, ChartH)
	fill(dst, roundRect{foot, 0}, solid(ink))
	drawText(dst, small, "on aux the most", l, 1164, solid(withAlpha(t.flat, 215)), 0)
	cols := min(3, len(c.Listeners))
	who, plays := stack(Heavy, 46), stack(Semi, 30)
	for i := 0; i < cols; i++ {
		p := c.Listeners[i]
		cw := (r - l) / 3
		x := l + cw*float64(i)
		name := clean(who, p.Name)
		if name == "" {
			name = "someone"
		}
		drawText(dst, who, fit(who, name, cw-28, 0), x, 1236, solid(t.flat), -0.4)
		drawText(dst, plays, count(p.Plays, "song"), x, 1284, solid(withAlpha(white, 200)), 0)
	}
	return dst
}

func count(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// hours is a listening time: 48 min, 6.5 hours, 120 hours.
func hours(minutes int) string {
	if minutes < 60 {
		return fmt.Sprintf("%d min", minutes)
	}
	h := float64(minutes) / 60
	if h >= 10 {
		return fmt.Sprintf("%d hours", int(math.Round(h)))
	}
	s := trimZero(h)
	if s == "1" {
		return "1 hour"
	}
	return s + " hours"
}
