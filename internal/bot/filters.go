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
	"ashokshau/tgmusic/internal/utils"
	"slices"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func checkBotAdmin(c *td.Client, chatID int64, replyErr func(msg string)) bool {
	botStatus, err := cache.GetUserAdmin(c, chatID, c.Me().Id, false)
	if err != nil {
		if strings.Contains(err.Error(), "is not an administrator in chat") {
			replyErr("🛡 make me admin first (with the invite users permission) and try again")
		} else {
			c.Logger.Warn("GetUserAdmin error", "error", err)
			replyErr("😵 couldn't check my admin rights — try /reload")
		}
		return false
	}

	switch s := botStatus.Status.(type) {
	case *td.ChatMemberStatusCreator:
		return true
	case *td.ChatMemberStatusAdministrator:
		if s.Rights == nil || !s.Rights.CanInviteUsers {
			replyErr("🛡 i need the invite users permission to bring the assistant in")
			return false
		}
		return true
	default:
		replyErr("🛡 i'm not admin here (just promoted me? send /reload)")
		return false
	}
}

func deleteCmd(c *td.Client, m *td.Message) {
	if m == nil || m.IsPrivate() {
		return
	}
	if db.Instance.GetCmdDelete(m.ChatId) {
		_ = m.Delete(c, &td.DeleteMessagesOpts{Revoke: true})
	}
}

func adminMode(c *td.Client, m *td.Message) bool {

	if m.IsPrivate() {
		return false
	}

	chatID := m.ChatId

	if !checkBotAdmin(c, chatID, func(msg string) { _, _ = m.ReplyText(c, msg, nil) }) {
		return false
	}

	deleteCmd(c, m)

	userID := m.SenderID()
	switch db.Instance.GetAdminMode(chatID) {
	case utils.Everyone:
		return true
	case utils.Admins:
		if db.Instance.IsAdmin(chatID, userID) || db.Instance.IsAuthUser(chatID, userID) {
			return true
		}
		_, _ = m.ReplyText(c, "🛡 admins only, bestie", nil)
		return false
	default:
		_, _ = m.ReplyText(c, "🙅 you can't use that here", nil)
		return false
	}
}

func adminModeCB(c *td.Client, cb *td.UpdateNewCallbackQuery) bool {
	if cb.IsPrivate() {
		return false
	}

	chatID := cb.ChatId

	if !checkBotAdmin(c, chatID, func(msg string) { _ = cb.Answer(c, msg, &td.CallbackAnswerOpts{ShowAlert: true}) }) {
		return false
	}

	userID := cb.SenderUserId
	switch db.Instance.GetAdminMode(chatID) {
	case utils.Everyone:
		return true
	case utils.Admins:
		if db.Instance.IsAdmin(chatID, userID) || db.Instance.IsAuthUser(chatID, userID) {
			return true
		}
		_ = cb.Answer(c, "🛡 admins only, bestie", &td.CallbackAnswerOpts{ShowAlert: true})
		return false
	default:
		_ = cb.Answer(c, "🙅 you can't use that here", &td.CallbackAnswerOpts{ShowAlert: true})
		return false
	}
}

// playModeCB is playMode for buttons that start music (🔁 play it again).
func playModeCB(c *td.Client, cb *td.UpdateNewCallbackQuery) bool {
	if cb.IsPrivate() {
		return false
	}
	chatID := cb.ChatId
	if !checkBotAdmin(c, chatID, func(msg string) { _ = cb.Answer(c, msg, &td.CallbackAnswerOpts{ShowAlert: true}) }) {
		return false
	}
	if !db.Instance.GetPlayMode(chatID) {
		return true
	}
	userID := cb.SenderUserId
	if db.Instance.IsAdmin(chatID, userID) || db.Instance.IsAuthUser(chatID, userID) {
		return true
	}
	_ = cb.Answer(c, "🛡 only admins can /play in this group rn", &td.CallbackAnswerOpts{ShowAlert: true})
	return false
}

func playMode(c *td.Client, m *td.Message) bool {
	if m.IsPrivate() {
		return false
	}

	chatID := m.ChatID()

	if !checkBotAdmin(c, chatID, func(msg string) { _, _ = m.ReplyText(c, msg, nil) }) {
		return false
	}

	deleteCmd(c, m)

	if db.Instance.GetPlayMode(chatID) {
		admins, err := cache.GetAdmins(c, chatID, false)
		if err != nil {
			c.Logger.Warn("getAdmins error", "error", err)
			return false
		}

		senderID := m.SenderID()
		admin := slices.ContainsFunc(admins, func(a *td.ChatMember) bool {
			return SenderID(a.MemberId) == senderID
		})
		if !admin && !db.Instance.IsAuthUser(chatID, senderID) {
			_, _ = m.ReplyText(c, "🛡 only admins can /play in this group rn", nil)
			return false
		}
	}

	return true
}
