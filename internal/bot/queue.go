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
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"strconv"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

const queuePage = 10

// queueHandler is /queue. Anyone in the group may look.
func queueHandler(c *td.Client, m *td.Message) error {
	if !groupOnly(c, m) {
		return td.EndGroups
	}
	if cache.ChatCache.GetPlayingTrack(m.ChatId) == nil {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}
	text, markup := queueView(m.ChatId, 0)
	_, err := messaging.Reply(c, m, text, &td.SendMessageOpts{ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: markup})
	return err
}

// queueView is one page of the queue with its buttons.
func queueView(chatID int64, page int) (string, *td.ReplyMarkupInlineKeyboard) {
	queue := cache.ChatCache.GetQueue(chatID)
	if len(queue) == 0 {
		return "■  <b>nothing playing</b> · /play to start", utils.EndedButtons()
	}
	waiting := len(queue) - 1
	pages := max(1, (waiting+queuePage-1)/queuePage)
	page = min(max(page, 0), pages-1)
	start := page * queuePage
	end := min(start+queuePage, waiting)
	return ui.QueueText(queue, ui.Played(chatID), start, end, waitFor(chatID, len(queue))),
		utils.QueueButtons(page, pages, waiting, cache.ChatCache.GetAutoplay(chatID))
}

// queueCallbackHandler serves the buttons under /queue.
func queueCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	chatID, data := cb.ChatId, cb.DataString()
	page := 0
	note := ""
	if n, ok := strings.CutPrefix(data, "queue_page_"); ok {
		page, _ = strconv.Atoi(n)
	} else {
		if !adminModeCB(c, cb) {
			return td.EndGroups
		}
		switch data {
		case "queue_shuffle":
			if n := cache.ChatCache.Shuffle(chatID); n > 1 {
				note = fmt.Sprintf("⇄ shuffled %d songs", n)
			} else {
				note = "not enough songs to shuffle"
			}
		case "queue_clear":
			note = fmt.Sprintf("cleared %d songs", cache.ChatCache.ClearUpcoming(chatID))
		case "queue_auto":
			if cache.ChatCache.GetPlayingTrack(chatID) == nil {
				note = ui.NoPlayback
				break
			}
			on := !cache.ChatCache.GetAutoplay(chatID)
			cache.ChatCache.SetAutoplay(chatID, on)
			note = "∞ autoplay off"
			if on {
				note = "∞ autoplay on · similar songs when the queue ends"
			}
		}
		ui.RefreshPanel(c, chatID) // its "next" line may have changed
	}
	_ = cb.Answer(c, note, nil)
	text, markup := queueView(chatID, page)
	_, _ = cb.EditMessageText(c, text, &td.EditMessageTextOpts{ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: markup})
	return nil
}

// shuffleHandler is /shuffle.
func shuffleHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}
	n := cache.ChatCache.Shuffle(m.ChatId)
	if n < 2 {
		_, _ = m.ReplyText(c, "not enough songs in the queue to shuffle", nil)
		return nil
	}
	ui.RefreshPanel(c, m.ChatId)
	_, err := messaging.Reply(c, m, fmt.Sprintf("⇄  <b>shuffled %d songs</b> · by %s", n, ui.Esc(firstName(c, m))), replyOpts)
	return err
}

// clearHandler is /clear: empties the queue but lets the current song finish.
func clearHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}
	n := cache.ChatCache.ClearUpcoming(m.ChatId)
	if n == 0 {
		_, _ = m.ReplyText(c, "the queue is empty already", nil)
		return nil
	}
	ui.RefreshPanel(c, m.ChatId)
	_, err := messaging.Reply(c, m, fmt.Sprintf("<b>queue cleared</b> · %d songs gone, this one plays on\n<i>by %s</i>", n, ui.Esc(firstName(c, m))), replyOpts)
	return err
}

// moveHandler is /move 5 1.
func moveHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}
	args := strings.Fields(Args(m))
	from, to := 0, 1
	if len(args) > 0 {
		from, _ = strconv.Atoi(args[0])
	}
	if len(args) > 1 {
		to, _ = strconv.Atoi(args[1])
	}
	if from == 0 {
		_, _ = m.ReplyText(c, "<b>move a song in the queue</b>\n<code>/move 5</code> · #5 plays next\n<code>/move 5 2</code> · #5 becomes #2", replyOpts)
		return nil
	}
	track := cache.ChatCache.Move(m.ChatId, from, to)
	if track == nil {
		_, _ = m.ReplyText(c, "those numbers aren't in the /queue", nil)
		return nil
	}
	ui.RefreshPanel(c, m.ChatId)
	_, err := messaging.Reply(c, m, fmt.Sprintf("<b>%s</b> is now #%d in line", ui.Esc(ui.Short(ui.TrackName(track), 60)), to), replyOpts)
	return err
}

// jumpHandler is /jump 3: play a queued song right now, the others keep their order.
func jumpHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}
	n, _ := strconv.Atoi(strings.TrimSpace(Args(m)))
	if n < 1 {
		_, _ = m.ReplyText(c, "<code>/jump 3</code> · play #3 of the /queue right now", replyOpts)
		return nil
	}
	if cache.ChatCache.Move(m.ChatId, n, 1) == nil {
		_, _ = m.ReplyText(c, "that number isn't in the /queue", nil)
		return nil
	}
	cache.ChatCache.SetLoopCount(m.ChatId, 0)
	return calls.Calls.PlayNext(c, m.ChatId, messaging.SilentCommand(m))
}
