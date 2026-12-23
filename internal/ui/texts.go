/*
 * Mogger Music - message texts
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Every player message the group sees is built here so the bot speaks in one voice:
 * short, clear, every line and label starting with a capital.
 */

package ui

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/thumb"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Esc escapes text for Telegram HTML.
func Esc(s string) string { return html.EscapeString(s) }

// Short cuts s to n characters with an ellipsis.
func Short(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	k := n - 1
	// Never split a letter from its vowel sign (Hindi matras are separate runes).
	for k > 0 && unicode.In(r[k], unicode.Mn, unicode.Mc) {
		k--
	}
	return strings.TrimSpace(string(r[:k])) + "…"
}

// Dur is a track length: 4:28, 1:02:05, or "Live".
func Dur(sec int32) string {
	if sec <= 0 {
		return "Live"
	}
	return thumb.FormatDuration(sec)
}

// Bar is a text progress bar like ▰▰▰▱▱▱▱▱▱▱.
func Bar(played, total int32, cells int) string {
	filled := 0
	if total > 0 && played > 0 {
		filled = int(float64(played) / float64(total) * float64(cells))
	}
	if filled > cells {
		filled = cells
	}
	return strings.Repeat("▰", filled) + strings.Repeat("▱", cells-filled)
}

func trackLink(t *utils.PlayerCache) string {
	name := Esc(Short(TrackName(t), 70))
	if t.URL == "" || !strings.HasPrefix(t.URL, "http") {
		return name
	}
	return fmt.Sprintf("<a href=\"%s\">%s</a>", Esc(t.URL), name)
}

// Status lines for the player card.
const (
	Playing   = "playing"
	Paused    = "paused"
	Muted     = "muted"
	Resumed   = "resumed"
	Unmuted   = "unmuted"
	Streaming = "streaming"
)

func statusLine(status string) string {
	switch status {
	case Paused:
		return "❚❚  <b>Paused</b>"
	case Muted:
		return "○  <b>Muted</b> · Still running, silently"
	case Resumed:
		return "▸  <b>Back on</b>"
	case Unmuted:
		return "●  <b>Unmuted</b>"
	}
	return ""
}

// label is one line of a caption: Title: Dooriyan. value is HTML.
func label(name, value string) string { return "<b>" + name + ":</b> " + value }

// about is the block every song message shares: what it is, how long, who wanted it.
func about(t *utils.PlayerCache) string {
	lines := []string{label("Title", trackLink(t))}
	if artist := strings.TrimSuffix(t.Channel, " - Topic"); artist != "" {
		name := "Artist"
		if t.Platform == utils.YouTube && artist == t.Channel {
			name = "Channel"
		}
		lines = append(lines, label(name, Esc(Short(artist, 60))))
	}
	length := Dur(t.Duration)
	if t.Duration > 0 && t.Duration < 3600 {
		length += " min"
	}
	lines = append(lines, "", label("Duration", length))
	if t.User == utils.AutoPlay {
		lines = append(lines, label("Picked by", "Autoplay"))
	} else if t.User != "" {
		lines = append(lines, label("Requested by", Esc(Short(t.User, 40))))
	}
	return strings.Join(lines, "\n")
}

// StateLine confirms a playback command: ❚❚ paused · by Hinata.
func StateLine(status, by string) string {
	return statusLine(status) + " · by " + Esc(Short(by, 40))
}

// NowPlaying is the caption under the player card: the state, the song with a label for
// every fact, and a box with what else matters right now (next song, sound, loop).
// by names who changed the state.
func NowPlaying(chatID int64, t *utils.PlayerCache, status, by string) string {
	head := statusLine(status)
	if head == "" {
		head = "▸  <b><u>Now playing</u></b>"
		if t.IsVideo {
			head = "▸  <b><u>Now streaming</u></b>"
		}
	} else if by != "" {
		head += " · by " + Esc(Short(by, 40))
	}
	text := head + "\n\n" + about(t)
	var rows []string
	if next := cache.ChatCache.GetUpcomingTrack(chatID); next != nil && next != t {
		rows = append(rows, label("Up next", Esc(Short(TrackName(next), 46))))
	}
	if sound := fx.Get(chatID).Label(); sound != "" {
		rows = append(rows, label("Sound", Esc(sound)))
	}
	if t.Loop > 0 {
		rows = append(rows, label("Loop", fmt.Sprintf("%d more", t.Loop)))
	}
	if len(rows) > 0 {
		text += "\n<blockquote>" + strings.Join(rows, "\n") + "</blockquote>"
	}
	return text
}

// Queued is shown when a track joins the queue instead of playing right away;
// position is its place among the waiting tracks (1 = next), wait the seconds until then.
func Queued(t *utils.PlayerCache, position int, wait int32) string {
	place := fmt.Sprintf("#%d in line", position)
	if position <= 1 {
		place = "Up next"
	}
	text := "+  <b><u>Added to queue</u></b> · " + place + "\n\n" + about(t)
	if wait > 0 {
		text += "\n" + label("Plays in", "~"+About(wait))
	}
	return text
}

func orElse(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// About is a rough waiting time: 40 sec, 7 min, 1 h 20 min.
func About(sec int32) string {
	switch {
	case sec < 60:
		return fmt.Sprintf("%d sec", max(sec/10*10, 10))
	case sec < 3600:
		return fmt.Sprintf("%d min", (sec+30)/60)
	}
	h, m := sec/3600, sec%3600/60
	if m == 0 {
		return fmt.Sprintf("%d h", h)
	}
	return fmt.Sprintf("%d h %d min", h, m)
}

// Downloading is the progress text while a track is fetched.
func Downloading(name string) string {
	return fmt.Sprintf("♪  <b>Loading</b> · <i>%s</i>", Esc(Short(utils.CleanTitle(name), 70)))
}

// Searching is the first reply to /play.
func Searching(video bool) string {
	if video {
		return "♪  <b>Finding that video</b>…"
	}
	return "♪  <b>Searching</b>…"
}

// Stopped is shown when someone ends the session.
func Stopped(by string, s *cache.Session) string {
	return fmt.Sprintf("■  <b>Session ended</b> · by %s%s", Esc(Short(by, 40)), recap(s))
}

// QueueDone is shown when the last track ends.
func QueueDone(s *cache.Session) string {
	return "■  <b>That was the last one</b>" + recap(s) + "\n<i>/play to keep it going · /autoplay for endless</i>"
}

// VoiceChatEnded is shown when the voice chat itself is closed.
func VoiceChatEnded(s *cache.Session) string {
	return "■  <b>Voice chat ended</b>" + recap(s)
}

// recap sums up a session: 12 songs · 48 min · mostly Hinata's picks.
func recap(s *cache.Session) string {
	if s == nil || s.Songs < 2 {
		return ""
	}
	line := fmt.Sprintf("%d songs · %s", s.Songs, About(int32(time.Since(s.Started).Seconds())))
	if who, n := s.TopRequester(); who != "" {
		line += fmt.Sprintf("\nMost picks  <b>%s</b> · %d", Esc(Short(who, 30)), n)
	}
	return "\n\n<blockquote>" + line + "</blockquote>"
}

// NoPlayback is the answer when nothing is playing.
const NoPlayback = "Nothing's playing rn · Try /play"

// QueuePopup is the short "up next" list shown in a popup (Telegram allows 200 chars).
func QueuePopup(queue []*utils.PlayerCache) string {
	if len(queue) <= 1 {
		return "Queue's empty after this one · /play to add more"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Up next (%d)\n", len(queue)-1)
	for i, t := range queue[1:] {
		line := fmt.Sprintf("%d. %s\n", i+1, Short(TrackName(t), 34))
		if b.Len()+len(line) > 185 {
			b.WriteString("…")
			break
		}
		b.WriteString(line)
	}
	return strings.TrimSpace(b.String())
}
