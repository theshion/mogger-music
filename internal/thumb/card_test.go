package thumb

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeCover draws a photo-like test image: a sunset sky, a sun and hills.
func fakeCover(w, h int, bars int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if y < bars || y >= h-bars {
				img.Set(x, y, color.Black)
				continue
			}
			t := float64(y-bars) / float64(h-2*bars)
			c := mix(rgba(40, 20, 90, 255), rgba(255, 120, 60, 255), t)
			sun := math.Hypot(float64(x)-float64(w)*0.65, float64(y)-float64(h)*0.45)
			if sun < float64(h)*0.14 {
				c = rgba(255, 220, 120, 255)
			}
			hill := float64(h)*0.72 + math.Sin(float64(x)/float64(w)*6)*float64(h)*0.05
			if float64(y) > hill && y < h-bars {
				c = rgba(30, 15, 50, 255)
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func TestRenderSamples(t *testing.T) {
	out := os.Getenv("CARD_OUT")
	cards := []struct {
		name string
		card Card
		art  image.Image
	}{
		{"youtube", Card{Title: "Kesariya (From \"Brahmastra\") 🔥", Artist: "Sony Music India",
			Views: "612,345,678 views", Duration: 268, Requester: "Hinata ✨", Platform: "youtube"},
			trimBars(fakeCover(480, 360, 45))},
		{"long-video", Card{Title: "Lofi Hip Hop Radio - beats to relax / study to, but make it a very very long title that keeps going",
			Artist: "Lofi Girl", Views: "1.2M views", Duration: 0, Requester: "Shion", Platform: "youtube", IsVideo: true},
			fakeCover(1280, 720, 0)},
		{"telegram", Card{Title: "voice_note_final_v2.ogg", Duration: 75, Requester: "Rahul", Platform: "telegram"}, nil},
		{"hindi", Card{Title: "तुम ही हो - Aashiqui 2", Artist: "T-Series", Views: "98765", Duration: 3725,
			Requester: "राहुल", Platform: "jiosaavn"}, nil},
		{"paused", Card{Title: "Blinding Lights", Artist: "The Weeknd", Duration: 200, Requester: "Mogger",
			Platform: "spotify", Status: "Paused"}, fakeCover(640, 640, 0)},
	}
	for _, style := range Styles[:len(Styles)-1] {
		for _, tc := range cards {
			tc.card.Style = style
			tc.name = style + "-" + tc.name
			img := Render(tc.card, tc.art)
			if img.Bounds().Dx() != W || img.Bounds().Dy() != H {
				t.Fatalf("%s: size %v", tc.name, img.Bounds())
			}
			if out == "" {
				continue
			}
			f, err := os.Create(filepath.Join(out, tc.name+".jpg"))
			if err != nil {
				t.Fatal(err)
			}
			_ = jpeg.Encode(f, img, &jpeg.Options{Quality: 90})
			_ = f.Close()
		}
	}
}

// Awkward titles must not crash the cut-out layout or run off the card.
func TestZineTitles(t *testing.T) {
	fontMu.Lock()
	defer fontMu.Unlock()
	fronts := map[uint64]int{}
	for i, title := range []string{"", "- | -", "a", "🔥🔥", "सूर्यास्त", strings.Repeat("w", 200), strings.Repeat("on ", 90), "file_name_01.mp3", "Самая 夜に駆ける", "x - y (z) [w] {v}"} {
		z := &zine{dst: image.NewRGBA(image.Rect(0, 0, W, H)), paper: image.NewGray(image.Rect(0, 0, 600, 400)), r: rand.New(rand.NewPCG(uint64(i), 7))}
		if end := z.title(Card{Title: title}, 742, 1218, 128, 448); end < 128 || end > 460 {
			t.Errorf("%q ends at %.0f", title, end)
		}
		for y := 0; y < H; y++ {
			if z.dst.RGBAAt(W-20, y).A != 0 {
				t.Errorf("%q runs off the card", title)
				break
			}
		}
	}
	for i := 0; i < 600; i++ {
		h := fnv.New64a()
		fmt.Fprintf(h, "song %d", i)
		fronts[(h.Sum64()>>8)%zineFronts]++
	}
	if len(fronts) != zineFronts {
		t.Errorf("props not varied: %v", fronts)
	}
	for i := 0; i < zineFronts; i++ {
		if zinePart(fmt.Sprintf("front%d.webp", i)) == nil || zinePart(fmt.Sprintf("back%d.jpg", i%zineBacks)) == nil {
			t.Errorf("picture %d missing", i)
		}
	}
}

func TestTrimBars(t *testing.T) {
	got := trimBars(fakeCover(480, 360, 45)).Bounds()
	if got.Dy() != 270 || got.Min.Y != 45 {
		t.Fatalf("bars not trimmed: %v", got)
	}
	if b := trimBars(fakeCover(300, 300, 0)).Bounds(); b.Dy() != 300 {
		t.Fatalf("trimmed a clean image: %v", b)
	}
}

func TestFormat(t *testing.T) {
	views := map[string]string{
		"612,345,678 views": "612.3M views", "98765": "98.7K views", "1.2M views": "1.2M views",
		"1": "1 view", "": "", "530 views": "530 views", "2B": "2B views",
	}
	for in, want := range views {
		if got := FormatViews(in); got != want {
			t.Errorf("FormatViews(%q) = %q, want %q", in, got, want)
		}
	}
	durs := map[int32]string{0: "0:00", 59: "0:59", 268: "4:28", 3725: "1:02:05"}
	for in, want := range durs {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestWrap(t *testing.T) {
	fontMu.Lock()
	defer fontMu.Unlock()
	faces := stack(Heavy, 66)
	lines := wrap(faces, "one two three four five six seven eight nine ten eleven twelve thirteen", 400, 2)
	if len(lines) != 2 {
		t.Fatalf("want 2 lines, got %q", lines)
	}
	if r := []rune(lines[1]); r[len(r)-1] != '…' {
		t.Fatalf("last line should end with an ellipsis: %q", lines[1])
	}
	for _, l := range lines {
		if w := textWidth(faces, l, 0); w > 400 {
			t.Fatalf("line too wide (%.0f): %q", w, l)
		}
	}
	if got := clean(faces, "  hi 🔥  there\n"); got != "hi there" {
		t.Fatalf("clean: %q", got)
	}
}

func TestPictures(t *testing.T) {
	if float64(StripW)/StripH > 2.2 {
		t.Error("Telegram would cut the sides off the page pictures")
	}
	dir := t.TempDir()
	seen := map[string]bool{}
	for i := -1; i < Homes+1; i++ {
		path, err := Picture("", i, dir)
		if err != nil {
			t.Fatal(err)
		}
		seen[path] = true
	}
	if len(seen) != Homes {
		t.Errorf("%d home pictures, want %d", len(seen), Homes)
	}
	if _, err := Picture("no such page", 0, dir); err == nil {
		t.Error("missing picture not reported")
	}
	files, _ := dmArt.ReadDir("dm")
	for _, e := range files {
		f, err := dmArt.Open("dm/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := jpeg.DecodeConfig(f)
		_ = f.Close()
		h := StripH
		if strings.HasPrefix(e.Name(), "home") {
			h = H
		}
		if err != nil || cfg.Width != StripW || cfg.Height != h {
			t.Errorf("%s: %dx%d %v", e.Name(), cfg.Width, cfg.Height, err)
		}
	}
}

func TestAvatar(t *testing.T) {
	for name, label := range map[string]string{"avatar-bot.jpg": "", "avatar-assistant.jpg": "ASSISTANT"} {
		img := RenderAvatar(label)
		if img.Bounds().Dx() != AvatarSize {
			t.Fatal("bad avatar size")
		}
		if out := os.Getenv("AVATAR_OUT"); out != "" {
			f, err := os.Create(filepath.Join(out, name))
			if err != nil {
				t.Fatal(err)
			}
			_ = jpeg.Encode(f, img, &jpeg.Options{Quality: 92})
			_ = f.Close()
		}
	}
}
