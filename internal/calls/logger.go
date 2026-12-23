/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package calls

import (
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"

	td "github.com/AshokShau/gotdbot"
)

func sendLogger(client *td.Client, chatID int64, song *utils.PlayerCache) {
	if chatID == 0 || song == nil || chatID == config.LoggerId {
		return
	}

	text := fmt.Sprintf(
		"♪  <b>Playing</b> in <code>%d</code>\n\n<blockquote><b><a href=\"%s\">%s</a></b>\n%s · %s · Video: %t\nRequested by %s</blockquote>",
		chatID, ui.Esc(song.URL), ui.Esc(ui.Short(song.Name, 90)), ui.Dur(song.Duration), ui.Esc(song.Platform), song.IsVideo, ui.Esc(song.User),
	)

	_, err := client.SendMessage(config.LoggerId, text, &td.SendMessageOpts{DisableWebPagePreview: true, ParseMode: "HTML"})
	if err != nil {
		logger.Warn("Failed to send the message", "error", err)
	}
}
