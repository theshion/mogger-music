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
	"fmt"

	td "github.com/AshokShau/gotdbot"
)

const autoplayText = "∞  <b>autoplay</b>\n\nwhen the queue ends i keep going with songs like the last one.\n<i>this is for the current session · /settings makes it permanent</i>"

func autoplayHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if cache.ChatCache.GetPlayingTrack(chatID) == nil {
		_, err := m.ReplyText(c, ui.NoPlayback, nil)
		return err
	}

	state := cache.ChatCache.GetAutoplay(chatID)
	text := autoplayText
	button := autoplayButton(state)

	_, err := m.ReplyText(c, text, &td.SendMessageOpts{
		ParseMode:   "HTML",
		ReplyMarkup: button,
	})
	return err
}

func autoplayCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	if !adminModeCB(c, cb) {
		return nil
	}

	chatID := cb.ChatId
	if cache.ChatCache.GetPlayingTrack(chatID) == nil {
		_ = cb.Answer(c, ui.NoPlayback, &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}

	state := cache.ChatCache.GetAutoplay(chatID)
	newState := !state
	cache.ChatCache.SetAutoplay(chatID, newState)

	text := autoplayText
	button := autoplayButton(newState)

	_, err := cb.EditMessageText(c, text, &td.EditMessageTextOpts{
		ParseMode:   "HTML",
		ReplyMarkup: button,
	})
	if err != nil {
		c.Logger.Warn("Failed to edit autoplay message", "error", err)
	}

	var status string
	if newState {
		status = "on ✓"
	} else {
		status = "off"
	}
	_ = cb.Answer(c, fmt.Sprintf("∞ autoplay %s", status), nil)

	return nil
}

func autoplayButton(state bool) *td.ReplyMarkupInlineKeyboard {
	var text string
	if state {
		text = "✓ autoplay on"
	} else {
		text = "autoplay off"
	}

	return &td.ReplyMarkupInlineKeyboard{
		Rows: [][]td.InlineKeyboardButton{
			{
				{
					Text: text,
					Type: &td.InlineKeyboardButtonTypeCallback{
						Data: []byte("autoplay_toggle"),
					},
				},
			},
		},
	}
}
