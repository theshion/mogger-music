package ui

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/utils"
	"html"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
)

func track(name string) *utils.PlayerCache {
	return &utils.PlayerCache{Name: name, URL: "https://youtu.be/x?a=1&b=2", User: "Hinata <3", Duration: 268,
		Channel: "Sony Music", Views: "612,345,678 views"}
}

// balanced fails when a tag isn't closed in order: Telegram would reject the message.
func balanced(t *testing.T, text string) {
	t.Helper()
	var open []string
	for _, m := range regexp.MustCompile(`<(/?)([a-z0-9]+)[^>]*>`).FindAllStringSubmatch(text, -1) {
		if m[1] == "" {
			open = append(open, m[2])
		} else if len(open) == 0 || open[len(open)-1] != m[2] {
			t.Fatalf("tag </%s> closes nothing in:\n%s", m[2], text)
		} else {
			open = open[:len(open)-1]
		}
	}
	if len(open) > 0 {
		t.Fatalf("unclosed %v in:\n%s", open, text)
	}
}

func TestNowPlaying(t *testing.T) {
	const chat = -777
	now := track("Tom & Jerry <remix>")
	cache.ChatCache.AddSong(chat, now)
	cache.ChatCache.AddSong(chat, track("Next <one>"))
	fx.Set(chat, fx.Settings{Preset: "slowed", Speed: 1.1})
	defer func() { cache.ChatCache.ClearChat(chat); fx.EndSession(chat) }()
	now.Loop = 2
	got := NowPlaying(chat, now, Paused, "Rahul")
	balanced(t, got)
	for _, want := range []string{"Tom &amp; Jerry", "a=1&amp;b=2", "Hinata &lt;3", "<b>Paused</b> · by Rahul", "Sony Music", "<b>Loop:</b> 2 more", "<b>Sound:</b> Slowed", "<b>Up next:</b> Next &lt;one&gt;", "<b>Duration:</b> 4:28 min", "<b>Requested by:</b> Hinata"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	balanced(t, NowPlaying(-778, track("x"), Playing, ""))
}

// Every line people read starts with a capital letter.
func TestCapitals(t *testing.T) {
	const chat = -780
	a, b := track("One"), track("Two")
	b.User, b.IsVideo, b.Platform = utils.AutoPlay, true, utils.YouTube
	cache.ChatCache.AddSong(chat, a)
	cache.ChatCache.AddSong(chat, b)
	defer cache.ChatCache.ClearChat(chat)
	s := &cache.Session{Started: time.Now().Add(-time.Hour), Songs: 12, By: map[string]int{"X": 7}}
	q := []*utils.PlayerCache{a, b}
	for _, text := range []string{
		NowPlaying(chat, a, Playing, ""), NowPlaying(chat, b, Playing, ""), NowPlaying(chat, a, Muted, "X"), Queued(b, 1, 0), Queued(a, 3, 90),
		QueueText(q, 9, 0, 1, 500), QueueText(q[:1], 9, 0, 0, 0), QueuePopup(q), QueuePopup(q[:1]), TimePopup(chat), NoPlayback, Downloading("X"), Searching(true), Searching(false),
		Stopped("X", s), QueueDone(s), VoiceChatEnded(s), StateLine(Resumed, "X"), StateLine(Unmuted, "X"), PickList("Results", []utils.GetUrlTrack{{Title: "A", Channel: "C"}}), LyricsText("T", "A", "L"),
	} {
		balanced(t, text)
		for _, line := range strings.Split(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(text, ""), "\n") {
			line = strings.TrimLeft(line, " ✓✕■▸◂❚○●♪≡∞⇄↻↺+")
			if r, _ := utf8.DecodeRuneInString(line); unicode.IsLower(r) {
				t.Errorf("small letter: %q", line)
			}
		}
	}
}

func TestQueued(t *testing.T) {
	if got := Queued(track("a"), 1, 0); !strings.Contains(got, "Up next") || strings.Contains(got, "Plays in") {
		t.Errorf("position 1: %s", got)
	}
	got := Queued(track("a <b"), 4, 500)
	balanced(t, got)
	if !strings.Contains(got, "#4 in line") || !strings.Contains(got, "<b>Plays in:</b> ~8 min") {
		t.Errorf("position 4: %s", got)
	}
}

func TestLists(t *testing.T) {
	var q []*utils.PlayerCache
	for i := 0; i < 24; i++ {
		q = append(q, track(strings.Repeat("तुम ही हो <long> & title ", 4)))
	}
	q[0].Loop = 3
	for _, page := range [][2]int{{0, 10}, {20, 23}} {
		got := QueueText(q, 70, page[0], page[1], 5000)
		balanced(t, got)
		if n := utf8.RuneCountInString(got); n > 4000 {
			t.Errorf("queue page has %d characters", n)
		}
	}
	balanced(t, QueueText(q[:1], 0, 0, 0, 0))
	pick := PickList("Results for <x>", []utils.GetUrlTrack{{Title: "A & B (Official Video)", Channel: "C - Topic", Duration: 61}, {Title: "live", Platform: "youtube"}})
	balanced(t, pick)
	if !strings.Contains(pick, "A &amp; B (Official Video)\n") || !strings.Contains(pick, "<i>C</i>") || !strings.Contains(pick, "Live</code>") {
		t.Errorf("pick list:\n%s", pick)
	}
	words := LyricsText("T", "A", strings.Repeat("a line & more\n", 900))
	balanced(t, words)
	if n := utf8.RuneCountInString(html.UnescapeString(words)); n > 4000 {
		t.Errorf("lyrics have %d characters", n)
	}
	for _, s := range []*cache.Session{nil, {Started: time.Now().Add(-time.Hour), Songs: 12, By: map[string]int{"<x>": 7}}} {
		balanced(t, Stopped("<me>", s))
		balanced(t, QueueDone(s))
	}
}

func TestTimePopup(t *testing.T) {
	const chat = -779
	if TimePopup(chat) != NoPlayback {
		t.Error("nothing plays")
	}
	Played = func(int64) int32 { return 68 }
	defer func() { Played = func(int64) int32 { return 0 }; cache.ChatCache.ClearChat(chat); fx.EndSession(chat) }()
	cache.ChatCache.AddSong(chat, track("One"))
	cache.ChatCache.AddSong(chat, track("Two"))
	fx.Set(chat, fx.Settings{Speed: 2})
	got := TimePopup(chat)
	if !strings.Contains(got, "1:08 of 4:28 · 1:40 left") || !strings.Contains(got, "Next: Two") || utf8.RuneCountInString(got) > 200 {
		t.Errorf("popup:\n%s", got)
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
	if got := prettyFileName("voice_note_final_v2.ogg"); got != "Voice note final v2" {
		t.Errorf("prettyFileName = %q", got)
	}
}
