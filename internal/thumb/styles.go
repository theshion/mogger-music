/*
 * Mogger Music - card styles
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 *   vinyl   a record sliding out of its sleeve, dark, tinted by the cover
 *   poster  a flat gig poster in the cover's own colour, black type
 *   cinema  the cover edge to edge, like a film still, with the title at the bottom
 *
 * Cards are mostly seen on phones at about a quarter of their size, so the title is
 * huge and nothing is smaller than 22px.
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
)

// ---------------------------------------------------------------- vinyl

func renderVinyl(dst *image.RGBA, c Card, art image.Image, t theme) {
	xdraw.Draw(dst, dst.Bounds(), solid(t.deep), image.Point{}, xdraw.Src)
	// Two pools of light: one behind the record, a weaker one in the far corner.
	glow(dst, 430, 300, 560, withAlpha(t.pop, 92))
	glow(dst, 1240, 720, 460, withAlpha(t.pop2, 46))
	grain(dst, 7)

	const (
		x0    = 740.0
		right = 1216.0
	)
	sleeve := image.Rect(64, 104, 504, 544)
	mid := float64(sleeve.Min.Y+sleeve.Max.Y) / 2

	// The record, half out of the sleeve. Its label carries the cover too.
	cx, r := 490.0, 206.0
	shadow(dst, image.Rect(int(cx-r), int(mid-r)+16, int(cx+r), int(mid+r)+16), r, 34, rgba(0, 0, 0, 190))
	record(dst, cx, mid, r, art, t)

	shadow(dst, sleeve.Add(image.Pt(6, 18)), 14, 34, rgba(0, 0, 0, 215))
	tile := image.NewRGBA(sleeve)
	if art != nil {
		cover(tile, sleeve, art, xdraw.CatmullRom)
	} else {
		sleeveArt(tile, sleeve, t, c.Title)
	}
	// Printed-cardboard feel: a soft sheen and a darker spine on the opening side.
	xdraw.Draw(tile, sleeve, linear{sleeve, []color.NRGBA{withAlpha(white, 34), withAlpha(white, 0), withAlpha(white, 0), withAlpha(white, 14)}, math.Pi / 4}, image.Point{}, xdraw.Over)
	edge := image.Rect(sleeve.Max.X-26, sleeve.Min.Y, sleeve.Max.X, sleeve.Max.Y)
	xdraw.Draw(tile, edge, linear{edge, []color.NRGBA{rgba(0, 0, 0, 0), rgba(0, 0, 0, 80)}, 0}, image.Point{}, xdraw.Over)
	fill(dst, roundRect{sleeve, 14}, tile)

	drawBrand(dst, 64, 66, t.pop, white)
	drawState(dst, right, 66, c, t.pop, white)

	// Title block, centred against the sleeve.
	title := titleOf(c, Heavy)
	faces, lines, size := bigTitle(Heavy, title, right-x0, 3, 82, 72, 62, 54)
	lh := size * 1.02
	artistFaces := stack(Semi, 32)
	artist := artistOf(c, artistFaces)
	block := lh*float64(len(lines)) + 52
	y := mid - block/2 + size*0.80
	for _, line := range lines {
		drawText(dst, faces, line, x0, y, solid(white), -size*0.012)
		y += lh
	}
	if artist != "" {
		drawText(dst, artistFaces, fit(artistFaces, artist, right-x0, 0), x0, y-size*0.80+44, solid(t.pop), 0)
	}
	facts(dst, c, x0, float64(sleeve.Max.Y)-4, right-x0, withAlpha(white, 178))

	wave(dst, image.Rect(64, 586, 1216, 646), c.Wave, 0.03, t.pop, withAlpha(white, 70))
	footer(dst, c, 64, 1216, 688, white, withAlpha(white, 160))
}

// record draws a vinyl: grooves, two light sweeps and a label in the middle.
func record(dst *image.RGBA, cx, cy, r float64, art image.Image, t theme) {
	label := r * 0.36
	b := circle{cx, cy, r}.Bounds()
	img := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Hypot(dx, dy)
			if d > r+1 {
				continue
			}
			v := 20.0 + 5*math.Sin(d*2.1) // fine grooves
			if g := math.Mod(d, 27); g < 1.6 && d < r-8 {
				v -= 9 // gap between tracks
			}
			ang := math.Atan2(dy, dx)
			sweep := math.Pow(math.Abs(math.Cos(ang+0.95)), 22) + 0.55*math.Pow(math.Abs(math.Cos(ang+0.45)), 60)
			lit := sweep * 0.42
			if d > r-3 {
				v, lit = 46, lit+0.05 // the rim catches light
			}
			tone := mix(rgba(uint8(v), uint8(v), uint8(v+2), 255), mix(t.pop, white, 0.35), math.Min(lit, 0.6))
			img.SetRGBA(x, y, color.RGBA{tone.R, tone.G, tone.B, 255})
		}
	}
	fill(dst, circle{cx, cy, r}, img)
	lb := circle{cx, cy, label}.Bounds()
	inner := image.NewRGBA(lb)
	if art != nil {
		cover(inner, lb, art, xdraw.ApproxBiLinear)
		xdraw.Draw(inner, lb, solid(withAlpha(t.pop, 150)), image.Point{}, xdraw.Over)
	} else {
		xdraw.Draw(inner, lb, solid(t.pop), image.Point{}, xdraw.Src)
	}
	fill(dst, circle{cx, cy, label + 3}, solid(rgba(10, 10, 12, 255)))
	fill(dst, circle{cx, cy, label}, inner)
	fill(dst, circle{cx, cy, 9}, solid(rgba(10, 10, 12, 255)))
}

// ---------------------------------------------------------------- poster

func renderPoster(dst *image.RGBA, c Card, art image.Image, t theme) {
	ink := t.stroke
	xdraw.Draw(dst, dst.Bounds(), solid(t.flat), image.Point{}, xdraw.Src)

	// Picture block, top right, bleeding off both edges. 16:9, so YouTube covers stay whole.
	pic := image.Rect(560, 0, W, 405)
	if art != nil {
		cover(dst, pic, art, xdraw.CatmullRom)
	} else {
		posterArt(dst, pic, t, c.Title)
	}

	drawBrand(dst, 56, 74, ink, ink)

	// Facts, stacked like the small print of a gig poster.
	small := stack(Semi, 25)
	y := 150.0
	rule := func(at float64) {
		fill(dst, roundRect{image.Rect(56, int(at), 512, int(at)+3), 0}, solid(ink))
	}
	for _, row := range posterRows(c) {
		rule(y - 33)
		drawText(dst, small, row[0], 56, y, solid(withAlpha(ink, 170)), 0)
		v := fit(small, clean(small, row[1]), 280, 0)
		drawText(dst, small, v, 512-textWidth(small, v, 0), y, solid(ink), 0)
		y += 48
	}
	rule(y - 33)
	stateBlock(dst, 56, 326, c, ink, t.flat)

	// The title is the poster.
	title := titleOf(c, Heavy)
	faces, lines, size := bigTitle(Heavy, title, 1168, 1, 138, 122, 106)
	if cut(faces, lines, title, 1168) {
		faces, lines, size = bigTitle(Heavy, title, 1168, 2, 92, 82, 72)
	}
	lh := size * 0.98
	top := 405 + (238-lh*float64(len(lines))-46)/2
	ty := top + size*0.80
	for _, line := range lines {
		drawText(dst, faces, line, 52, ty, solid(ink), -size*0.02)
		ty += lh
	}
	artistFaces := stack(Semi, 34)
	if artist := artistOf(c, artistFaces); artist != "" {
		drawText(dst, artistFaces, fit(artistFaces, artist, 1160, 0), 56, ty-size*0.80+38, solid(ink), 0)
	}
	wave(dst, image.Rect(56, 652, 1224, 704), c.Wave, 0.03, ink, withAlpha(ink, 92))
}

func posterRows(c Card) [][2]string {
	rows := [][2]string{{"Length", lengthOf(c)}}
	if v := FormatViews(c.Views); v != "" {
		rows = append(rows, [2]string{"Views", strings.TrimSuffix(strings.TrimSuffix(v, " views"), " view")})
	} else if p := platformName(c.Platform); p != "" {
		rows = append(rows, [2]string{"From", p})
	}
	if c.Requester != "" {
		rows = append(rows, [2]string{"Requested by", c.Requester})
	}
	return rows
}

// posterArt fills the picture block when a track has no cover: big flat shapes.
func posterArt(dst *image.RGBA, r image.Rectangle, t theme, title string) {
	xdraw.Draw(dst, r, solid(t.stroke), image.Point{}, xdraw.Src)
	pic := image.NewRGBA(r)
	w, h := float64(r.Dx()), float64(r.Dy())
	x, y := float64(r.Min.X), float64(r.Min.Y)
	fill(pic, circle{x + w*0.30, y + h*0.62, h * 0.44}, solid(t.pop))
	fill(pic, circle{x + w*0.30, y + h*0.62, h * 0.15}, solid(t.stroke))
	for i, v := range fakeWave(title, 9) {
		bh := h * (0.18 + v*0.68)
		bar := image.Rect(int(x+w*0.60)+i*30, int(y+h-bh), int(x+w*0.60)+i*30+20, r.Max.Y)
		fill(pic, roundRect{bar, 0}, solid(t.pop2))
	}
	xdraw.Draw(dst, r, pic, r.Min, xdraw.Over)
}

// ---------------------------------------------------------------- cinema

func renderCinema(dst *image.RGBA, c Card, art image.Image, t theme) {
	if art != nil {
		b := art.Bounds()
		if float64(b.Dx())/float64(b.Dy()) >= 1.45 {
			cover(dst, dst.Bounds(), art, xdraw.CatmullRom)
		} else { // square covers: keep them whole on the right, blur the rest
			xdraw.Copy(dst, image.Point{}, blurred(art, W, H, 56), dst.Bounds(), xdraw.Src, nil)
			xdraw.Draw(dst, dst.Bounds(), solid(withAlpha(t.deep, 120)), image.Point{}, xdraw.Over)
			sq := image.Rect(W-H, 0, W, H)
			tile := image.NewRGBA(sq)
			cover(tile, sq, art, xdraw.CatmullRom)
			xdraw.DrawMask(dst, sq, tile, sq.Min, linear{image.Rect(sq.Min.X, 0, sq.Min.X+440, H),
				[]color.NRGBA{withAlpha(white, 0), withAlpha(white, 40), withAlpha(white, 128), withAlpha(white, 215), white}, 0}, sq.Min, xdraw.Over)
		}
	} else {
		sleeveArt(dst, dst.Bounds(), t, c.Title)
	}
	// Scrims: the bottom has to carry text over any picture, the top only the brand.
	// Behind the text the picture also melts into a blur, or stripes and faces would
	// cut through the letters.
	soft := image.NewRGBA(dst.Bounds())
	xdraw.Copy(soft, image.Point{}, blurred(dst, W, H, 40), soft.Bounds(), xdraw.Src, nil)
	melt := image.Rect(0, 330, W, H)
	xdraw.DrawMask(dst, melt, soft, melt.Min, linear{melt, []color.NRGBA{withAlpha(white, 0), white, white, white}, math.Pi / 2}, melt.Min, xdraw.Over)
	bottom := image.Rect(0, 190, W, H)
	xdraw.Draw(dst, bottom, linear{bottom, []color.NRGBA{withAlpha(t.deep, 0), withAlpha(t.deep, 150),
		withAlpha(t.deep, 235), withAlpha(t.deep, 252)}, math.Pi / 2}, image.Point{}, xdraw.Over)
	topBand := image.Rect(0, 0, W, 150)
	xdraw.Draw(dst, topBand, linear{topBand, []color.NRGBA{withAlpha(t.deep, 200), withAlpha(t.deep, 0)}, math.Pi / 2}, image.Point{}, xdraw.Over)

	drawBrand(dst, 56, 68, t.pop, white)
	drawState(dst, W-56, 68, c, t.pop, white)

	title := titleOf(c, Heavy)
	faces, lines, size := bigTitle(Heavy, title, 1168, 2, 104, 90, 78, 68)
	lh := size
	artistFaces := stack(Semi, 34)
	y := 512 - lh*float64(len(lines)-1)
	for _, line := range lines {
		drawText(dst, faces, line, 54, y, solid(white), -size*0.015)
		y += lh
	}
	if artist := artistOf(c, artistFaces); artist != "" {
		artist = fit(artistFaces, artist, 700, 0)
		end := drawText(dst, artistFaces, artist, 56, 578, solid(t.pop), 0)
		facts(dst, c, end+28, 578, W-56-end-28, withAlpha(white, 190))
	} else {
		facts(dst, c, 56, 578, 1168, withAlpha(white, 190))
	}
	wave(dst, image.Rect(56, 604, 1224, 654), c.Wave, 0.03, t.pop, withAlpha(white, 88))
	footer(dst, c, 56, 1224, 692, white, withAlpha(white, 170))
}

// ---------------------------------------------------------------- shared parts

// drawBrand is the wordmark with a small level meter.
func drawBrand(dst *image.RGBA, x, baseline float64, mark, text color.NRGBA) {
	for i, h := range []int{12, 24, 17, 28} {
		bx := int(x) + i*9
		fill(dst, roundRect{image.Rect(bx, int(baseline)-h+2, bx+6, int(baseline)+2), 1.5}, solid(mark))
	}
	drawText(dst, stack(Display, 24), "MOGGER", x+48, baseline, solid(text), 0.4)
}

func stateOf(c Card) (label, icon string) {
	s := strings.ToLower(strings.TrimSpace(c.Status))
	switch {
	case s == "paused":
		return "Paused", "pause"
	case s == "muted":
		return "Muted", "stop"
	case s != "":
		return strings.ToUpper(s[:1]) + s[1:], "play"
	case c.Duration <= 0:
		return "Live", "dot"
	case c.IsVideo:
		return "Now streaming", "play"
	}
	return "Now playing", "play"
}

// drawState writes the state right-aligned, with its transport symbol.
func drawState(dst *image.RGBA, right, baseline float64, c Card, mark, text color.NRGBA) {
	label, icon := stateOf(c)
	faces := stack(Semi, 28)
	w := textWidth(faces, label, 0)
	drawText(dst, faces, label, right-w, baseline, solid(text), 0)
	drawIcon(dst, icon, right-w-22, baseline-10, 11, mark)
}

// stateBlock is the poster's inverted label.
func stateBlock(dst *image.RGBA, x, y float64, c Card, bg, fg color.NRGBA) {
	label, icon := stateOf(c)
	faces := stack(Semi, 28)
	w := textWidth(faces, label, 0)
	r := image.Rect(int(x), int(y), int(x+w)+78, int(y)+52)
	fill(dst, roundRect{r, 0}, solid(bg))
	drawIcon(dst, icon, x+28, y+26, 11, fg)
	drawText(dst, faces, label, x+54, y+36, solid(fg), 0)
}

// drawIcon draws a transport symbol centred on (cx, cy), r is half its height.
func drawIcon(dst *image.RGBA, icon string, cx, cy, r float64, c color.NRGBA) {
	switch icon {
	case "pause":
		for _, dx := range []float64{-r * 0.8, r * 0.2} {
			fill(dst, roundRect{image.Rect(int(cx+dx), int(cy-r), int(cx+dx+r*0.62), int(cy+r)), 1}, solid(c))
		}
	case "stop":
		fill(dst, roundRect{image.Rect(int(cx-r*0.85), int(cy-r*0.85), int(cx+r*0.85), int(cy+r*0.85)), 1}, solid(c))
	case "dot":
		fill(dst, circle{cx, cy, r * 0.75}, solid(c))
	default:
		fill(dst, triangle{cx, cy, r}, solid(c))
	}
}

// facts is one line of details: 612.3M views   YouTube. The length sits under the wave.
func facts(dst *image.RGBA, c Card, x, baseline, width float64, col color.NRGBA) {
	faces := stack(Semi, 27)
	limit := x + width
	var items []string
	if v := FormatViews(c.Views); v != "" {
		items = append(items, v)
	}
	if p := platformName(c.Platform); p != "" {
		items = append(items, p)
	}
	for i, it := range items {
		w := textWidth(faces, it, 0)
		if i > 0 {
			if x+30+w > limit {
				return
			}
			fill(dst, circle{x + 15, baseline - 9, 3}, solid(col))
			x += 30
		}
		x = drawText(dst, faces, it, x, baseline, solid(col), 0)
	}
}

func footer(dst *image.RGBA, c Card, x, right, baseline float64, strong, weak color.NRGBA) {
	faces, bold := stack(Regular, 25), stack(Semi, 25)
	drawTimes := lengthOf(c)
	tw := textWidth(bold, drawTimes, 0)
	drawText(dst, bold, drawTimes, right-tw, baseline, solid(strong), 0)
	if who := clean(bold, c.Requester); who != "" {
		end := drawText(dst, faces, "Requested by ", x, baseline, solid(weak), 0)
		drawText(dst, bold, fit(bold, who, right-tw-40-end, 0), end, baseline, solid(strong), 0)
	}
}

// wave draws the loudness bars mirrored around the middle line; the first share of
// them is lit, as if the song had just started.
func wave(dst *image.RGBA, r image.Rectangle, bars []float64, lit float64, on, off color.NRGBA) {
	n := len(bars)
	if n == 0 {
		return
	}
	step := float64(r.Dx()) / float64(n)
	bw := math.Max(3, math.Round(step*0.56))
	mid := float64(r.Min.Y+r.Max.Y) / 2
	for i, v := range bars {
		h := math.Max(bw, v*float64(r.Dy()))
		x := math.Round(float64(r.Min.X) + float64(i)*step)
		bar := image.Rect(int(x), int(math.Round(mid-h/2)), int(x+bw), int(math.Round(mid+h/2)))
		col := off
		if float64(i)/float64(n) < lit {
			col = on
		}
		fill(dst, roundRect{bar, bw / 2}, solid(col))
	}
}

// glow paints one soft round light.
func glow(dst *image.RGBA, cx, cy, r float64, c color.NRGBA) {
	const s = 10
	small := image.NewNRGBA(image.Rect(0, 0, W/s, H/s))
	for y := 0; y < H/s; y++ {
		for x := 0; x < W/s; x++ {
			d := math.Hypot((float64(x)+0.5)*s-cx, (float64(y)+0.5)*s-cy) / r
			if d < 1 {
				k := (1 - d) * (1 - d) * (1 + 2*d) // smoothstep falloff
				small.SetNRGBA(x, y, withAlpha(c, uint8(float64(c.A)*k)))
			}
		}
	}
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), small, small.Bounds(), xdraw.Over, nil)
}

// grain adds fine film noise, which also hides banding in dark gradients.
func grain(dst *image.RGBA, amount int) {
	seed := uint32(2463534242)
	for i := 0; i < len(dst.Pix); i += 4 {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		d := int(seed%uint32(2*amount+1)) - amount
		for k := 0; k < 3; k++ {
			dst.Pix[i+k] = uint8(max(0, min(255, int(dst.Pix[i+k])+d)))
		}
	}
}

// sleeveArt is the artwork for tracks without a cover: rings around the first letter.
func sleeveArt(dst *image.RGBA, r image.Rectangle, t theme, title string) {
	xdraw.Draw(dst, r, solid(t.pop), image.Point{}, xdraw.Src)
	pic := image.NewRGBA(r)
	side := float64(min(r.Dx(), r.Dy()))
	cx, cy := float64(r.Min.X)+float64(r.Dx())*0.5, float64(r.Min.Y)+float64(r.Dy())*0.5
	if r.Dx() > r.Dy()*3/2 {
		cx, cy = float64(r.Max.X)-side*0.42, float64(r.Min.Y)+side*0.40
	}
	inkC := t.stroke
	tones := []color.NRGBA{mix(t.pop, t.pop2, 0.55), t.pop2, inkC}
	for i, k := range []float64{0.62, 0.47, 0.33} {
		fill(pic, circle{cx, cy, side * k}, solid(tones[i]))
	}
	letter := "M"
	size := side * 0.34
	faces := stack(Display, math.Round(size))
	for _, ch := range title {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			if pick(faces, ch) != nil {
				letter = strings.ToUpper(string(ch))
			}
			break
		}
	}
	drawText(pic, faces, letter, cx-textWidth(faces, letter, 0)/2, cy+size*0.36, solid(t.pop), 0)
	xdraw.Draw(dst, r, pic, r.Min, xdraw.Over)
}

func titleOf(c Card, style string) string {
	if t := clean(stack(style, 60), c.Title); t != "" {
		return t
	}
	return "Untitled track"
}

func artistOf(c Card, faces []font.Face) string {
	if a := clean(faces, strings.TrimSuffix(c.Artist, " - Topic")); a != "" {
		return a
	}
	return platformName(c.Platform)
}

func lengthOf(c Card) string {
	if c.Duration <= 0 {
		return "Live"
	}
	return FormatDuration(c.Duration)
}

// bigTitle picks the largest size at which the whole title fits in maxLines lines, or
// the smallest size with an ellipsis.
func bigTitle(style, title string, width float64, maxLines int, sizes ...float64) ([]font.Face, []string, float64) {
	for i, size := range sizes {
		faces := stack(style, size)
		lines := wrap(faces, title, width, maxLines)
		if i == len(sizes)-1 || !cut(faces, lines, title, width) {
			return faces, lines, size
		}
	}
	return nil, nil, 0
}

// cut reports whether wrapping lost text or a single word had to be shortened.
func cut(faces []font.Face, lines []string, title string, width float64) bool {
	for _, w := range strings.Fields(title) {
		if textWidth(faces, w, 0) > width {
			return true
		}
	}
	return len(lines) > 0 && strings.HasSuffix(lines[len(lines)-1], "…") && !strings.HasSuffix(title, "…")
}
