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
	"fmt"

	td "github.com/AshokShau/gotdbot"
)

func pauseHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}

	if _, err := calls.Calls.Pause(chatID); err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("😵 couldn't pause: %s", err.Error()), nil)
		return nil
	}

	return panelReply(c, m, ui.Paused, "pause")
}

func resumeHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if chatID > 0 {
		_, _ = m.ReplyText(c, "🫠 this only works in groups", nil)
		return nil
	}

	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}

	if _, err := calls.Calls.Resume(chatID); err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("😵 couldn't resume: %s", err.Error()), nil)
		return nil
	}

	return panelReply(c, m, ui.Resumed, "resume")
}

// panelReply answers a playback command with the player panel in its new state.
func panelReply(c *td.Client, m *td.Message, status, mode string) error {
	track := cache.ChatCache.GetPlayingTrack(m.ChatId)
	if track == nil {
		_, err := messaging.Reply(c, m, ui.NoPlayback, nil)
		return err
	}
	_, err := messaging.Reply(c, m, ui.NowPlaying(track, status, firstName(c, m)), &td.SendMessageOpts{
		ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: utils.ControlButtons(mode),
	})
	return err
}
