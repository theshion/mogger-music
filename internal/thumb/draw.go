/*
 * Mogger Music - drawing helpers for the now-playing cards.
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package thumb

import (
	"image"
	"image/color"
	"math"
	"strings"
	"unicode"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// ---------------------------------------------------------------- shapes

// roundRect is an anti-aliased alpha mask of a rounded rectangle.
type roundRect struct {
	r      image.Rectangle
	radius float64
}

func (m roundRect) ColorModel() color.Model { return color.AlphaModel }
func (m roundRect) Bounds() image.Rectangle { return m.r }
func (m roundRect) At(x, y int) color.Color {
	if m.radius < 0.5 {
		if image.Pt(x, y).In(m.r) {
			return color.Alpha{A: 255}
		}
		return color.Alpha{}
	}
	px, py := float64(x)+0.5, float64(y)+0.5
	minX, minY := float64(m.r.Min.X), float64(m.r.Min.Y)
	maxX, maxY := float64(m.r.Max.X), float64(m.r.Max.Y)
	rad := math.Min(m.radius, math.Min(maxX-minX, maxY-minY)/2)
	cx := math.Max(minX+rad, math.Min(px, maxX-rad))
	cy := math.Max(minY+rad, math.Min(py, maxY-rad))
	d := math.Hypot(px-cx, py-cy) - rad
	switch {
	case d <= -0.5:
		return color.Alpha{A: 255}
	case d >= 0.5:
		return color.Alpha{}
	default:
		return color.Alpha{A: uint8(255 * (0.5 - d))}
	}
}

// circle is an anti-aliased alpha mask of a filled circle.
type circle struct {
	cx, cy, r float64
}

func (c circle) ColorModel() color.Model { return color.AlphaModel }
func (c circle) Bounds() image.Rectangle {
	return image.Rect(int(c.cx-c.r-1), int(c.cy-c.r-1), int(c.cx+c.r+2), int(c.cy+c.r+2))
}
func (c circle) At(x, y int) color.Color {
	d := math.Hypot(float64(x)+0.5-c.cx, float64(y)+0.5-c.cy) - c.r
	switch {
	case d <= -0.5:
		return color.Alpha{A: 255}
	case d >= 0.5:
		return color.Alpha{}
	default:
		return color.Alpha{A: uint8(255 * (0.5 - d))}
	}
}

// triangle is an anti-aliased "play" triangle centred on (cx, cy), 2r high.
type triangle struct {
	cx, cy, r float64
}

func (t triangle) ColorModel() color.Model { return color.AlphaModel }
func (t triangle) Bounds() image.Rectangle {
	return image.Rect(int(t.cx-t.r-1), int(t.cy-t.r-1), int(t.cx+t.r+2), int(t.cy+t.r+2))
}
func (t triangle) At(x, y int) color.Color {
	px, py := float64(x)+0.5-(t.cx-t.r*0.72), math.Abs(float64(y)+0.5-t.cy)
	w := t.r * 1.7 // point sticks out this far to the right
	// Signed distances to the left edge and to the slanted edge.
	slant := (px*t.r + py*w - w*t.r) / math.Hypot(t.r, w)
	d := math.Max(-px, slant)
	switch {
	case d <= -0.5:
		return color.Alpha{A: 255}
	case d >= 0.5:
		return color.Alpha{}
	default:
		return color.Alpha{A: uint8(255 * (0.5 - d))}
	}
}

// fill paints src (a color or an image) through mask onto dst.
func fill(dst *image.RGBA, mask image.Image, src image.Image) {
	xdraw.DrawMask(dst, mask.Bounds(), src, mask.Bounds().Min, mask, mask.Bounds().Min, xdraw.Over)
}

func solid(c color.Color) image.Image { return image.NewUniform(c) }

func rgba(r, g, b, a uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: a} }

// ---------------------------------------------------------------- gradients

// linear is a left-to-right (angle 0) or diagonal gradient through several stops.
type linear struct {
	r     image.Rectangle
	stops []color.NRGBA
	angle float64 // radians; 0 = left to right
}

func (g linear) ColorModel() color.Model { return color.NRGBAModel }
func (g linear) Bounds() image.Rectangle { return image.Rect(-1e6, -1e6, 1e6, 1e6) }
func (g linear) At(x, y int) color.Color {
	w, h := float64(g.r.Dx()), float64(g.r.Dy())
	dx, dy := math.Cos(g.angle), math.Sin(g.angle)
	span := math.Abs(w*dx) + math.Abs(h*dy)
	if span == 0 {
		return g.stops[0]
	}
	px, py := float64(x-g.r.Min.X), float64(y-g.r.Min.Y)
	t := (px*dx + py*dy) / span
	if dx < 0 {
		t += math.Abs(w*dx) / span
	}
	if dy < 0 {
		t += math.Abs(h*dy) / span
	}
	return blendStops(g.stops, t)
}

func blendStops(stops []color.NRGBA, t float64) color.NRGBA {
	if t <= 0 || len(stops) == 1 {
		return stops[0]
	}
	if t >= 1 {
		return stops[len(stops)-1]
	}
	pos := t * float64(len(stops)-1)
	i := int(pos)
	return mix(stops[i], stops[i+1], pos-float64(i))
}

func mix(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.NRGBA{R: l(a.R, b.R), G: l(a.G, b.G), B: l(a.B, b.B), A: l(a.A, b.A)}
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }

// ---------------------------------------------------------------- images

// cover scales src to fill r completely, cropping the overflow (CSS object-fit: cover).
func cover(dst *image.RGBA, r image.Rectangle, src image.Image, scaler xdraw.Scaler) {
	sb := src.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	scale := math.Max(float64(r.Dx())/sw, float64(r.Dy())/sh)
	cw, ch := float64(r.Dx())/scale, float64(r.Dy())/scale
	crop := image.Rect(
		sb.Min.X+int((sw-cw)/2), sb.Min.Y+int((sh-ch)/2),
		sb.Min.X+int((sw+cw)/2), sb.Min.Y+int((sh+ch)/2),
	)
	scaler.Scale(dst, r, src, crop, xdraw.Src, nil)
}

// blurred returns a soft, blurred copy of src sized w x h. It blurs a small copy and
// scales it up, which is fast and looks like a strong gaussian blur.
func blurred(src image.Image, w, h, small int) *image.RGBA {
	sw := small
	sh := int(math.Max(1, math.Round(float64(small)*float64(h)/float64(w))))
	tiny := image.NewRGBA(image.Rect(0, 0, sw, sh))
	cover(tiny, tiny.Bounds(), src, xdraw.ApproxBiLinear)
	for i := 0; i < 3; i++ {
		boxBlur(tiny, 2)
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(out, out.Bounds(), tiny, tiny.Bounds(), xdraw.Src, nil)
	return out
}

// boxBlur blurs img in place (horizontal then vertical pass).
func boxBlur(img *image.RGBA, radius int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	tmp := make([]uint8, len(img.Pix))
	pass := func(src, dst []uint8, length, count int, at func(line, i int) int) {
		for line := 0; line < count; line++ {
			for i := 0; i < length; i++ {
				var sum [4]int
				n := 0
				for k := -radius; k <= radius; k++ {
					j := i + k
					if j < 0 {
						j = 0
					} else if j >= length {
						j = length - 1
					}
					o := at(line, j)
					sum[0] += int(src[o])
					sum[1] += int(src[o+1])
					sum[2] += int(src[o+2])
					sum[3] += int(src[o+3])
					n++
				}
				o := at(line, i)
				for c := 0; c < 4; c++ {
					dst[o+c] = uint8(sum[c] / n)
				}
			}
		}
	}
	pass(img.Pix, tmp, w, h, func(y, x int) int { return y*img.Stride + x*4 })
	pass(tmp, img.Pix, h, w, func(x, y int) int { return y*img.Stride + x*4 })
}

// shadow draws a soft drop shadow for the rectangle r.
func shadow(dst *image.RGBA, r image.Rectangle, radius float64, spread int, c color.NRGBA) {
	pad := spread * 2
	area := r.Inset(-pad)
	mask := image.NewRGBA(image.Rect(0, 0, area.Dx(), area.Dy()))
	inner := r.Sub(area.Min)
	fill(mask, roundRect{inner, radius}, solid(c))
	scale := 4
	small := image.NewRGBA(image.Rect(0, 0, area.Dx()/scale+1, area.Dy()/scale+1))
	xdraw.ApproxBiLinear.Scale(small, small.Bounds(), mask, mask.Bounds(), xdraw.Src, nil)
	for i := 0; i < 3; i++ {
		boxBlur(small, spread/scale/2+1)
	}
	xdraw.CatmullRom.Scale(dst, area, small, small.Bounds(), xdraw.Over, nil)
}

// averageColor is the mean color of src, used to theme the card after the cover.
func averageColor(src image.Image) color.NRGBA {
	tiny := image.NewRGBA(image.Rect(0, 0, 16, 16))
	cover(tiny, tiny.Bounds(), src, xdraw.ApproxBiLinear)
	var r, g, b, n int
	for i := 0; i < len(tiny.Pix); i += 4 {
		r += int(tiny.Pix[i])
		g += int(tiny.Pix[i+1])
		b += int(tiny.Pix[i+2])
		n++
	}
	return rgba(uint8(r/n), uint8(g/n), uint8(b/n), 255)
}

// ---------------------------------------------------------------- color theory

func toHSL(c color.NRGBA) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

func fromHSL(h, s, l float64) color.NRGBA {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 360
	if s == 0 {
		v := uint8(l*255 + 0.5)
		return rgba(v, v, v, 255)
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	conv := func(t float64) uint8 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		var v float64
		switch {
		case t < 1.0/6:
			v = p + (q-p)*6*t
		case t < 0.5:
			v = q
		case t < 2.0/3:
			v = p + (q-p)*(2.0/3-t)*6
		default:
			v = p
		}
		return uint8(math.Max(0, math.Min(255, v*255+0.5)))
	}
	return rgba(conv(h+1.0/3), conv(h), conv(h-1.0/3), 255)
}

// ---------------------------------------------------------------- text

// textWidth measures s drawn with the face stack.
func textWidth(faces []font.Face, s string, tracking float64) float64 {
	var w fixed.Int26_6
	var prev rune = -1
	var prevFace font.Face
	for _, r := range s {
		f := pick(faces, r)
		if f == nil {
			continue
		}
		if prev >= 0 && f == prevFace {
			w += f.Kern(prev, r)
		}
		adv, _ := f.GlyphAdvance(r)
		w += adv + fixed.Int26_6(tracking*64)
		prev, prevFace = r, f
	}
	return float64(w) / 64
}

func pick(faces []font.Face, r rune) font.Face {
	if unicode.IsSpace(r) {
		r = ' '
	}
	for _, f := range faces {
		if _, ok := f.GlyphAdvance(r); ok { // false when the font has no glyph for r
			return f
		}
	}
	return nil
}

// drawText draws s with its baseline at (x, y) and returns the end x.
func drawText(dst *image.RGBA, faces []font.Face, s string, x, y float64, src image.Image, tracking float64) float64 {
	d := font.Drawer{Dst: dst, Src: src}
	pos := fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(y * 64)}
	var prev rune = -1
	var prevFace font.Face
	for _, r := range s {
		if unicode.IsSpace(r) {
			r = ' '
		}
		f := pick(faces, r)
		if f == nil {
			continue
		}
		if prev >= 0 && f == prevFace {
			pos.X += f.Kern(prev, r)
		}
		dr, mask, mp, adv, ok := f.Glyph(pos, r)
		if ok {
			xdraw.DrawMask(d.Dst, dr, src, dr.Min, mask, mp, xdraw.Over)
		}
		pos.X += adv + fixed.Int26_6(tracking*64)
		prev, prevFace = r, f
	}
	return float64(pos.X) / 64
}

// clean drops emoji and other symbols the fonts can't show and squeezes spaces.
func clean(faces []font.Face, s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			space = b.Len() > 0
			continue
		}
		if pick(faces, r) == nil {
			continue
		}
		if space {
			b.WriteRune(' ')
			space = false
		}
		b.WriteRune(r)
	}
	return visualHindi(b.String())
}

// visualHindi moves the short-i sign in front of its consonants, where it is drawn.
// The font renderer places glyphs in text order and doesn't do this itself.
func visualHindi(s string) string {
	if !strings.ContainsRune(s, 'ि') {
		return s
	}
	rs := []rune(s)
	const virama, nukta = '्', '़'
	for i := 1; i < len(rs); i++ {
		if rs[i] != 'ि' {
			continue
		}
		j := i - 1
		for {
			if rs[j] == nukta && j > 0 {
				j--
			}
			if j >= 2 && rs[j-1] == virama {
				j -= 2
				continue
			}
			break
		}
		copy(rs[j+1:i+1], rs[j:i])
		rs[j] = 'ि'
	}
	return string(rs)
}

// fit shortens s with an ellipsis so it fits in width.
func fit(faces []font.Face, s string, width, tracking float64) string {
	if textWidth(faces, s, tracking) <= width {
		return s
	}
	all := []rune(s)
	rs := all
	for len(rs) > 0 {
		rs = rs[:len(rs)-1]
		if unicode.In(all[len(rs)], unicode.Mn, unicode.Mc) {
			continue // don't leave a letter without its vowel sign
		}
		t := strings.TrimRight(string(rs), " -|·,") + "…"
		if textWidth(faces, t, tracking) <= width {
			return t
		}
	}
	return "…"
}

// wrap breaks s into at most maxLines lines of width, ellipsising the last one.
func wrap(faces []font.Face, s string, width float64, maxLines int) []string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for i, w := range words {
		try := w
		if cur != "" {
			try = cur + " " + w
		}
		if textWidth(faces, try, 0) <= width {
			cur = try
			continue
		}
		if cur == "" { // one very long word
			cur = w
		}
		if len(lines) == maxLines-1 {
			rest := strings.Join(words[i:], " ")
			if cur != w {
				rest = cur + " " + rest
			}
			return append(lines, fit(faces, rest, width, 0))
		}
		lines = append(lines, fit(faces, cur, width, 0))
		if cur == w {
			cur = ""
		} else {
			cur = w
		}
	}
	if cur != "" {
		lines = append(lines, fit(faces, cur, width, 0))
	}
	return lines
}
