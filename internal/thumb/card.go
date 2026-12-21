/*
 * Mogger Music - now-playing cards
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Draws the 1280x720 "now playing" picture sent with every track: the cover blurred
 * as the backdrop, the artwork as a rounded tile, title, artist, stats, a progress bar
 * and the Mogger Music mark. Colors follow the cover so every card looks different.
 */

package thumb

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	W = 1280
	H = 720

	Brand = "MOGGER MUSIC"
)

// Card is what goes on a now-playing picture.
type Card struct {
	Title     string
	Artist    string // channel / uploader
	Views     string
	Duration  int32 // seconds
	Requester string
	Platform  string
	CoverURL  string
	IsVideo   bool
	Status    string // badge text, default NOW PLAYING
}

// Default palette (no cover): violet -> pink -> orange.
var (
	defaultA = rgba(139, 92, 246, 255)
	defaultB = rgba(236, 72, 153, 255)
	defaultC = rgba(249, 115, 22, 255)
	ink      = rgba(12, 10, 22, 255)
	white    = rgba(255, 255, 255, 255)
)

// ---------------------------------------------------------------- public API

// Generate renders the card into dir (cached by content) and returns the JPEG path.
func Generate(ctx context.Context, c Card, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("v1|%s|%s|%s|%d|%s|%s|%s|%t|%s",
		c.Title, c.Artist, c.Views, c.Duration, c.Requester, c.Platform, c.CoverURL, c.IsVideo, c.Status)))
	path := filepath.Join(dir, "card_"+hex.EncodeToString(sum[:10])+".jpg")
	if st, err := os.Stat(path); err == nil && st.Size() > 0 {
		now := time.Now()
		_ = os.Chtimes(path, now, now) // keep it away from the idle-file sweep
		return path, nil
	}

	var art image.Image
	if c.CoverURL != "" {
		if img, err := FetchCover(ctx, c.CoverURL); err == nil {
			art = img
		}
	}
	img := Render(c, art)

	tmp, err := os.CreateTemp(dir, "card_*.tmp")
	if err != nil {
		return "", err
	}
	if err = jpeg.Encode(tmp, img, &jpeg.Options{Quality: 90}); err == nil {
		err = tmp.Close()
	} else {
		_ = tmp.Close()
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return path, nil
}

var httpClient = &http.Client{Timeout: 12 * time.Second}

var ytID = regexp.MustCompile(`^https?://i\d?\.ytimg\.com/vi(?:_webp)?/([A-Za-z0-9_-]{6,20})/`)

// FetchCover downloads the artwork. For YouTube it tries the sharp 1280x720 frame first.
func FetchCover(ctx context.Context, url string) (image.Image, error) {
	urls := []string{url}
	if m := ytID.FindStringSubmatch(url); m != nil {
		urls = []string{
			"https://i.ytimg.com/vi/" + m[1] + "/maxresdefault.jpg",
			"https://i.ytimg.com/vi/" + m[1] + "/sddefault.jpg",
			url,
		}
	}
	var last error
	for _, u := range urls {
		img, err := fetchImage(ctx, u)
		if err == nil {
			return trimBars(img), nil
		}
		last = err
	}
	return nil, last
}

func fetchImage(ctx context.Context, url string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; MoggerMusic)")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cover: HTTP %d", resp.StatusCode)
	}
	img, _, err := image.Decode(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	if b.Dx() < 90 || b.Dy() < 90 { // YouTube's "no thumbnail" placeholder is 120x90
		return nil, errors.New("cover: too small")
	}
	return img, nil
}

// trimBars cuts the black letterbox bars YouTube puts on 4:3 thumbnails.
func trimBars(img image.Image) image.Image {
	b := img.Bounds()
	dark := func(y int) bool {
		step := max(1, b.Dx()/48)
		var sum, n float64
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bb, _ := img.At(x, y).RGBA()
			sum += (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bb)) / 257
			n++
		}
		return sum/n < 14
	}
	top, bottom := b.Min.Y, b.Max.Y
	for top < b.Max.Y && dark(top) {
		top++
	}
	for bottom > top && dark(bottom-1) {
		bottom--
	}
	cut := (top - b.Min.Y) + (b.Max.Y - bottom)
	if cut == 0 || cut > b.Dy()*35/100 || bottom-top < 60 {
		return img
	}
	if s, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return s.SubImage(image.Rect(b.Min.X, top, b.Max.X, bottom))
	}
	return img
}

// ---------------------------------------------------------------- rendering

type palette struct {
	a, b, c color.NRGBA // gradient stops
	glow    color.NRGBA
}

func paletteFor(art image.Image) palette {
	if art == nil {
		return palette{defaultA, defaultB, defaultC, defaultB}
	}
	h, s, _ := toHSL(averageColor(art))
	if s < 0.12 { // grey / black & white cover: fall back to the brand colors
		return palette{defaultA, defaultB, defaultC, defaultB}
	}
	// Analogous colors leaning toward magenta/blue read as "neon" on any cover.
	a := fromHSL(h+20, 0.88, 0.62)
	b := fromHSL(h-15, 0.9, 0.62)
	c := fromHSL(h-50, 0.88, 0.62)
	return palette{a, b, c, b}
}

// Render draws the card. art may be nil (Telegram files, direct links).
func Render(c Card, art image.Image) *image.RGBA {
	fontMu.Lock()
	defer fontMu.Unlock()

	p := paletteFor(art)
	dst := image.NewRGBA(image.Rect(0, 0, W, H))

	// Backdrop: blurred cover (or the palette), darkened so text stays readable.
	if art != nil {
		xdraw.Copy(dst, image.Point{}, blurred(art, W, H, 56), dst.Bounds(), xdraw.Src, nil)
	} else {
		xdraw.Draw(dst, dst.Bounds(), linear{dst.Bounds(), []color.NRGBA{
			mix(p.a, ink, 0.35), mix(p.b, ink, 0.45), mix(p.c, ink, 0.55)}, 0.5}, image.Point{}, xdraw.Src)
	}
	xdraw.Draw(dst, dst.Bounds(), linear{dst.Bounds(), []color.NRGBA{
		withAlpha(ink, 225), withAlpha(ink, 190), withAlpha(ink, 150)}, 0}, image.Point{}, xdraw.Over)
	aura(dst, p)
	xdraw.Draw(dst, dst.Bounds(), linear{dst.Bounds(), []color.NRGBA{
		withAlpha(ink, 0), withAlpha(ink, 0), withAlpha(ink, 170)}, math.Pi / 2}, image.Point{}, xdraw.Over)

	// Artwork tile.
	artRect := image.Rect(80, 140, 500, 560)
	shadow(dst, artRect.Add(image.Pt(0, 14)), 44, 36, withAlpha(p.glow, 150))
	tile := image.NewRGBA(artRect)
	if art != nil {
		cover(tile, artRect, art, xdraw.CatmullRom)
	} else {
		placeholderArt(tile, artRect, p, c.Title)
	}
	fill(dst, roundRect{artRect, 44}, tile)
	ring(dst, artRect, 44)

	x0, right := 568.0, 1200.0
	width := right - x0

	// Badge: "● NOW PLAYING" on a gradient pill.
	status := strings.ToUpper(strings.TrimSpace(c.Status))
	if status == "" {
		status = "NOW PLAYING"
		if c.IsVideo {
			status = "NOW STREAMING"
		}
	}
	badgeFaces := stack(Display, 17)
	bw := textWidth(badgeFaces, status, 2.2) + 64
	badge := image.Rect(int(x0), 150, int(x0+bw), 194)
	fill(dst, roundRect{badge, 22}, linear{badge, []color.NRGBA{p.a, p.b, p.c}, 0})
	fill(dst, circle{x0 + 24, 172, 6}, solid(white))
	drawText(dst, badgeFaces, status, x0+40, 179, solid(white), 2.2)

	// Title (two lines max) and artist.
	titleFaces := stack(Heavy, 66)
	title := clean(titleFaces, c.Title)
	if title == "" {
		title = "Untitled track"
	}
	lines := wrap(titleFaces, title, width, 2)
	y := 282.0
	if len(lines) == 1 { // keep the text block centred next to the artwork
		y += 37
	}
	for _, line := range lines {
		drawText(dst, titleFaces, line, x0, y, solid(white), -0.5)
		y += 74
	}
	artistFaces := stack(Regular, 31)
	artist := clean(artistFaces, c.Artist)
	if artist == "" {
		artist = platformName(c.Platform)
	}
	if artist != "" {
		drawText(dst, artistFaces, fit(artistFaces, artist, width, 0), x0, y-16, solid(withAlpha(white, 190)), 0)
	}

	// Chips: duration · views · AUDIO / VIDEO.
	chipFaces := stack(Semi, 22)
	chips := []string{}
	if c.Duration > 0 {
		chips = append(chips, FormatDuration(c.Duration))
	} else {
		chips = append(chips, "LIVE")
	}
	if v := FormatViews(c.Views); v != "" {
		chips = append(chips, v)
	}
	if c.IsVideo {
		chips = append(chips, "VIDEO")
	} else {
		chips = append(chips, "AUDIO")
	}
	cx := x0
	for _, chip := range chips {
		cw := textWidth(chipFaces, chip, 0.5) + 36
		if cx+cw > right {
			break
		}
		r := image.Rect(int(cx), 452, int(cx+cw), 494)
		fill(dst, roundRect{r, 21}, solid(withAlpha(white, 30)))
		drawText(dst, chipFaces, chip, cx+18, 481, solid(white), 0.5)
		cx += cw + 12
	}

	// Progress bar with the knob at the start.
	barY := 540.0
	track := image.Rect(int(x0), int(barY), int(right), int(barY)+10)
	fill(dst, roundRect{track, 5}, solid(withAlpha(white, 55)))
	done := image.Rect(int(x0), int(barY), int(x0+width*0.035)+10, int(barY)+10)
	fill(dst, roundRect{done, 5}, linear{track, []color.NRGBA{p.a, p.b, p.c}, 0})
	knobX := float64(done.Max.X) - 5
	shadow(dst, image.Rect(int(knobX)-12, int(barY)-7, int(knobX)+12, int(barY)+17), 12, 10, withAlpha(p.b, 200))
	fill(dst, circle{knobX, barY + 5, 12}, solid(white))
	timeFaces := stack(Semi, 21)
	drawText(dst, timeFaces, "0:00", x0, barY+44, solid(withAlpha(white, 200)), 0.5)
	end := "LIVE"
	if c.Duration > 0 {
		end = FormatDuration(c.Duration)
	}
	drawText(dst, timeFaces, end, right-textWidth(timeFaces, end, 0.5), barY+44, solid(withAlpha(white, 200)), 0.5)

	// Brand mark (top left) and "live in vc" (top right).
	eqBars(dst, 80, 92, p, c.Title)
	brandFaces := stack(Display, 19)
	drawText(dst, brandFaces, Brand, 136, 92, solid(white), 3)
	liveFaces := stack(Semi, 20)
	live := "LIVE IN VC"
	lw := textWidth(liveFaces, live, 2)
	fill(dst, circle{right - lw - 18, 85, 6}, solid(p.b))
	drawText(dst, liveFaces, live, right-lw, 92, solid(withAlpha(white, 220)), 2)

	// Footer: who asked for it, and the source.
	footFaces := stack(Regular, 23)
	footBold := stack(Semi, 23)
	if req := clean(footBold, c.Requester); req != "" {
		end := drawText(dst, footFaces, "requested by ", 80, 650, solid(withAlpha(white, 160)), 0)
		drawText(dst, footBold, fit(footBold, req, 900-end, 0), end, 650, solid(white), 0)
	}
	if src := platformName(c.Platform); src != "" {
		label := "via " + src
		drawText(dst, footFaces, label, right-textWidth(footFaces, label, 0), 650, solid(withAlpha(white, 160)), 0)
	}
	return dst
}

// aura paints two soft color blobs, the "glow" behind everything.
func aura(dst *image.RGBA, p palette) {
	small := image.NewRGBA(image.Rect(0, 0, 128, 72))
	fill(small, circle{112, 6, 34}, solid(withAlpha(p.a, 120)))
	fill(small, circle{18, 70, 30}, solid(withAlpha(p.c, 90)))
	fill(small, circle{70, 40, 18}, solid(withAlpha(p.b, 40)))
	for i := 0; i < 4; i++ {
		boxBlur(small, 6)
	}
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), small, small.Bounds(), xdraw.Over, nil)
}

// ring is a thin light border that lifts the artwork off the backdrop.
func ring(dst *image.RGBA, r image.Rectangle, radius float64) {
	outer := roundRect{r, radius}
	inner := roundRect{r.Inset(2), radius - 2}
	mask := image.NewAlpha(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			a := outer.At(x, y).(color.Alpha).A
			b := inner.At(x, y).(color.Alpha).A
			if a > b {
				mask.SetAlpha(x, y, color.Alpha{A: (a - b) / 4})
			}
		}
	}
	xdraw.DrawMask(dst, r, solid(white), image.Point{}, mask, r.Min, xdraw.Over)
}

// placeholderArt fills the tile when there is no cover: gradient + big initial.
func placeholderArt(tile *image.RGBA, r image.Rectangle, p palette, title string) {
	xdraw.Draw(tile, r, linear{r, []color.NRGBA{p.a, p.b, p.c}, math.Pi / 4}, image.Point{}, xdraw.Src)
	fill(tile, circle{float64(r.Max.X) - 60, float64(r.Min.Y) + 70, 150}, solid(withAlpha(white, 26)))
	fill(tile, circle{float64(r.Min.X) + 40, float64(r.Max.Y) - 30, 120}, solid(withAlpha(ink, 40)))
	initial := "♪"
	faces := stack(Display, 210)
	for _, ch := range title {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			if pick(faces, ch) != nil {
				initial = strings.ToUpper(string(ch))
			}
			break
		}
	}
	if pick(faces, []rune(initial)[0]) == nil {
		initial = "M"
	}
	tw := textWidth(faces, initial, 0)
	drawText(tile, faces, initial, float64(r.Min.X)+(float64(r.Dx())-tw)/2, float64(r.Min.Y)+290, solid(withAlpha(white, 235)), 0)
}

// eqBars draws a little equalizer, its bar heights derived from the title.
func eqBars(dst *image.RGBA, x, baseline int, p palette, seed string) {
	h := sha1.Sum([]byte(seed))
	for i := 0; i < 5; i++ {
		bh := 10 + int(h[i])%20
		r := image.Rect(x+i*10, baseline-bh, x+i*10+6, baseline)
		fill(dst, roundRect{r, 3}, solid(blendStops([]color.NRGBA{p.a, p.b, p.c}, float64(i)/4)))
	}
}

// ---------------------------------------------------------------- formatting

// FormatDuration turns seconds into 3:45 or 1:02:03.
func FormatDuration(sec int32) string {
	if sec <= 0 {
		return "0:00"
	}
	h, m, s := sec/3600, (sec%3600)/60, sec%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

// FormatViews turns "1,234,567 views" or "1234567" into "1.2M views".
func FormatViews(v string) string {
	v = strings.TrimSpace(v)
	low := strings.TrimSpace(strings.TrimSuffix(strings.ToLower(v), "views"))
	if low == "" {
		return ""
	}
	if strings.ContainsAny(low, "kmb") { // already short, e.g. "1.2M views"
		if strings.HasSuffix(strings.ToLower(v), "views") {
			return v
		}
		return v + " views"
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, low)
	n, err := strconv.ParseFloat(digits, 64)
	if err != nil {
		return ""
	}
	switch {
	case n >= 1e9:
		return trimZero(n/1e9) + "B views"
	case n >= 1e6:
		return trimZero(n/1e6) + "M views"
	case n >= 1e3:
		return trimZero(n/1e3) + "K views"
	case n == 1:
		return "1 view"
	default:
		return fmt.Sprintf("%d views", int(n))
	}
}

func trimZero(f float64) string {
	s := strconv.FormatFloat(math.Floor(f*10)/10, 'f', 1, 64)
	return strings.TrimSuffix(s, ".0")
}

func platformName(p string) string {
	switch strings.ToLower(p) {
	case "youtube":
		return "YouTube"
	case "spotify":
		return "Spotify"
	case "jiosaavn":
		return "JioSaavn"
	case "apple_music":
		return "Apple Music"
	case "soundcloud":
		return "SoundCloud"
	case "deezer":
		return "Deezer"
	case "gaana":
		return "Gaana"
	case "telegram":
		return "Telegram"
	case "tidal":
		return "Tidal"
	case "twitch", "twitch_clip":
		return "Twitch"
	case "kick", "kick_clip":
		return "Kick"
	case "mxplayer":
		return "MX Player"
	case "direct_link":
		return "a link"
	}
	return ""
}
