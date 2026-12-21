package ui

import (
	"ashokshau/tgmusic/internal/utils"
	"strings"
	"testing"
	"unicode/utf8"
)

func track(name string) *utils.PlayerCache {
	return &utils.PlayerCache{Name: name, URL: "https://youtu.be/x?a=1&b=2", User: "Hinata <3", Duration: 268,
		Channel: "Sony Music", Views: "612,345,678 views"}
}

func TestNowPlayingEscapes(t *testing.T) {
	got := NowPlaying(track("Tom & Jerry <remix>"), Paused, "Rahul")
	for _, want := range []string{"Tom &amp; Jerry &lt;remix&gt;", "a=1&amp;b=2", "Hinata &lt;3", "612.3M views", "paused by Rahul", "4:28"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Count(got, "<blockquote>") != strings.Count(got, "</blockquote>") {
		t.Errorf("unbalanced blockquote:\n%s", got)
	}
}

func TestQueued(t *testing.T) {
	if got := Queued(track("a"), 1); !strings.Contains(got, "up next") {
		t.Errorf("position 1 should be up next: %s", got)
	}
	if got := Queued(track("a"), 4); !strings.Contains(got, "#4 in line") {
		t.Errorf("position 4: %s", got)
	}
}

func TestQueuePopupFits(t *testing.T) {
	var q []*utils.PlayerCache
	for i := 0; i < 15; i++ {
		q = append(q, track(strings.Repeat("तुम ही हो long title ", 4)))
	}
	if n := utf8.RuneCountInString(QueuePopup(q)); n > 200 {
		t.Fatalf("popup is %d characters, Telegram allows 200", n)
	}
	if got := QueuePopup(q[:1]); !strings.Contains(got, "empty") {
		t.Fatalf("single track: %q", got)
	}
}

func TestShortAndBar(t *testing.T) {
	if got := Short("तुम ही हो - Aashiqui 2", 6); got != "तुम…" {
		t.Errorf("Short = %q", got)
	}
	if got := Bar(134, 268, 10); got != "▰▰▰▰▰▱▱▱▱▱" {
		t.Errorf("Bar = %q", got)
	}
	if got := Bar(0, 0, 4); got != "▱▱▱▱" {
		t.Errorf("Bar live = %q", got)
	}
	if got := prettyFileName("voice_note_final_v2.ogg"); got != "voice note final v2" {
		t.Errorf("prettyFileName = %q", got)
	}
}
