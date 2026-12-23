/*
 * Mogger Music - now-playing cards
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Draws the 1280x720 "now playing" picture sent with every track. Three styles share
 * the same facts (title, artist, length, views, who asked) and the song's own waveform;
 * the colours come from the cover, so no two songs look the same. See styles.go.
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

	Style     string    // zine (default), vinyl, poster, cinema or mix
	AudioPath string    // local file; its real waveform is drawn on the card
	Wave      []float64 // set by Generate from AudioPath, or given directly
}

// Card styles a group can pick in /settings.
const (
	StyleZine   = "zine"
	StyleVinyl  = "vinyl"
	StylePoster = "poster"
	StyleCinema = "cinema"
	StyleMix    = "mix" // a different style for every song
)

// Styles lists the choices in the order the settings button cycles through them.
var Styles = []string{StyleZine, StyleVinyl, StylePoster, StyleCinema, StyleMix}

// ResolveStyle turns a setting into a concrete style; "mix" picks one by song.
func ResolveStyle(style, seed string) string {
	switch style {
	case StyleVinyl, StylePoster, StyleCinema:
		return style
	case StyleMix:
		sum := sha1.Sum([]byte("style|" + seed))
		return Styles[int(sum[0])%(len(Styles)-1)]
	}
	return StyleZine
}

// Brand palette (banner and avatars): violet -> pink -> orange.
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
	sum := sha1.Sum([]byte(fmt.Sprintf("v3|%s|%s|%s|%d|%s|%s|%s|%t|%s|%s",
		c.Title, c.Artist, c.Views, c.Duration, c.Requester, c.Platform, c.CoverURL, c.IsVideo, c.Status, ResolveStyle(c.Style, c.Title))))
	path := filepath.Join(dir, "card_"+hex.EncodeToString(sum[:10])+".jpg")
	if st, err := os.Stat(path); err == nil && st.Size() > 0 {
		now := time.Now()
		_ = os.Chtimes(path, now, now) // keep it away from the idle-file sweep
		return path, nil
	}

	wave := make(chan []float64, 1)
	go func() { wave <- Waveform(ctx, c.AudioPath, c.Duration) }()

	var art image.Image
	if c.CoverURL != "" {
		if img, err := FetchCover(ctx, c.CoverURL); err == nil {
			art = img
		}
	}
	if w := <-wave; w != nil {
		c.Wave = w
	}
	img := Render(c, art)

	tmp, err := os.CreateTemp(dir, "card_*.tmp")
	if err != nil {
		return "", err
	}
	if err = jpeg.Encode(tmp, img, &jpeg.Options{Quality: 92}); err == nil {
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

// palette is the brand gradient, still used by the banner and the avatars.
type palette struct {
	a, b, c color.NRGBA // gradient stops
	glow    color.NRGBA
}

// Render draws the card in its style. art may be nil (Telegram files, direct links).
func Render(c Card, art image.Image) *image.RGBA {
	fontMu.Lock()
	defer fontMu.Unlock()

	if len(c.Wave) == 0 {
		c.Wave = fakeWave(c.Title, waveBars)
	}
	t := themeFor(art, c.Title)
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	switch ResolveStyle(c.Style, c.Title) {
	case StylePoster:
		renderPoster(dst, c, art, t)
	case StyleCinema:
		renderCinema(dst, c, art, t)
	case StyleVinyl:
		renderVinyl(dst, c, art, t)
	default:
		renderZine(dst, c, art)
	}
	return dst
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
