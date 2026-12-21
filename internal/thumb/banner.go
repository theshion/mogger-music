/*
 * Mogger Music - welcome banner
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * The picture on the /start screen (assets/banner.jpg). Regenerate it with
 *   BANNER_OUT=assets go test ./internal/thumb -run TestBanner
 */

package thumb

import (
	"image"
	"image/color"
	"math"

	xdraw "golang.org/x/image/draw"
)

// RenderBanner draws the welcome banner.
func RenderBanner() *image.RGBA {
	fontMu.Lock()
	defer fontMu.Unlock()

	p := palette{defaultA, defaultB, defaultC, defaultB}
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	xdraw.Draw(dst, dst.Bounds(), solid(ink), image.Point{}, xdraw.Src)

	// Big soft aura blobs.
	small := image.NewRGBA(image.Rect(0, 0, 128, 72))
	fill(small, circle{104, 14, 38}, solid(withAlpha(p.a, 200)))
	fill(small, circle{20, 66, 34}, solid(withAlpha(p.c, 150)))
	fill(small, circle{70, 52, 22}, solid(withAlpha(p.b, 150)))
	for i := 0; i < 4; i++ {
		boxBlur(small, 7)
	}
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), small, small.Bounds(), xdraw.Over, nil)
	xdraw.Draw(dst, dst.Bounds(), solid(withAlpha(ink, 70)), image.Point{}, xdraw.Over)

	// Floating vinyl on the right.
	cx, cy := 1010.0, 330.0
	shadow(dst, image.Rect(int(cx-210), int(cy-200), int(cx+210), int(cy+220)), 210, 40, withAlpha(p.b, 170))
	fill(dst, circle{cx, cy, 210}, solid(rgba(18, 16, 28, 255)))
	for r := 200.0; r > 90; r -= 14 {
		ringAt(dst, cx, cy, r, withAlpha(white, 18))
	}
	fill(dst, circle{cx, cy, 84}, linear{image.Rect(int(cx-84), int(cy-84), int(cx+84), int(cy+84)), []color.NRGBA{p.a, p.b, p.c}, math.Pi / 4})
	fill(dst, circle{cx, cy, 12}, solid(rgba(18, 16, 28, 255)))
	labelFaces := stack(Display, 22)
	lw := textWidth(labelFaces, "MM", 1)
	drawText(dst, labelFaces, "MM", cx-lw/2, cy-26, solid(white), 1)

	// Wordmark.
	eqBig(dst, 90, 200, p)
	big := stack(Display, 118)
	drawText(dst, big, "MOGGER", 84, 352, linear{image.Rect(84, 240, 740, 352), []color.NRGBA{white, rgba(255, 220, 240, 255)}, 0}, -2)
	drawText(dst, big, "MUSIC", 84, 482, linear{image.Rect(84, 370, 640, 482), []color.NRGBA{p.a, p.b, p.c}, 0}, -2)

	tag := stack(Regular, 36)
	drawText(dst, tag, "your gc's aux cord · music + video in the vc", 90, 556, solid(withAlpha(white, 210)), 0)

	chipFaces := stack(Semi, 26)
	x := 90.0
	for _, chip := range []string{"/play", "/vplay", "/queue", "/skip"} {
		w := textWidth(chipFaces, chip, 0.5) + 44
		r := image.Rect(int(x), 600, int(x+w), 650)
		fill(dst, roundRect{r, 25}, solid(withAlpha(white, 34)))
		drawText(dst, chipFaces, chip, x+22, 634, solid(white), 0.5)
		x += w + 14
	}
	return dst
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

func eqBig(dst *image.RGBA, x, baseline int, p palette) {
	heights := []int{26, 54, 38, 70, 46, 30, 58}
	for i, h := range heights {
		r := image.Rect(x+i*18, baseline-h, x+i*18+11, baseline)
		fill(dst, roundRect{r, 5.5}, solid(blendStops([]color.NRGBA{p.a, p.b, p.c}, float64(i)/float64(len(heights)-1))))
	}
}
