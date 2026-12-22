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
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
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

// welcomeHTML is the private-chat home screen (also used by the help menu's home button).
func welcomeHTML(name, botName string) string {
	return fmt.Sprintf(
		"<img src=\"%s\"/>\n"+
			"<h3>hey %s</h3>\n"+
			"<p><b>%s</b> plays music and video in your group's voice chat.</p>\n"+
			"<details open><summary>what you get</summary>"+
			"<p>♪ a fresh card for every song, with its real waveform</p>"+
			"<p>▸ a live player: seek, loop, lyrics, queue</p>"+
			"<p>◂◂ nine sound effects, speed and volume</p>"+
			"<p>≡ a weekly chart of what your group plays</p>"+
			"</details>\n"+
			"<p><i>youtube, spotify, jiosaavn, apple music, soundcloud &amp; more</i></p>\n"+
			"<p>add me to your group, make me admin, start a voice chat and send <code>/play</code></p>",
		config.StartImg,
		html.EscapeString(name),
		html.EscapeString(botName),
	)
}

func startHandler(c *td.Client, m *td.Message) error {
	chatID := m.ChatId
	go storeChatToDB(chatID)

	deleteCmd(c, m)

	if m.IsPrivate() {
		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{
				Text: welcomeHTML(firstName(c, m), c.Me().FirstName),
			},
		}

		_, err := m.ReplyRichMessage(c, richMessage, &td.SendMessageOpts{
			ReplyMarkup: utils.AddMeMarkup(c.Me().Usernames.EditableUsername),
		})

		return err
	}

	uptime := getFormattedDuration(time.Since(startTime))
	htmlText := fmt.Sprintf(
		"<h3>%s is up</h3>\n"+
			"<p>online for <code>%s</code> · ready when you are</p>\n\n"+
			"<p><code>/play song</code> plays the best match · <code>/search song</code> lets you pick</p>",
		html.EscapeString(c.Me().FirstName),
		uptime,
	)

	richMessage := &td.InputRichMessage{
		Source: &td.RichMessageSourceHtml{
			Text: htmlText,
		},
	}

	_, err := m.ReplyRichMessage(c, richMessage, &td.SendMessageOpts{ReplyMarkup: utils.SupportKeyboard()})
	return err
}
