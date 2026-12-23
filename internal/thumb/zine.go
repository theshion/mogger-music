/*
 * Mogger Music - the "zine" card
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * A dark photocopy collage: the cover is a print taped to black paper and every word
 * of the title is its own cut-out. Background, props and paper come from
 * tools/dm-art/cards.py; the rest is drawn here.
 */

package thumb

import (
	"bytes"
	"embed"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
	"unicode"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/f64"
)

//go:embed zine/*
var zineFiles embed.FS

const (
	zineBacks  = 3
	zineFronts = 6

	poster = "Anton-Regular.ttf"
	typed  = "SpecialElite-Regular.ttf"
	marker = "PermanentMarker-Regular.ttf"
)

var (
	bone    = rgba(221, 209, 186, 255)
	milk    = rgba(243, 237, 224, 255)
	toner   = rgba(17, 15, 15, 255)
	ash     = rgba(112, 104, 92, 255)
	zineRed = rgba(232, 44, 30, 255)
)

func zinePart(name string) image.Image {
	data, err := zineFiles.ReadFile("zine/" + name)
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return img
}

// zine is one card being made.
type zine struct {
	dst   *image.RGBA
	paper *image.Gray
	r     *rand.Rand
}

func renderZine(dst *image.RGBA, c Card, art image.Image) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(c.Title + "|" + c.Artist))
	seed := h.Sum64()
	z := &zine{dst: dst, r: rand.New(rand.NewPCG(seed, 7)), paper: image.NewGray(image.Rect(0, 0, 600, 400))}
	if p := zinePart("paper.jpg"); p != nil {
		xdraw.Draw(z.paper, z.paper.Bounds(), p, p.Bounds().Min, xdraw.Src)
	}
	xdraw.Draw(dst, dst.Bounds(), solid(toner), image.Point{}, xdraw.Src)
	if back := zinePart(fmt.Sprintf("back%d.jpg", seed%zineBacks)); back != nil {
		xdraw.Draw(dst, dst.Bounds(), back, back.Bounds().Min, xdraw.Src)
	}

	if art == nil {
		art = zinePart("plato.jpg")
	}
	z.photo(art)
	if front := zinePart(fmt.Sprintf("front%d.webp", (seed>>8)%zineFronts)); front != nil {
		xdraw.Draw(dst, front.Bounds(), front, front.Bounds().Min, xdraw.Over)
	}

	const x0, right = 742.0, 1218.0
	z.state(c, x0, 78)
	bottom := z.title(c, x0, right, 128, 448)

	small := stack(typed, 28)
	if artist := artistOf(c, small); artist != "" {
		bottom += 40
		z.strip(fit(small, artist, 400, 0), small, x0, bottom, 28)
		bottom += 34
	}
	var facts []string
	if v := FormatViews(c.Views); v != "" {
		facts = append(facts, v)
	}
	if p := platformName(c.Platform); p != "" && p != artistOf(c, small) {
		facts = append(facts, strings.ToLower(p))
	}
	tiny := stack(typed, 24)
	if len(facts) > 0 {
		drawText(dst, tiny, strings.Join(facts, " / "), x0+4, bottom+30, solid(withAlpha(bone, 225)), 0)
	}

	wave(dst, image.Rect(350, 594, 1218, 650), c.Wave, 0.04, zineRed, bone)
	length := lengthOf(c)
	lw := textWidth(tiny, length, 0)
	drawText(dst, tiny, length, right-lw, 690, solid(bone), 0)
	if who := clean(tiny, c.Requester); who != "" {
		drawText(dst, tiny, fit(tiny, "asked by "+who, 490, 0), 352, 690, solid(withAlpha(bone, 225)), 0)
	}
	grain(dst, 5)
}

// photo tapes the cover to the page as a print with a paper border.
func (z *zine) photo(art image.Image) {
	if art == nil {
		return
	}
	w, h := 588, 331
	if b := art.Bounds(); float64(b.Dx())/float64(b.Dy()) < 1.45 {
		w, h = 408, 408
	}
	const edge = 15
	print := image.NewRGBA(image.Rect(0, 0, w+2*edge, h+2*edge))
	z.texture(print, milk)
	in := image.Rect(edge, edge, edge+w, edge+h)
	cover(print, in, art, xdraw.CatmullRom)
	for y := in.Min.Y; y < in.Max.Y; y++ { // ink on paper: calmer colours, firmer contrast, grain
		for x := in.Min.X; x < in.Max.X; x++ {
			p := print.RGBAAt(x, y)
			l := 0.299*float64(p.R) + 0.587*float64(p.G) + 0.114*float64(p.B)
			n := (z.r.Float64() - 0.5) * 30
			k := 0.80 + 0.22*float64(z.paper.GrayAt(x%600, y%400).Y)/210
			f := func(v uint8) uint8 {
				o := l + (float64(v)-l)*0.78
				return uint8(math.Max(0, math.Min(255, ((o-128)*1.14+126)*k+n)))
			}
			print.SetRGBA(x, y, color.RGBA{f(p.R), f(p.G), f(p.B), 255})
		}
	}
	tilt := -3.2
	if z.r.IntN(2) == 0 {
		tilt = 2.6
	}
	cx, cy := 392.0, 304.0
	z.paste(print, cx, cy, tilt, 1, 14)
	if tape := zinePart("tape.webp"); tape != nil {
		b := tape.Bounds()
		at := image.Pt(int(cx)-b.Dx()/2, int(cy)-print.Bounds().Dy()/2-b.Dy()/2+2)
		xdraw.Draw(z.dst, b.Add(at.Sub(b.Min)), tape, b.Min, xdraw.Over)
	}
}

// texture fills a scrap with paper of that colour.
func (z *zine) texture(img *image.RGBA, col color.NRGBA) {
	b := img.Bounds()
	ox, oy := z.r.IntN(600), z.r.IntN(400)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			k := float64(z.paper.GrayAt((x+ox)%600, (y+oy)%400).Y) / 212
			f := func(v uint8) uint8 { return uint8(math.Min(255, float64(v)*k)) }
			img.SetRGBA(b.Min.X+x, b.Min.Y+y, color.RGBA{f(col.R), f(col.G), f(col.B), 255})
		}
	}
}

// snip cuts a scrap to a slightly crooked four-sided shape; torn makes ragged ends.
func (z *zine) snip(img *image.RGBA, slack float64, torn bool) {
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	j := func() float64 { return z.r.Float64() * slack }
	l0, l1, r0, r1, t0, t1, b0, b1 := j(), j(), j(), j(), j(), j(), j(), j()
	phase := z.r.Float64() * 50
	rag := func(v float64) float64 {
		if !torn {
			return 0
		}
		v += phase
		return 3.2 + 2.2*math.Sin(v*0.19) + 1.5*math.Sin(v*0.53+1) + 1.1*math.Sin(v*1.31+2)
	}
	for y := 0; y < int(h); y++ {
		for x := 0; x < int(w); x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			d := min(fx-(l0+(l1-l0)*fy/h)-rag(fy), w-fx-(r0+(r1-r0)*fy/h)-rag(fy+90),
				fy-(t0+(t1-t0)*fx/w)-rag(fx+180), h-fy-(b0+(b1-b0)*fx/w)-rag(fx+270))
			a := math.Max(0, math.Min(1, d+0.5))
			if a == 1 && (!torn || d > 4) {
				continue
			}
			p := img.RGBAAt(x, y)
			if torn && d <= 4 { // bare fibre along the tear
				p = color.RGBA{248, 243, 232, 255}
			}
			img.SetRGBA(x, y, color.RGBA{uint8(float64(p.R) * a), uint8(float64(p.G) * a), uint8(float64(p.B) * a), uint8(255 * a)})
		}
	}
}

// paste puts a scrap down with its centre at (cx, cy), turned by deg, with a shadow.
func (z *zine) paste(img *image.RGBA, cx, cy, deg, scale, drop float64) {
	b := img.Bounds()
	sin, cos := math.Sincos(deg * math.Pi / 180)
	sin, cos = sin*scale, cos*scale
	mx, my := float64(b.Dx())/2, float64(b.Dy())/2
	at := func(dx, dy float64) f64.Aff3 {
		return f64.Aff3{cos, -sin, cx + dx - cos*mx + sin*my, sin, cos, cy + dy - sin*mx - cos*my}
	}
	dark := image.NewRGBA(b)
	for i := 3; i < len(img.Pix); i += 4 {
		dark.Pix[i] = uint8(float64(img.Pix[i]) * 0.16)
	}
	for _, o := range [][2]float64{{-0.1, 0.25}, {0.5, 0.4}, {0.15, 0.7}, {0.7, 0.85}, {0.35, 1.05}} {
		xdraw.ApproxBiLinear.Transform(z.dst, at(o[0]*drop, o[1]*drop), dark, b, xdraw.Over, nil)
	}
	xdraw.CatmullRom.Transform(z.dst, at(0, 0), img, b, xdraw.Over, nil)
}

// ink prints text on a scrap with small gaps in it, like worn type.
func (z *zine) ink(img *image.RGBA, faces []font.Face, s string, x, y float64, col color.NRGBA) {
	layer := image.NewRGBA(img.Bounds())
	drawText(layer, faces, s, x, y, solid(col), 0)
	ox, oy := z.r.IntN(600), z.r.IntN(400)
	mask := image.NewAlpha(img.Bounds())
	for py := 0; py < img.Bounds().Dy(); py++ {
		for px := 0; px < img.Bounds().Dx(); px++ {
			a := 255
			if v := int(z.paper.GrayAt((px+ox)%600, (py+oy)%400).Y); v > 232 {
				a = max(60, 255-(v-232)*14)
			}
			mask.SetAlpha(px, py, color.Alpha{A: uint8(a)})
		}
	}
	xdraw.DrawMask(img, img.Bounds(), layer, image.Point{}, mask, image.Point{}, xdraw.Over)
}

// zineWord is a word of the title with the type it is set in.
type zineWord struct {
	text, style string
	grow        float64 // evens out the fonts' different heights
}

// set returns the faces of a word at 2x, its ink height box and its scrap's size at 1x.
func (w zineWord) set(size float64) (faces []font.Face, width float64) {
	faces = stack(w.style, 2*size*w.grow)
	return faces, textWidth(faces, w.text, 0)/2 + size*0.42
}

func (z *zine) words(title string) []zineWord {
	kinds := []zineWord{{style: poster, grow: 0.94}, {style: typed, grow: 1.06}, {style: poster, grow: 0.94}, {style: marker, grow: 0.94}}
	k := z.r.IntN(len(kinds))
	var out []zineWord
	for _, f := range strings.Fields(title) {
		if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 {
			continue // lone dashes and bars
		}
		w := kinds[k%len(kinds)]
		k++
		w.text = f
		for _, r := range f {
			if unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) {
				w.style, w.grow = Heavy, 0.92
			}
		}
		if w.style == poster {
			w.text = strings.ToUpper(f)
		}
		out = append(out, w)
	}
	return out
}

// title lays the words out between top and bottom and returns where they end.
func (z *zine) title(c Card, x0, right, top, bottom float64) float64 {
	text := titleOf(c, Heavy)
	if !strings.ContainsRune(text, ' ') { // file names
		if i := strings.LastIndexByte(text, '.'); i > 0 && len(text)-i <= 5 {
			text = text[:i]
		}
		text = strings.ReplaceAll(text, "_", " ")
	}
	words := z.words(text)
	if len(words) == 0 {
		words = []zineWord{{"UNTITLED", poster, 0.94}}
	}
	var lines [][]zineWord
	size, lh := 0.0, 0.0
	for _, size = range []float64{84, 74, 65, 57, 50, 44} {
		lh = size * 1.34
		most := int((bottom - top) / lh)
		lines = nil
		ok := true
		x := math.Inf(1)
		for i, w := range words {
			_, ww := w.set(size)
			if x+ww > right-x0 {
				if len(lines) == most { // out of room: the last word becomes dots
					last := lines[most-1]
					last[len(last)-1] = zineWord{"...", poster, 0.94}
					ok = false
					break
				}
				lines, x = append(lines, nil), 0
			}
			if ww > right-x0 {
				ok = false
				faces, _ := w.set(size)
				w.text = fit(faces, w.text, 2*(right-x0-size*0.42), 0)
				_, ww = w.set(size)
			}
			lines[len(lines)-1] = append(lines[len(lines)-1], words[i])
			lines[len(lines)-1][len(lines[len(lines)-1])-1] = w
			x += ww + size*0.02
		}
		if ok && len(lines) <= 3 {
			break
		}
	}
	red := z.r.IntN(min(len(words), 4))
	pal := [][2]color.NRGBA{{bone, toner}, {milk, toner}, {toner, bone}, {ash, milk}}
	p, n := z.r.IntN(len(pal)), 0
	y := top + math.Max(0, (bottom-top-lh*float64(len(lines)))*0.42) + lh/2
	for _, line := range lines {
		x := x0
		for _, w := range line {
			col := pal[p%len(pal)]
			if n == red {
				col = [2]color.NRGBA{zineRed, toner}
			} else {
				p += 1 + z.r.IntN(2)
			}
			n++
			faces, ww := w.set(size)
			img := image.NewRGBA(image.Rect(0, 0, int(2*ww)+10, int(2*size*1.27)+10))
			z.texture(img, col[0])
			up, down := inkHeight(faces, w.text, size)
			z.ink(img, faces, w.text, float64(img.Bounds().Dx())/2-textWidth(faces, w.text, 0)/2, float64(img.Bounds().Dy())/2+(up-down)/2, col[1])
			z.snip(img, 9, false)
			turn := (z.r.Float64()*2 - 1) * math.Min(4.5, 700/ww/2.2)
			z.paste(img, x+ww/2, y+(z.r.Float64()*2-1)*size*0.05, turn, 0.5, 7)
			x += ww + size*0.02
		}
		y += lh
	}
	return y - lh/2
}

// inkHeight is how far a text reaches above and below its baseline. Words without tall
// or hanging letters keep a common line this way.
func inkHeight(faces []font.Face, s string, size float64) (up, down float64) {
	for _, r := range s {
		if f := pick(faces, r); f != nil {
			if b, _, ok := f.GlyphBounds(r); ok {
				up = math.Max(up, -float64(b.Min.Y)/64)
				down = math.Max(down, float64(b.Max.Y)/64)
			}
		}
	}
	return math.Max(up, size), down
}

// strip is a torn label with typed text; y is its middle.
func (z *zine) strip(s string, faces []font.Face, x, y, size float64) {
	w := textWidth(faces, s, 0)
	img := image.NewRGBA(image.Rect(0, 0, int(w)+52, int(size*1.9)))
	z.texture(img, bone)
	z.ink(img, faces, s, 26, float64(img.Bounds().Dy())/2+size*0.33, toner)
	z.snip(img, 3, true)
	z.paste(img, x+float64(img.Bounds().Dx())/2-4, y, -1.6, 1, 6)
}

// state is the red tag that says what the player is doing.
func (z *zine) state(c Card, x, y float64) {
	label, icon := stateOf(c)
	faces := stack(typed, 28)
	w := textWidth(faces, label, 0)
	img := image.NewRGBA(image.Rect(0, 0, int(w)+82, 50))
	z.texture(img, zineRed)
	drawIcon(img, icon, 30, 25, 10, toner)
	z.ink(img, faces, label, 54, 35, toner)
	z.snip(img, 4, false)
	z.paste(img, x+float64(img.Bounds().Dx())/2, y, 1.4, 1, 6)
}
