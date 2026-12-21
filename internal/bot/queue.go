/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package bot

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/calls"
	"ashokshau/tgmusic/internal/messaging"
	"ashokshau/tgmusic/internal/ui"
	"fmt"
	"math"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func queueHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	chat, err := c.GetChat(chatID)
	if err != nil {
		_, _ = m.ReplyText(c, "😵 couldn't load this chat", nil)
		return nil
	}

	queue := cache.ChatCache.GetQueue(chatID)
	if len(queue) == 0 || !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}

	current := queue[0]
	played := int32(0)
	if t, err := calls.Calls.PlayedTime(chatID); err == nil && t > 0 && t < math.MaxInt32 {
		played = int32(t)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "📜 <b>the queue</b> · %s\n\n", ui.Esc(ui.Short(chat.Title, 40)))
	b.WriteString("🎧 <b>now vibing</b>\n<blockquote>")
	fmt.Fprintf(&b, "<b>%s</b>\n", ui.Esc(truncate(current.Name, 60)))
	fmt.Fprintf(&b, "%s <code>%s / %s</code>", ui.Bar(played, current.Duration, 10), ui.Dur(played), ui.Dur(current.Duration))
	if current.Loop > 0 {
		fmt.Fprintf(&b, " · 🔁 x%d", current.Loop)
	}
	fmt.Fprintf(&b, "\n🙋 %s</blockquote>", ui.Esc(current.User))

	if len(queue) > 1 {
		var total int32
		for _, song := range queue[1:] {
			total += song.Duration
		}
		fmt.Fprintf(&b, "\n⏭ <b>up next</b> · %d tracks · <code>%s</code>\n<blockquote expandable>", len(queue)-1, ui.Dur(total))
		for i, song := range queue[1:] {
			if i >= 14 {
				fmt.Fprintf(&b, "…and %d more", len(queue)-15)
				break
			}
			fmt.Fprintf(&b, "<b>%d.</b> %s · <code>%s</code>\n", i+1, ui.Esc(truncate(song.Name, 45)), ui.Dur(song.Duration))
		}
		b.WriteString("</blockquote>")
	} else {
		b.WriteString("\n<i>nothing after this one — /play to keep it going</i>")
	}

	text := b.String()
	if len(text) > 4096 {
		text = fmt.Sprintf("📜 <b>the queue</b>\n\n🎧 %s\n<code>%s / %s</code>\n\n%d tracks in total",
			ui.Esc(truncate(current.Name, 45)), ui.Dur(played), ui.Dur(current.Duration), len(queue))
	}

	_, err = messaging.Reply(c, m, text, replyOpts)
	return err
}
