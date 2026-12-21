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
	"ashokshau/tgmusic/internal/ui"
	"fmt"

	td "github.com/AshokShau/gotdbot"
)

func muteHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	if args := Args(m); args != "" {
		return td.EndGroups
	}

	chatID := m.ChatId
	if !cache.ChatCache.IsActive(chatID) {
		_, err := m.ReplyText(c, ui.NoPlayback, nil)
		return err
	}

	if _, err := calls.Calls.Mute(chatID); err != nil {
		_, err = m.ReplyText(c, fmt.Sprintf("😵 couldn't mute: %s", err.Error()), nil)
		return err
	}

	return panelReply(c, m, ui.Muted, "mute")
}

func unmuteHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	if args := Args(m); args != "" {
		return td.EndGroups
	}

	chatID := m.ChatId
	if !cache.ChatCache.IsActive(chatID) {
		_, err := m.ReplyText(c, ui.NoPlayback, nil)
		return err
	}

	if _, err := calls.Calls.Unmute(chatID); err != nil {
		_, err = m.ReplyText(c, fmt.Sprintf("😵 couldn't unmute: %s", err.Error()), nil)
		return err
	}

	return panelReply(c, m, ui.Unmuted, "unmute")
}
