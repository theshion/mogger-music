package lyrics

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLive asks the real service: LYRICS_LIVE=1 go test -v -run TestLive ./internal/lyrics
func TestLive(t *testing.T) {
	if os.Getenv("LYRICS_LIVE") == "" {
		t.Skip("LYRICS_LIVE not set")
	}
	for _, s := range []struct {
		title, artist string
		seconds       int32
	}{
		{"Tum Hi Ho", "T-Series", 262},
		{"Kesariya - Brahmāstra", "Sony Music India", 268},
		{"Excuses", "AP Dhillon", 176},
		{"The Weeknd - Blinding Lights", "TheWeekndVEVO", 200},
		{"Let Me Down Slowly (Slowed + Reverb)", "", 0},
		{"तुम ही हो", "", 0},
		{"zzqx no such song 9182", "", 0},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		began := time.Now()
		l, err := Find(ctx, s.title, s.artist, s.seconds)
		cancel()
		if err != nil {
			t.Logf("%-40s %v (%s)", s.title, err, time.Since(began).Round(time.Millisecond))
			continue
		}
		t.Logf("%-40s -> %s / %s, %d synced lines, %d characters (%s)", s.title, l.Title, l.Artist, len(l.Synced), len(l.Plain), time.Since(began).Round(time.Millisecond))
	}
}
