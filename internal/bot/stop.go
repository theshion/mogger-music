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
	"ashokshau/tgmusic/internal/utils"

	td "github.com/AshokShau/gotdbot"
)

func stopHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId
	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}

	_ = calls.Calls.Stop(chatID, false)
	ui.RemovePanel(c, chatID)
	_, _ = messaging.Reply(c, m, ui.Stopped(firstName(c, m), cache.Sessions.Take(chatID)), &td.SendMessageOpts{ParseMode: "HTML", ReplyMarkup: utils.EndedButtons()})
	return nil
}
