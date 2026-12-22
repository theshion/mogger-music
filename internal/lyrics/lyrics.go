/*
 * Mogger Music - lyrics from LRCLIB (https://lrclib.net), a free, open lyrics database
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Only the song and artist name are sent, never anything about the group or the user.
 */

package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// BaseURL can be replaced in tests.
var BaseURL = "https://lrclib.net"

var client = &http.Client{Timeout: 12 * time.Second}

// ErrNotFound means the database has no lyrics that fit the song.
var ErrNotFound = errors.New("no lyrics found")

// Line is one sung line and when it starts.
type Line struct {
	At   float64 // seconds
	Text string
}

// Lyrics is a song's words. Synced is empty when only plain text exists.
type Lyrics struct {
	Title  string
	Artist string
	Plain  string
	Synced []Line
}

type record struct {
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

// Find looks a song up. title may be "Artist - Song"; artist is only a hint, because on
// YouTube it is often the label. seconds is the length, 0 when unknown.
func Find(ctx context.Context, title, artist string, seconds int32) (*Lyrics, error) {
	title = strings.TrimSpace(version.ReplaceAllString(title, ""))
	if title == "" {
		return nil, ErrNotFound
	}
	queries := []string{title}
	if artist != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(artist)) {
		queries = []string{title + " " + artist, title}
	}
	if parts := strings.SplitN(title, " - ", 2); len(parts) == 2 { // "Song - Film" or "Artist - Song"
		queries = append(queries, parts[0], parts[1])
	}
	var firstErr error
	for _, q := range queries {
		found, err := search(ctx, q)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if best := choose(found, title, artist, float64(seconds)); best != nil {
			return &Lyrics{Title: best.TrackName, Artist: best.ArtistName, Plain: plain(best), Synced: ParseLRC(best.SyncedLyrics)}, nil
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return nil, ErrNotFound
}

// version matches notes that no lyrics database knows: (Slowed + Reverb), [Remix].
var version = regexp.MustCompile(`\s*[(\[][^)\]]*[)\]]`)

func search(ctx context.Context, q string) ([]record, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BaseURL+"/api/search?q="+url.QueryEscape(q), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MoggerMusic (Telegram music bot)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("lyrics service: HTTP %d", resp.StatusCode)
	}
	var out []record
	if err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("lyrics service: %w", err)
	}
	return out, nil
}

// choose picks the record that fits best, or nil. The song's name must really appear in
// our title; the length then separates the original from covers and remixes.
func choose(found []record, title, artist string, seconds float64) *record {
	have := words(title + " " + artist)
	type scored struct {
		i     int
		score float64
	}
	var list []scored
	for i, r := range found {
		if r.Instrumental || (r.PlainLyrics == "" && r.SyncedLyrics == "") {
			continue
		}
		name := words(version.ReplaceAllString(r.TrackName, ""))
		if len(name) == 0 {
			continue
		}
		hit := 0
		for w := range name {
			if have[w] {
				hit++
			}
		}
		score := float64(hit) / float64(len(name))
		if score < 0.6 {
			continue
		}
		score *= 3
		for w := range words(r.ArtistName) {
			if have[w] {
				score++
				break
			}
		}
		if seconds > 0 && r.Duration > 0 {
			switch d := math.Abs(r.Duration - seconds); {
			case d <= 3:
				score += 2
			case d <= 10:
				score++
			case d > 60:
				score--
			}
		}
		if r.SyncedLyrics != "" {
			score += 0.5
		}
		list = append(list, scored{i, score})
	}
	if len(list) == 0 {
		return nil
	}
	sort.SliceStable(list, func(a, b int) bool { return list[a].score > list[b].score })
	return &found[list[0].i]
}

func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) && !unicode.Is(unicode.Mc, r)
	}) {
		out[w] = true
	}
	return out
}

func plain(r *record) string {
	if s := strings.TrimSpace(r.PlainLyrics); s != "" {
		return s
	}
	var b strings.Builder
	for _, l := range ParseLRC(r.SyncedLyrics) {
		b.WriteString(l.Text + "\n")
	}
	return strings.TrimSpace(b.String())
}

var stamp = regexp.MustCompile(`^\[(\d+):(\d+(?:\.\d+)?)\]`)

// ParseLRC reads "[01:23.45] words" lines, sorted by time.
func ParseLRC(s string) []Line {
	var out []Line
	for _, raw := range strings.Split(s, "\n") {
		raw = strings.TrimSpace(raw)
		var times []float64
		for {
			m := stamp.FindStringSubmatch(raw)
			if m == nil {
				break
			}
			mins, _ := strconv.Atoi(m[1])
			secs, _ := strconv.ParseFloat(m[2], 64)
			times = append(times, float64(mins)*60+secs)
			raw = strings.TrimSpace(raw[len(m[0]):])
		}
		for _, t := range times {
			out = append(out, Line{At: t, Text: raw})
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].At < out[b].At })
	return out
}

// Around returns the line being sung at a moment and its neighbours, for a popup of at
// most limit characters: the current line is marked with ▸.
func (l *Lyrics) Around(at float64, limit int) string {
	if len(l.Synced) == 0 {
		return ""
	}
	cur := -1
	for i, line := range l.Synced {
		if line.At <= at+0.5 { // popups open a moment late
			cur = i
		}
	}
	text := func(i int) string {
		if t := l.Synced[i].Text; t != "" {
			return t
		}
		return "♪"
	}
	runes := func(s string) int { return len([]rune(s)) }
	var out string
	first := cur + 1
	if cur < 0 {
		out = "♪ …"
	} else {
		out = "▸ " + text(cur)
		if r := []rune(out); len(r) > limit {
			return string(r[:limit-1]) + "…"
		}
		if cur > 0 && runes(text(cur-1))+1+runes(out) <= limit*2/3 {
			out = text(cur-1) + "\n" + out
		}
	}
	for i := first; i < len(l.Synced) && i < first+5; i++ {
		if runes(out)+1+runes(text(i)) > limit {
			break
		}
		out += "\n" + text(i)
	}
	return out
}
