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
	"ashokshau/tgmusic/internal/messaging"
	"ashokshau/tgmusic/internal/ui"
	"fmt"
	"strconv"

	td "github.com/AshokShau/gotdbot"
)

func loopHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if !cache.ChatCache.IsActive(chatID) {
		_, err := m.ReplyText(c, ui.NoPlayback, nil)
		return err
	}

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(c, "↻ <b>loop it</b>\n\n<code>/loop 3</code> · play this one 3 more times (max 10)\n<code>/loop 0</code> · stop looping", &td.SendMessageOpts{ParseMode: "HTML"})
		return err
	}

	argsInt, err := strconv.Atoi(args)
	if err != nil {
		_, _ = m.ReplyText(c, "give me a number from 0 to 10", nil)
		return nil
	}

	if argsInt < 0 || argsInt > 10 {
		_, err = m.ReplyText(c, "give me a number from 0 to 10", nil)
		return err
	}

	cache.ChatCache.SetLoopCount(chatID, argsInt)
	ui.RefreshPanel(c, chatID)

	var action string
	if argsInt == 0 {
		action = "↻ <b>loop off</b>"
	} else {
		action = fmt.Sprintf("↻ <b>on repeat</b> · %d more", argsInt)
	}

	_, err = messaging.Reply(c, m, fmt.Sprintf("%s\n<i>set by %s</i>", action, ui.Esc(firstName(c, m))), replyOpts)
	return err
}
