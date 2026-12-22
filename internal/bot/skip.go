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

	td "github.com/AshokShau/gotdbot"
)

func skipHandler(c *td.Client, m *td.Message) error {
	if m.IsPrivate() {
		return td.EndGroups
	}
	chatID := m.ChatId
	if !checkBotAdmin(c, chatID, func(msg string) { _, _ = m.ReplyText(c, msg, nil) }) {
		return td.EndGroups
	}
	deleteCmd(c, m)

	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}

	if allowed, note := maySkip(chatID, m.SenderID()); !allowed {
		_, _ = m.ReplyText(c, note, nil)
		return nil
	}
	_ = calls.Calls.PlayNext(c, chatID, messaging.SilentCommand(m))
	return nil
}
