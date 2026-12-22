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
	"strconv"

	td "github.com/AshokShau/gotdbot"
)

func seekHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}
	chatID := m.ChatId

	if !cache.ChatCache.IsActive(chatID) {
		_, err := m.ReplyText(c, ui.NoPlayback, nil)
		return err
	}

	playingSong := cache.ChatCache.GetPlayingTrack(chatID)
	if playingSong == nil {
		_, err := m.ReplyText(c, ui.NoPlayback, nil)
		return err
	}

	args := Args(m)
	if args == "" {
		_, _ = m.ReplyText(c, "▸▸ <b>jump ahead</b>\n<code>/seek 30</code> · skip 30 seconds forward", replyOpts)
		return nil
	}

	seekTime, err := strconv.Atoi(args)
	if err != nil {
		_, _ = m.ReplyText(c, "seconds only, like <code>/seek 30</code>", replyOpts)
		return nil
	}

	if seekTime < 10 {
		_, _ = m.ReplyText(c, "▸▸ at least 10 seconds pls", nil)
		return nil
	}

	currDur, err := calls.Calls.PlayedTime(chatID)
	if err != nil {
		_, _ = m.ReplyText(c, "couldn't read where the song is at", nil)
		return nil
	}

	toSeek := int32(currDur) + int32(seekTime)
	if toSeek >= playingSong.Duration {
		_, _ = m.ReplyText(c, fmt.Sprintf("that's past the end (track is %s)", ui.Dur(playingSong.Duration)), nil)
		return nil
	}

	if err = calls.Calls.SeekStream(c, chatID, seekTime); err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("seek failed: <code>%s</code>", ui.Esc(err.Error())), replyOpts)
		return nil
	}

	ui.SetPanelMode(chatID, "play")
	ui.RefreshPanel(c, chatID)
	_, _ = messaging.Reply(c, m, fmt.Sprintf("▸▸ <b>skipped ahead %s</b> · now at <code>%s</code>\n<i>by %s</i>", ui.Dur(int32(seekTime)), ui.Dur(toSeek), ui.Esc(firstName(c, m))), replyOpts)
	return nil
}
