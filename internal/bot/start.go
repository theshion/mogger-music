/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 *  Modified for Mogger Music (new texts).
 */

package bot

import (
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"runtime"
	"time"

	td "github.com/AshokShau/gotdbot"
)

func pingHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	start := time.Now()

	msg, err := m.ReplyText(c, "pinging…", nil)
	if err != nil {
		return err
	}

	latency := time.Since(start).Milliseconds()
	uptime := getFormattedDuration(time.Since(startTime))
	mood := "smooth af"
	switch {
	case latency > 1500:
		mood = "kinda laggy rn"
	case latency > 600:
		mood = "doing okay"
	}

	response := fmt.Sprintf(
		"<b>pong!</b> · %s\n\n"+
			"<blockquote>latency  <code>%d ms</code>\n"+
			"uptime   <code>%s</code>\n"+
			"routines <code>%d</code></blockquote>",
		mood, latency, uptime, runtime.NumGoroutine(),
	)

	_, err = msg.EditText(c, response, &td.EditMessageTextOpts{ParseMode: "HTML"})
	return err
}

// welcomeText is the caption under the /start picture in the bot's own chat.
func welcomeText(name, botName string) string {
	return "<b>hey " + ui.Esc(ui.Short(name, 40)) + "</b>\n" +
		"i'm " + ui.Esc(botName) + ". add me to your group and i play whatever you ask for in the voice chat.\n\n" +
		"<i>youtube · spotify · jiosaavn · apple music · soundcloud</i>"
}

// menuHandler opens the menu: /start the home page, /help the commands.
func menuHandler(page string) func(*td.Client, *td.Message) error {
	return func(c *td.Client, m *td.Message) error {
		go storeChatToDB(m.ChatId)
		deleteCmd(c, m)
		me := c.Me()
		if page == "help_back" && !m.IsPrivate() {
			_, err := m.ReplyText(c, fmt.Sprintf("●  <b>%s is up</b> · <code>%s</code>\n\n<blockquote><code>/play song</code>  the best match\n<code>/search song</code>  you pick</blockquote>",
				ui.Esc(me.FirstName), getFormattedDuration(time.Since(startTime))), &td.SendMessageOpts{ParseMode: "HTML", ReplyMarkup: utils.SupportKeyboard()})
			return err
		}
		return menuScreen(page, firstName(c, m), me.FirstName, me.Usernames.EditableUsername, m.SenderID()).send(c, m.ChatId, m.SenderID())
	}
}
