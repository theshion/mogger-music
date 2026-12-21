/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 *  Modified for Mogger Music (new button design).
 */

package utils

import (
	"ashokshau/tgmusic/internal/config"
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	"github.com/AshokShau/gotdbot"
)

func cb(text, data string, style gotdbot.ButtonStyle) gotdbot.InlineKeyboardButton {
	return gotdbot.InlineKeyboardButton{
		Text: text,
		Type: &gotdbot.InlineKeyboardButtonTypeCallback{
			Data: []byte(data),
		},
		Style: style,
	}
}

func url(text, link string, style gotdbot.ButtonStyle) gotdbot.InlineKeyboardButton {
	return gotdbot.InlineKeyboardButton{
		Text: text,
		Type: &gotdbot.InlineKeyboardButtonTypeUrl{
			Url: link,
		},
		Style: style,
	}
}

// Mogger Music look: emoji-first, lowercase labels, Telegram's colored button styles.
var (
	primary = gotdbot.ButtonStylePrimary{}
	success = gotdbot.ButtonStyleSuccess{}
	danger  = gotdbot.ButtonStyleDanger{}
	plain   = gotdbot.ButtonStyleDefault{}
)

var CloseBtn = cb("✕ close", "vcplay_close", plain)
var HomeBtn = cb("🏠 home", "help_back", primary)
var HelpBtn = cb("📖 commands", "help_all", primary)
var UserBtn = cb("🎧 everyone", "help_user", plain)
var AdminBtn = cb("🛡 admins", "help_admin", plain)
var OwnerBtn = cb("👑 owner", "help_owner", plain)
var DevsBtn = cb("🧑‍💻 devs", "help_devs", plain)
var PlaylistBtn = cb("📂 playlists", "help_playlist", plain)
var AutoplayBtn = cb("♾ autoplay", "help_autoplay", plain)

// SourceCodeBtn points at this bot's source, as the GPL asks.
var SourceCodeBtn = url("💜 source", config.SourceURL, plain)

// supportRow holds the updates/group links, when they are configured.
func supportRow() []gotdbot.InlineKeyboardButton {
	var row []gotdbot.InlineKeyboardButton
	if config.SupportChannel != "" {
		row = append(row, url("📣 updates", config.SupportChannel, plain))
	}
	if config.SupportGroup != "" {
		row = append(row, url("💬 support", config.SupportGroup, plain))
	}
	return row
}

func rows(r ...[]gotdbot.InlineKeyboardButton) *gotdbot.ReplyMarkupInlineKeyboard {
	out := make([][]gotdbot.InlineKeyboardButton, 0, len(r))
	for _, row := range r {
		if len(row) > 0 {
			out = append(out, row)
		}
	}
	return &gotdbot.ReplyMarkupInlineKeyboard{Rows: out}
}

func SupportKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows(supportRow(), []gotdbot.InlineKeyboardButton{HelpBtn, CloseBtn})
}

func SupportBtn() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows(supportRow(), []gotdbot.InlineKeyboardButton{SourceCodeBtn})
}

func toggle(on bool, yes, no string) (string, gotdbot.ButtonStyle) {
	if on {
		return "✅ " + yes, success
	}
	return "❌ " + no, danger
}

func SettingsKeyboard(playMode, adminMode string, cmdDelete bool, language string, autoplay bool) *gotdbot.ReplyMarkupInlineKeyboard {
	playText, playStyle := "🌍 everyone", gotdbot.ButtonStyle(success)
	if playMode == Admins {
		playText, playStyle = "🛡 admins only", primary
	}
	adminText, adminStyle := "🌍 everyone", gotdbot.ButtonStyle(success)
	if adminMode == Admins {
		adminText, adminStyle = "🛡 admins only", primary
	}
	deleteText, deleteStyle := toggle(cmdDelete, "on", "off")
	autoText, autoStyle := toggle(autoplay, "on", "off")

	langText := "🇬🇧 english"
	if language != "en" && language != "" {
		langText = "🌐 " + language
	}

	label := func(text string) gotdbot.InlineKeyboardButton {
		return cb(text, "settings_main", plain)
	}
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{label("🎶 who can /play"), cb(playText, "settings_play", playStyle)},
			{label("🎛 who can control"), cb(adminText, "settings_admin", adminStyle)},
			{label("🧹 delete commands"), cb(deleteText, "settings_delete", deleteStyle)},
			{label("♾ autoplay"), cb(autoText, "settings_autoplay", autoStyle)},
			{label("🗣 language"), cb(langText, "settings_lang", plain)},
			{CloseBtn},
		},
	}
}

func HelpMenuKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows(
		[]gotdbot.InlineKeyboardButton{UserBtn, AdminBtn, OwnerBtn},
		[]gotdbot.InlineKeyboardButton{PlaylistBtn, AutoplayBtn, DevsBtn},
		[]gotdbot.InlineKeyboardButton{HomeBtn, CloseBtn},
	)
}

func BackHelpMenuKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows(
		[]gotdbot.InlineKeyboardButton{cb("⬅️ back", "help_all", primary), HomeBtn},
		[]gotdbot.InlineKeyboardButton{SourceCodeBtn, CloseBtn},
	)
}

// ControlButtons is the player panel. mode is the state the panel should show:
// "play"/"resume"/"unmute" = playing, "pause" = paused, "mute" = muted, "" = idle.
func ControlButtons(mode string) *gotdbot.ReplyMarkupInlineKeyboard {
	pauseBtn := cb("⏸ pause", "play_pause", primary)
	resumeBtn := cb("▶️ resume", "play_resume", success)
	skipBtn := cb("⏭ skip", "play_skip", plain)
	stopBtn := cb("⏹ stop", "play_stop", danger)
	muteBtn := cb("🔇 mute", "play_mute", plain)
	unmuteBtn := cb("🔊 unmute", "play_unmute", success)
	queueBtn := cb("📜 queue", "play_queue", plain)
	saveBtn := cb("💾 save", "play_add_to_list", plain)

	switch mode {
	case "play", "resume", "unmute":
		return rows(
			[]gotdbot.InlineKeyboardButton{pauseBtn, skipBtn, stopBtn},
			[]gotdbot.InlineKeyboardButton{muteBtn, queueBtn, saveBtn},
			[]gotdbot.InlineKeyboardButton{CloseBtn},
		)
	case "pause":
		return rows(
			[]gotdbot.InlineKeyboardButton{resumeBtn, skipBtn, stopBtn},
			[]gotdbot.InlineKeyboardButton{muteBtn, queueBtn, saveBtn},
			[]gotdbot.InlineKeyboardButton{CloseBtn},
		)
	case "mute":
		return rows(
			[]gotdbot.InlineKeyboardButton{pauseBtn, skipBtn, stopBtn},
			[]gotdbot.InlineKeyboardButton{unmuteBtn, queueBtn, saveBtn},
			[]gotdbot.InlineKeyboardButton{CloseBtn},
		)
	default:
		return rows([]gotdbot.InlineKeyboardButton{CloseBtn})
	}
}

func AddMeMarkup(username string) *gotdbot.ReplyMarkupInlineKeyboard {
	addMeBtn := url(
		"➕ add me to your gc",
		fmt.Sprintf("https://t.me/%s?startgroup=true", username),
		primary,
	)
	return rows(
		[]gotdbot.InlineKeyboardButton{addMeBtn},
		[]gotdbot.InlineKeyboardButton{HelpBtn},
		supportRow(),
		[]gotdbot.InlineKeyboardButton{SourceCodeBtn},
	)
}

func PlayNowButton(trackID string) gotdbot.InlineKeyboardButton {
	return cb("▶️ play now", PlayNowCallbackData(trackID), primary)
}

func QueueMarkup(trackID string) *gotdbot.ReplyMarkupInlineKeyboard {
	return rows([]gotdbot.InlineKeyboardButton{PlayNowButton(trackID), CloseBtn})
}

// PlayNowCallbackData keeps Telegram remote file IDs within the 64-byte callback
// limit without changing the original IDs needed for downloading queued files.
func PlayNowCallbackData(trackID string) string {
	data := "play_now_" + trackID
	if len(data) <= 64 {
		return data
	}
	hash := sha256.Sum256([]byte(trackID))
	return "play_now_hash_" + base64.RawURLEncoding.EncodeToString(hash[:])
}
