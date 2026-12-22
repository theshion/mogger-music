package thumb

import (
	"ashokshau/tgmusic/internal/utils"
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	xdraw "golang.org/x/image/draw"
)

// TestRealCovers renders photos from CARD_COVERS into CARD_OUT to judge the designs by eye.
func TestRealCovers(t *testing.T) {
	in, out := os.Getenv("CARD_COVERS"), os.Getenv("CARD_OUT")
	if in == "" || out == "" {
		t.Skip("set CARD_COVERS and CARD_OUT to render samples")
	}
	cards := []Card{
		{Title: "Tum Hi Ho", Artist: "Arijit Singh - Topic", Views: "612,345,678 views", Duration: 262, Requester: "Hinata", Platform: "youtube"},
		{Title: "Kesariya - Brahmāstra | Ranbir Kapoor | Alia Bhatt | Pritam | Arijit Singh", Artist: "Sony Music India", Views: "98,765,432", Duration: 268, Requester: "Zara", Platform: "youtube"},
		{Title: "Blinding Lights", Artist: "The Weeknd", Duration: 200, Requester: "Rahul", Platform: "spotify", Status: "PAUSED"},
		{Title: "Excuses (Official Video)", Artist: "AP Dhillon | Gurinder Gill", Views: "1.2M views", Duration: 176, Requester: "Zoya", Platform: "youtube", IsVideo: true},
	}
	files, _ := filepath.Glob(filepath.Join(in, "*.jpg"))
	for i, name := range files {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		art, _, err := image.Decode(f)
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 { // YouTube-shaped
			wide := image.NewRGBA(image.Rect(0, 0, 1280, 720))
			cover(wide, wide.Bounds(), art, xdraw.CatmullRom)
			art = wide
		}
		c := cards[i%len(cards)]
		c.Title = utils.CleanTitle(c.Title)
		if a := os.Getenv("CARD_AUDIO"); a != "" {
			c.Wave = Waveform(context.Background(), a, c.Duration)
		}
		for _, style := range Styles[:3] {
			c.Style = style
			save(t, filepath.Join(out, "real-"+style+"-"+filepath.Base(name)), Render(c, art))
		}
		if i == 1 {
			save(t, filepath.Join(out, "chart.jpg"), RenderChart(sampleChart(), art))
		}
	}
}

func save(t *testing.T, path string, img image.Image) {
	w, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = jpeg.Encode(w, img, &jpeg.Options{Quality: 90})
	_ = w.Close()
}

func sampleChart() Chart {
	return Chart{Group: "late night gc", Period: "this week", Plays: 214, Minutes: 806,
		Songs: []ChartRow{
			{Name: "Tum Hi Ho", Sub: "Arijit Singh", Plays: 31}, {Name: "Excuses", Sub: "AP Dhillon", Plays: 24},
			{Name: "Kesariya - Brahmāstra", Sub: "Sony Music India", Plays: 17},
			{Name: "Let Me Down Slowly (Slowed + Reverb)", Sub: "Alec Benjamin", Plays: 9}, {Name: "voice note", Plays: 4}},
		Listeners: []ChartRow{{Name: "Hinata", Plays: 58}, {Name: "Rahul Kumar Sharma", Plays: 41}, {Name: "Zoya", Plays: 1}}}
}

func TestChart(t *testing.T) {
	for _, c := range []Chart{sampleChart(), {}} {
		if img := RenderChart(c, nil); img.Bounds().Dy() != ChartH {
			t.Fatal("bad chart size")
		}
	}
	for in, want := range map[int]string{0: "0 min", 59: "59 min", 60: "1 hour", 90: "1.5 hours", 806: "13 hours"} {
		if got := hours(in); got != want {
			t.Errorf("hours(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestVisualHindi(t *testing.T) {
	for in, want := range map[string]string{"दिल": "िदल", "स्थिति": "िस्थित", "हो": "हो", "ि": "ि"} {
		if got := visualHindi(in); got != want {
			t.Errorf("visualHindi(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnvelope(t *testing.T) {
	quietThenLoud := make([]byte, 2*waveRate*10)
	for i := waveRate * 5; i < waveRate*10; i++ {
		quietThenLoud[2*i+1] = 0x40
	}
	got := envelope(bytes.NewReader(quietThenLoud), waveRate*10, 10)
	if len(got) != 10 || got[0] != 0 || got[9] != 1 {
		t.Fatalf("envelope = %v", got)
	}
	if envelope(bytes.NewReader(nil), 100, 10) != nil {
		t.Fatal("empty audio must fall back to the made-up wave")
	}
}
