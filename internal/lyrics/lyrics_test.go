package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The words below are made up for the test.
const lrc = "[00:01.00] first line here\n[00:10.50] second line here\n[00:20.00]\n[00:30.00][01:00.00] the chorus repeats\n"

func serve(t *testing.T, answer map[string][]record) *[]string {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		asked = append(asked, q)
		if q == "boom" {
			w.WriteHeader(500)
			return
		}
		_ = json.NewEncoder(w).Encode(answer[q])
	}))
	old := BaseURL
	BaseURL = srv.URL
	t.Cleanup(func() { srv.Close(); BaseURL = old })
	return &asked
}

func TestFind(t *testing.T) {
	serve(t, map[string][]record{
		"Blue Kite Some Label": nil,
		"Blue Kite": {
			{TrackName: "Blue Kites of Winter Storms", ArtistName: "X", PlainLyrics: "wrong song", Duration: 200},
			{TrackName: "Blue Kite", ArtistName: "Cover Band", PlainLyrics: "cover", Duration: 320},
			{TrackName: "Blue Kite", ArtistName: "Asha", PlainLyrics: "original", SyncedLyrics: lrc, Duration: 201},
			{TrackName: "Blue Kite", ArtistName: "Asha", Instrumental: true, Duration: 200},
		},
		"Asha": {{TrackName: "Something Else", ArtistName: "Asha", PlainLyrics: "no", Duration: 200}},
	})
	got, err := Find(context.Background(), "Blue Kite (Slowed + Reverb)", "Some Label", 200)
	if err != nil || got.Plain != "original" || got.Artist != "Asha" || len(got.Synced) != 5 {
		t.Fatalf("%+v %v", got, err)
	}
	if got, err = Find(context.Background(), "Asha - Blue Kite", "", 200); err != nil || got.Plain != "original" {
		t.Fatalf("artist - song: %+v %v", got, err)
	}
	if _, err = Find(context.Background(), "Nothing Like It", "", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err = Find(context.Background(), "boom", "", 0); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("a server error is not 'not found': %v", err)
	}
}

func TestAround(t *testing.T) {
	l := &Lyrics{Synced: ParseLRC(lrc)}
	for at, want := range map[float64]string{
		0:  "♪ …\nfirst line here\nsecond line here\n♪\nthe chorus repeats\nthe chorus repeats",
		12: "first line here\n▸ second line here\n♪\nthe chorus repeats\nthe chorus repeats",
		99: "the chorus repeats\n▸ the chorus repeats",
	} {
		if got := l.Around(at, 190); got != want {
			t.Errorf("at %v:\n%s\nwant\n%s", at, got, want)
		}
	}
	long := &Lyrics{Synced: []Line{{0, strings.Repeat("गाना ", 90)}, {5, "x"}}}
	if n := len([]rune(long.Around(1, 190))); n > 190 {
		t.Errorf("popup is %d characters", n)
	}
	if (&Lyrics{}).Around(5, 100) != "" {
		t.Error("no synced lines, no popup")
	}
}
