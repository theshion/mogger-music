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
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"regexp"
	"time"

	"github.com/AshokShau/gotdbot"
)

const reloadCooldown = 2 * time.Minute

var reloadRateLimit = cache.NewCache[time.Time](reloadCooldown)

func reloadAdminCacheHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	if m.IsPrivate() {
		return gotdbot.EndGroups
	}

	now := time.Now()
	reloadKey := fmt.Sprintf("reload:%d", m.ChatId)

	if lastUsed, ok := reloadRateLimit.Get(reloadKey); ok {
		if elapsed := now.Sub(lastUsed); elapsed < reloadCooldown {
			remaining := int32((reloadCooldown - elapsed).Seconds())
			_, _ = m.ReplyText(c, fmt.Sprintf("Chill for %s before reloading again", utils.SecToMin(remaining)), nil)
			return nil
		}
	}

	reloadRateLimit.Set(reloadKey, now)

	reply, err := m.ReplyText(c, "Refreshing the admin list…", nil)
	if err != nil {
		c.Logger.Warn(
			"Failed to send reloading message",
			"chat_id", m.ChatId,
			"error", err,
		)
		return gotdbot.EndGroups
	}

	cache.ClearAdminCache(m.ChatId)
	calls.Calls.ClearChatCache(m.ChatId)

	admins, err := cache.GetAdmins(c, m.ChatId, true)
	if err != nil {
		c.Logger.Warn(
			"Failed to reload administrator cache",
			"chat_id", m.ChatId,
			"error", err,
		)
		_, _ = reply.EditText(c, "Couldn't refresh the admin list", nil)
		return gotdbot.EndGroups
	}

	c.Logger.Info("Reloaded administrator cache", "chat_id", m.ChatId, "count", len(admins))
	_, _ = reply.EditText(c, "✓ Admin list refreshed", nil)
	return gotdbot.EndGroups
}

var (
	telegramLinkRE     = regexp.MustCompile(`(?i)(?:https?://)?(?:www\.)?(?:t\.me|telegram\.me)/(?:\+[A-Za-z0-9_-]+|joinchat/[A-Za-z0-9_-]+|[A-Za-z0-9_]{5,32})`)
	telegramUsernameRE = regexp.MustCompile(`@[A-Za-z0-9_]{4,32}`)
)

func extractInviteLink(input string) string {
	if link := telegramLinkRE.FindString(input); link != "" {
		return link
	}
	if username := telegramUsernameRE.FindString(input); username != "" {
		return username
	}

	return ""
}

func joinHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	if m.IsPrivate() {
		_, _ = m.ReplyText(c, "This only works in groups", nil)
		return gotdbot.EndGroups
	}

	if !adminMode(c, m) && !isDev(c, m) {
		return gotdbot.EndGroups
	}

	link := extractInviteLink(m.Args())
	reply, err := m.ReplyText(c, "Bringing the assistant in…", nil)
	if err != nil {
		c.Logger.Warn("Failed to send join message", "chat_id", m.ChatId, "error", err)
		return gotdbot.EndGroups
	}

	acc, err := calls.Calls.JoinAssistant(c, m.ChatId, link)
	if err != nil {
		_, _ = reply.EditText(c, fmt.Sprintf("The assistant couldn't join:\n\n%s", err.Error()), &gotdbot.EditMessageTextOpts{
			ParseMode: "HTML",
		})
		return gotdbot.EndGroups
	}

	_, _ = reply.EditText(c, fmt.Sprintf("✓ <b>%s</b> (assistant) is in · <code>%d</code>", html.EscapeString(acc.App.Me().FirstName), acc.App.Me().ID), &gotdbot.EditMessageTextOpts{
		ParseMode: "HTML",
	})

	return gotdbot.EndGroups
}

func privacyHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	text := fmt.Sprintf(`<b>Privacy</b> · %s

<blockquote><b>What I keep</b>
IDs of groups and people who use me, so settings and permissions work
Playlists you save
Songs played in a group with the first name and id of whoever asked, for /top and /history. Each entry deletes itself after 60 days</blockquote>

<blockquote><b>What leaves this bot</b>
Song names and links go to the music sites to find them, and to lrclib.net for lyrics. Never your name, id or messages
The bot's owner can switch on a log of played songs, with who asked for them</blockquote>

<blockquote><b>What I don't do</b>
I don't store your chat messages, sell data or show ads</blockquote>

/forgetme takes your name and id out of the play history right away
/deleteplaylist removes a playlist`, html.EscapeString(c.Me().FirstName))

	_, err := m.ReplyText(c, text, &gotdbot.SendMessageOpts{
		ParseMode:             "html",
		DisableWebPagePreview: true,
	})

	return err
}

// forgetMeHandler is /forgetme: the songs stay in the charts, the person does not.
func forgetMeHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	n, err := db.Instance.ForgetUser(m.SenderID())
	if err != nil {
		c.Logger.Warn("forgetme failed", "error", err)
		_, _ = m.ReplyText(c, "Couldn't do that rn, try again in a bit", nil)
		return nil
	}
	_, err = m.ReplyText(c, fmt.Sprintf("✓ Done · Your name is gone from %d songs. New songs you ask for are noted again", n), nil)
	return err
}
