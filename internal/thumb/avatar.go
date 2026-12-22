/*
 * Mogger Music - profile pictures
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Square pictures for the bot and the assistant account (assets/avatar-*.jpg).
 * Telegram shows them as circles, so everything sits inside the central circle.
 * Regenerate with
 *   AVATAR_OUT=$PWD/assets go test ./internal/thumb -run TestAvatar
 */

package thumb

import (
	"image"
	"image/color"
	"math"

	xdraw "golang.org/x/image/draw"
)

// AvatarSize is the side of the square profile pictures.
const AvatarSize = 1024

// RenderAvatar draws a profile picture: a glowing vinyl with the MM monogram.
// label is the small line under the monogram ("" for none), e.g. "ASSISTANT".
func RenderAvatar(label string) *image.RGBA {
	fontMu.Lock()
	defer fontMu.Unlock()

	const s = AvatarSize
	p := palette{defaultA, defaultB, defaultC, defaultB}
	dst := image.NewRGBA(image.Rect(0, 0, s, s))
	xdraw.Draw(dst, dst.Bounds(), solid(ink), image.Point{}, xdraw.Src)

	// Soft colour aura behind the disc.
	small := image.NewRGBA(image.Rect(0, 0, 96, 96))
	fill(small, circle{70, 22, 30}, solid(withAlpha(p.a, 230)))
	fill(small, circle{22, 74, 30}, solid(withAlpha(p.c, 190)))
	fill(small, circle{60, 70, 24}, solid(withAlpha(p.b, 200)))
	for i := 0; i < 4; i++ {
		boxBlur(small, 8)
	}
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), small, small.Bounds(), xdraw.Over, nil)

	// Vinyl.
	c := float64(s) / 2
	r := 372.0
	shadow(dst, image.Rect(int(c-r), int(c-r+30), int(c+r), int(c+r+30)), r, 46, withAlpha(rgba(0, 0, 0, 255), 190))
	fill(dst, circle{c, c, r}, solid(rgba(16, 14, 26, 255)))
	for g := r - 12; g > 205; g -= 15 {
		ringAt(dst, c, c, g, withAlpha(white, 16))
	}
	// Light sweep across the grooves.
	sweep := linear{dst.Bounds(), []color.NRGBA{withAlpha(white, 0), withAlpha(white, 30), withAlpha(white, 0)}, math.Pi / 4}
	fill(dst, circle{c, c, r - 8}, sweep)
	ringAt(dst, c, c, r, withAlpha(white, 60))

	// Gradient label with the monogram.
	lr := 196.0
	box := image.Rect(int(c-lr), int(c-lr), int(c+lr), int(c+lr))
	fill(dst, circle{c, c, lr}, linear{box, []color.NRGBA{p.a, p.b, p.c}, math.Pi / 4})
	ringAt(dst, c, c, lr, withAlpha(white, 90))

	mono := stack(Display, 150)
	mw := textWidth(mono, "MM", -2)
	base := c + 52
	if label != "" {
		base = c + 30
	}
	drawText(dst, mono, "MM", c-mw/2+4, base+6, solid(withAlpha(ink, 90)), -2) // drop shadow
	drawText(dst, mono, "MM", c-mw/2, base, solid(white), -2)
	if label != "" {
		f := stack(Semi, 34)
		w := textWidth(f, label, 6)
		pill := image.Rect(int(c-w/2-24), int(base+26), int(c+w/2+24), int(base+80))
		fill(dst, roundRect{pill, 27}, solid(withAlpha(ink, 120)))
		drawText(dst, f, label, c-w/2, base+65, solid(white), 6)
	}

	// Spindle hole above the label text and an equaliser under the disc edge.
	fill(dst, circle{c, c - 132, 13}, solid(rgba(16, 14, 26, 255)))
	heights := []int{30, 62, 44, 80, 52, 34, 66}
	bw, gap := 16, 10
	x0 := int(c) - (len(heights)*(bw+gap)-gap)/2
	for i, h := range heights {
		rr := image.Rect(x0+i*(bw+gap), int(c+r)-36-h, x0+i*(bw+gap)+bw, int(c+r)-36)
		fill(dst, roundRect{rr, float64(bw) / 2}, solid(withAlpha(blendStops([]color.NRGBA{p.a, p.b, p.c}, float64(i)/float64(len(heights)-1)), 235)))
	}
	return dst
}
