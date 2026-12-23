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
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"

	"time"

	td "github.com/AshokShau/gotdbot"
)

func handleVoiceChatMessage(c *td.Client, update *td.UpdateNewMessage) error {
	m := update.Message
	chatID := m.ChatId

	if m.IsGroup() {
		text := "<b>This group is too old-school for voice chats</b>\n\n" +
			"Telegram has to turn it into a supergroup first: open the group settings, set <i>chat history for new members</i> to visible, then add me again and make me admin.\n\n" +
			"<i>I'm leaving for now, see you in a minute</i>"

		_, _ = c.SendMessage(chatID, text, &td.SendMessageOpts{
			ReplyMarkup:           utils.AddMeMarkup(c.Me().Usernames.EditableUsername),
			DisableWebPagePreview: true,
			ParseMode:             "HTML",
		})

		time.Sleep(1 * time.Second)
		_ = c.LeaveChat(chatID)
		return nil
	}

	go storeChatToDB(chatID)

	if m.Content == nil {
		return nil
	}
	var message string
	switch m.Content.(type) {
	case *td.MessageVideoChatStarted:
		cache.ChatCache.ClearChat(chatID)
		message = "●  Voice chat is on · /play song name"
	case *td.MessageVideoChatEnded:
		cache.ChatCache.ClearChat(chatID)
		ui.RemovePanel(c, chatID)
		message = ui.VoiceChatEnded(cache.Sessions.Take(chatID))
	default:
		return nil
	}

	_, _ = c.SendMessage(chatID, message, &td.SendMessageOpts{ParseMode: "HTML"})
	return td.EndGroups
}
