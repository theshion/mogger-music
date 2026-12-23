/*
 * Mogger Music - list texts: queue, search results, lyrics
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package ui

import (
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"strings"
)

// QueueText is /queue: the current song with its progress, then waiting tracks
// start..end (0 = next). left is the time until the queue runs out, 0 when unknown.
func QueueText(queue []*utils.PlayerCache, played int32, start, end int, left int32) string {
	now := queue[0]
	var b strings.Builder
	fmt.Fprintf(&b, "♪  <b>Playing now</b>\n<blockquote><b>%s</b>\n<code>%s</code>\nRequested by %s", trackLink(now), ProgressText(played, now.Duration), Esc(Short(now.User, 40)))
	if now.Loop > 0 {
		fmt.Fprintf(&b, " · ↻ %d more", now.Loop)
	}
	b.WriteString("</blockquote>\n\n")

	waiting := len(queue) - 1
	if waiting == 0 {
		b.WriteString("≡  <b>Nothing waiting</b>\n<i>/play adds a song, autoplay finds similar ones</i>")
		return b.String()
	}
	songs := "songs"
	if waiting == 1 {
		songs = "song"
	}
	fmt.Fprintf(&b, "≡  <b>Up next</b> · %d %s", waiting, songs)
	if left > 0 {
		b.WriteString(" · All done in " + About(left))
	}
	b.WriteString("\n<blockquote>")
	for i := start; i < end && i+1 < len(queue); i++ {
		t := queue[i+1]
		if i > start {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "<b>%d</b>  %s · <code>%s</code>", i+1, Esc(Short(TrackName(t), 42)), Dur(t.Duration))
	}
	b.WriteString("</blockquote>\n<i>/jump 3 · /move 5 1 · /remove 2</i>")
	return b.String()
}

// PickList is a numbered list of songs; the buttons below carry the same numbers. The
// titles stay as uploaded: "cover", "live" or "remix" is what people choose by.
func PickList(title string, tracks []utils.GetUrlTrack) string {
	var b strings.Builder
	fmt.Fprintf(&b, "♪  <b>%s</b>\n\n", Esc(title))
	for i, t := range tracks {
		sub := Esc(Short(orElse(strings.TrimSuffix(t.Channel, " - Topic"), t.Platform), 30))
		fmt.Fprintf(&b, "<b>%d</b>  %s\n     <i>%s</i> · <code>%s</code>\n", i+1, Esc(Short(strings.Join(strings.Fields(t.Title), " "), 64)), sub, Dur(t.Duration))
	}
	b.WriteString("\n<i>Tap a number to play it</i>")
	return b.String()
}

// LyricsText is a full song text, cut at a line break to fit one Telegram message.
func LyricsText(title, artist, text string) string {
	head := "♪  <b>" + Esc(Short(title, 80)) + "</b>"
	if artist != "" {
		head += "\n" + Esc(Short(artist, 60))
	}
	const room = 3600
	if r := []rune(text); len(r) > room {
		text = string(r[:room])
		if i := strings.LastIndexByte(text, '\n'); i > 0 {
			text = text[:i]
		}
		text += "\n…"
	}
	return head + "\n\n<blockquote expandable>" + Esc(text) + "</blockquote>\n<i>Lyrics from lrclib.net</i>"
}
