/*
 * Mogger Music - message texts
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Every player message the group sees is built here so the bot speaks in one voice:
 * short, lowercase, a little extra.
 */

package ui

import (
	"ashokshau/tgmusic/internal/thumb"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"strings"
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

// Dur is a track length: 4:28, 1:02:05, or "live".
func Dur(sec int32) string {
	if sec <= 0 {
		return "live"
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
	name := Esc(Short(t.Name, 80))
	if t.URL == "" || !strings.HasPrefix(t.URL, "http") {
		return "<b>" + name + "</b>"
	}
	return fmt.Sprintf("<b><a href=\"%s\">%s</a></b>", Esc(t.URL), name)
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

func statusLine(status string, isVideo bool) string {
	switch status {
	case Paused:
		return "⏸ <b>paused</b> · on hold rn"
	case Muted:
		return "🔇 <b>muted</b> · shh mode"
	case Resumed:
		return "▶️ <b>back on</b> · we're so back"
	case Unmuted:
		return "🔊 <b>unmuted</b> · volume up"
	}
	if isVideo {
		return "🎬 <b>now streaming</b> · eyes on the vc"
	}
	return "🎧 <b>now vibing</b> · live in the vc"
}

// NowPlaying is the caption under the player card. by names who changed the state.
func NowPlaying(t *utils.PlayerCache, status, by string) string {
	var b strings.Builder
	b.WriteString(statusLine(status, t.IsVideo))
	b.WriteString("\n\n<blockquote>")
	b.WriteString(trackLink(t))
	if t.Channel != "" {
		b.WriteString("\n🎙 " + Esc(Short(t.Channel, 60)))
	}
	b.WriteString("</blockquote>\n")
	fmt.Fprintf(&b, "⏱ <code>%s</code>", Dur(t.Duration))
	if v := thumb.FormatViews(t.Views); v != "" {
		b.WriteString(" · 👀 " + Esc(v))
	}
	if t.Loop > 0 {
		fmt.Fprintf(&b, " · 🔁 x%d", t.Loop)
	}
	if t.User != "" {
		b.WriteString("\n🙋 asked by <b>" + Esc(Short(t.User, 40)) + "</b>")
	}
	if by != "" {
		verb := map[string]string{Paused: "paused", Muted: "muted", Resumed: "resumed", Unmuted: "unmuted"}[status]
		if verb != "" {
			fmt.Fprintf(&b, "\n<i>%s by %s</i>", verb, Esc(Short(by, 40)))
		}
	}
	return b.String()
}

// Queued is shown when a track joins the queue instead of playing right away;
// position is its place among the waiting tracks (1 = next).
func Queued(t *utils.PlayerCache, position int) string {
	line := fmt.Sprintf("#%d in line", position)
	vibe := "it's coming, trust 🫡"
	if position <= 1 {
		line = "up next"
		vibe = "next in line, chill 😌"
	}
	return fmt.Sprintf("➕ <b>queued up</b> · %s\n\n<blockquote>%s</blockquote>\n⏱ <code>%s</code> · 🙋 %s\n<i>%s</i>",
		line, trackLink(t), Dur(t.Duration), Esc(Short(t.User, 40)), vibe)
}

// Downloading is the progress text while a track is fetched.
func Downloading(name string) string {
	return fmt.Sprintf("⏳ <b>cooking</b> · <i>%s</i>\nhold up, it's loading…", Esc(Short(name, 70)))
}

// Searching is the first reply to /play.
func Searching(video bool) string {
	if video {
		return "🔎 <b>finding that video</b>…"
	}
	return "🔎 <b>searching</b> · one sec…"
}

// Stopped is shown when someone ends the session.
func Stopped(by string) string {
	return fmt.Sprintf("⏹ <b>session ended</b> · by %s\n<i>vc's quiet now. /play to start the next vibe ✌️</i>", Esc(by))
}

// QueueDone is shown when the last track ends.
const QueueDone = "🫥 <b>queue khatam</b> · nothing left to play\n<i>drop a song with /play and we're back</i>"

// NoPlayback is the answer when nothing is playing.
const NoPlayback = "😶 nothing's playing rn — try /play"

// QueuePopup is the short "up next" list shown in a popup (Telegram allows 200 chars).
func QueuePopup(queue []*utils.PlayerCache) string {
	if len(queue) <= 1 {
		return "📜 queue's empty after this one — /play to add more"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "📜 up next (%d)\n", len(queue)-1)
	for i, t := range queue[1:] {
		line := fmt.Sprintf("%d. %s\n", i+1, Short(t.Name, 34))
		if b.Len()+len(line) > 185 {
			b.WriteString("…")
			break
		}
		b.WriteString(line)
	}
	return strings.TrimSpace(b.String())
}
