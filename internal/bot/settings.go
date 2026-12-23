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
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/messaging"
	"ashokshau/tgmusic/internal/thumb"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"slices"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

// settingInfo explains a setting when its name is tapped (popups hold 200 characters).
var settingInfo = map[string]string{
	"play":     "who can start songs with /play: everyone, or only admins and people they /auth",
	"admin":    "who can pause, skip, seek, change the sound or stop: everyone, or only admins and people they /auth",
	"vote":     "when only admins control the player: 3 members together can skip a song, and whoever asked for it can skip it alone",
	"card":     "the picture that comes with every song: zine, vinyl, poster, cinema, or mix for a different one each time",
	"autoplay": "when the queue ends i keep going with similar songs, in every session",
	"silent":   "no player messages at all, the music just plays",
	"delete":   "remove /commands from the chat after reading them",
	"clean":    "delete my own messages after a few minutes, the player too",
}

// cleanSteps is what "delete my posts" cycles through; 0 = keep them.
var cleanSteps = []int{0, 2, 3, 5, 7}

func settingsView(chatID int64) (utils.SettingsView, error) {
	clean, err := db.Instance.GetCleanSettings(chatID)
	if err != nil {
		return utils.SettingsView{}, err
	}
	v := utils.SettingsView{
		PlayAdmins:    db.Instance.GetPlayMode(chatID),
		ControlAdmins: db.Instance.GetAdminMode(chatID) == utils.Admins,
		VoteSkip:      db.Instance.GetVoteSkip(chatID),
		Autoplay:      db.Instance.GetAutoplayDefault(chatID),
		CardStyle:     db.Instance.GetCardStyle(chatID),
		Silent:        clean.Silent,
		DeleteCmds:    db.Instance.GetCmdDelete(chatID),
	}
	if clean.AutoDelete {
		v.CleanMinutes = clean.Minutes
	}
	return v, nil
}

func settingsText(title string) string {
	return "<b>settings</b> · " + ui.Esc(ui.Short(title, 50)) +
		"\n\n<i>tap a value to change it, tap a name to see what it does</i>"
}

func settingsHandler(c *td.Client, m *td.Message) error {
	if m.IsPrivate() {
		_, _ = m.ReplyText(c, "send /settings in your group", nil)
		return nil
	}

	chatID := m.ChatId
	chat, err := m.GetChat(c)
	if err != nil || !messaging.IsGroup(chat) {
		return nil
	}

	deleteCmd(c, m)

	if accessErr := cache.SettingsAccess(c, chatID, m.SenderID(), "main"); accessErr != nil {
		_, _ = m.ReplyText(c, accessErr.Error(), nil)
		return td.EndGroups
	}
	view, err := settingsView(chatID)
	if err != nil {
		_, _ = m.ReplyText(c, "couldn't load settings, try again in a bit", nil)
		return td.EndGroups
	}
	_, err = m.ReplyText(c, settingsText(chat.Title), &td.SendMessageOpts{ReplyMarkup: utils.SettingsKeyboard(view), ParseMode: td.ParseModeHTML})
	return err
}

func settingsCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery, cancelCleanup func(int64)) error {
	alert := &td.CallbackAnswerOpts{ShowAlert: true}
	if cb.IsPrivate() {
		return nil
	}

	chatID := cb.ChatId
	chat, err := c.GetChat(chatID)
	if err != nil || !messaging.IsGroup(chat) {
		return cb.Answer(c, "settings only work in groups", alert)
	}

	key := strings.TrimPrefix(cb.DataString(), "settings_")
	if name, ok := strings.CutPrefix(key, "info_"); ok {
		return cb.Answer(c, settingInfo[name], alert)
	}
	if settingInfo[key] == "" {
		return cb.Answer(c, "old button, open /settings again", nil)
	}
	for _, need := range []string{"main", key} {
		if accessErr := cache.SettingsAccess(c, chatID, cb.SenderUserId, need); accessErr != nil {
			return cb.Answer(c, accessErr.Error(), alert)
		}
	}
	now, err := settingsView(chatID)
	if err != nil {
		return cb.Answer(c, "couldn't load settings, try again in a bit", nil)
	}

	switch key {
	case "play":
		err = db.Instance.SetPlayMode(chatID, !now.PlayAdmins)
	case "admin":
		mode := utils.Admins
		if now.ControlAdmins {
			mode = utils.Everyone
		}
		err = db.Instance.SetAdminMode(chatID, mode)
	case "vote":
		err = db.Instance.SetVoteSkip(chatID, !now.VoteSkip)
	case "card":
		i := slices.Index(thumb.Styles, now.CardStyle)
		err = db.Instance.SetCardStyle(chatID, thumb.Styles[(i+1)%len(thumb.Styles)])
	case "autoplay":
		if err = db.Instance.SetAutoplayDefault(chatID, !now.Autoplay); err == nil && cache.ChatCache.IsActive(chatID) {
			cache.ChatCache.SetAutoplay(chatID, !now.Autoplay)
		}
	case "silent":
		err = db.Instance.SetSilentMode(chatID, !now.Silent)
	case "delete":
		if !now.DeleteCmds && !cache.BotCanDeleteCommands(c, chatID) {
			return cb.Answer(c, "i need the delete messages permission for that", alert)
		}
		err = db.Instance.SetCmdDelete(chatID, !now.DeleteCmds)
	case "clean":
		minutes := nextCleanStep(now.CleanMinutes)
		if minutes > 0 {
			err = db.Instance.SetAutoDeleteMinutes(chatID, minutes)
		}
		if err == nil {
			err = db.Instance.SetAutoDelete(chatID, minutes > 0)
		}
		if err == nil && minutes == 0 && cancelCleanup != nil {
			cancelCleanup(chatID)
		}
	}
	if err != nil {
		c.Logger.Warn("couldn't save a setting", "key", key, "error", err)
		return cb.Answer(c, "couldn't save that, try again", alert)
	}
	view, err := settingsView(chatID)
	if err != nil {
		return cb.Answer(c, "couldn't load settings, try again in a bit", nil)
	}
	_ = cb.Answer(c, "✓ saved", nil)
	_, err = cb.EditMessageText(c, settingsText(chat.Title), &td.EditMessageTextOpts{ReplyMarkup: utils.SettingsKeyboard(view), ParseMode: td.ParseModeHTML})
	return err
}

func nextCleanStep(minutes int) int {
	for _, step := range cleanSteps {
		if step > minutes {
			return step
		}
	}
	return 0
}
