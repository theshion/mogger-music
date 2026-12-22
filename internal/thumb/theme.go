/*
 * Mogger Music - card colours
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Picks the colour people actually notice in a cover (not its average, which is
 * usually mud) and builds the few tones a card needs from it.
 */

package thumb

import (
	"hash/fnv"
	"image"
	"image/color"
	"math"

	xdraw "golang.org/x/image/draw"
)

// theme is one card's colours.
type theme struct {
	pop    color.NRGBA // bright accent on dark cards
	pop2   color.NRGBA // second accent, from the cover or a neighbour of pop
	deep   color.NRGBA // near-black tint for dark backgrounds
	flat   color.NRGBA // solid poster background, always light enough for black text
	mono   bool        // the cover has no colour of its own
	hue    float64
	hue2   float64
	stroke color.NRGBA // text on flat
}

// Brand hues used when there is no cover to read, picked by title.
var brandHues = []float64{14, 262, 338, 44, 168, 212}

func themeFor(art image.Image, seed string) theme {
	if art != nil {
		if h, h2, ok := dominantHues(art); ok {
			return makeTheme(h, h2, false)
		}
		t := makeTheme(40, 40, true) // black & white cover: warm paper and gold
		return t
	}
	f := fnv.New32a()
	_, _ = f.Write([]byte(seed))
	h := brandHues[int(f.Sum32()%uint32(len(brandHues)))]
	return makeTheme(h, h+46, false)
}

func makeTheme(h, h2 float64, mono bool) theme {
	t := theme{hue: h, hue2: h2, mono: mono, stroke: rgba(14, 12, 16, 255)}
	if mono {
		t.pop = rgba(244, 236, 220, 255)
		t.pop2 = rgba(214, 178, 110, 255)
		t.deep = rgba(17, 16, 18, 255)
		t.flat = rgba(232, 225, 211, 255)
		return t
	}
	popSat := 0.92
	if h > 64 && h < 170 {
		popSat = 0.74
	}
	t.pop = brighten(h, popSat, 0.60, 0.34)
	t.pop2 = brighten(h2, 0.88, 0.62, 0.34)
	t.deep = fromHSL(h, 0.38, 0.075)
	flatSat := 0.84
	if h > 64 && h < 170 { // full-strength greens glow like a highlighter
		flatSat = 0.62
	}
	t.flat = brighten(h, flatSat, 0.60, 0.38)
	return t
}

// brighten returns the hue at saturation s and at least lightness l, made lighter until
// its luminance reaches minLum (blue and purple need much more than yellow).
func brighten(h, s, l, minLum float64) color.NRGBA {
	c := fromHSL(h, s, l)
	for luminance(c) < minLum && l < 0.9 {
		l += 0.01
		c = fromHSL(h, s, l)
	}
	return c
}

// luminance is the WCAG relative luminance (0 black, 1 white).
func luminance(c color.NRGBA) float64 {
	f := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
}

// dominantHues finds the most noticeable hue and a second, clearly different one.
func dominantHues(art image.Image) (h, h2 float64, ok bool) {
	const n = 56
	tiny := image.NewRGBA(image.Rect(0, 0, n, n))
	cover(tiny, tiny.Bounds(), art, xdraw.ApproxBiLinear)
	const bins = 36
	var weight, sx, sy [bins]float64
	total := 0.0
	for i := 0; i < len(tiny.Pix); i += 4 {
		c := rgba(tiny.Pix[i], tiny.Pix[i+1], tiny.Pix[i+2], 255)
		hh, s, l := toHSL(c)
		chroma := s * (1 - math.Abs(2*l-1))
		if chroma < 0.12 {
			continue
		}
		w := chroma * chroma
		b := int(hh/360*bins) % bins
		weight[b] += w
		sx[b] += w * math.Cos(hh*math.Pi/180)
		sy[b] += w * math.Sin(hh*math.Pi/180)
		total += w
	}
	if total/(n*n) < 0.004 {
		return 0, 0, false
	}
	at := func(i int) int { return (i + bins) % bins }
	score := func(i int) float64 { return weight[at(i-1)]*0.5 + weight[i] + weight[at(i+1)]*0.5 }
	mean := func(i int) float64 {
		var x, y float64
		for d := -1; d <= 1; d++ {
			x += sx[at(i+d)]
			y += sy[at(i+d)]
		}
		return math.Mod(math.Atan2(y, x)*180/math.Pi+360, 360)
	}
	best := 0
	for i := 1; i < bins; i++ {
		if score(i) > score(best) {
			best = i
		}
	}
	h = mean(best)
	second := -1
	for i := 0; i < bins; i++ {
		d := math.Abs(float64(i - best))
		if d = math.Min(d, bins-d); d < 5 { // at least 50 degrees apart
			continue
		}
		if second < 0 || score(i) > score(second) {
			second = i
		}
	}
	if second >= 0 && score(second) > score(best)*0.08 {
		return h, mean(second), true
	}
	return h, h + 40, true
}
