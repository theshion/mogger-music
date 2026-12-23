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
	"sort"
	"strconv"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func removeHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}

	queue := cache.ChatCache.GetQueue(chatID)
	if len(queue) == 0 {
		_, _ = m.ReplyText(c, "Queue's empty", nil)
		return nil
	}

	args := Args(m)
	if args == "" {
		_, _ = m.ReplyText(c, "<b>Remove from queue</b>\n\n<code>/remove 2</code> · Track #2\n<code>/remove 2-5</code> · Tracks 2 to 5\n<code>/remove 1,3</code> · Tracks 1 and 3\n<i>Numbers are from /queue</i>", replyOpts)
		return nil
	}

	var tracksToRemove []int
	for part := range strings.SplitSeq(args, ",") {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				continue
			}
			start, err1 := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err1 == nil && err2 == nil {
				if start > end {
					start, end = end, start
				}

				if start < 1 {
					start = 1
				}
				if end >= len(queue) {
					end = len(queue)
				}
				for i := start; i <= end; i++ {
					tracksToRemove = append(tracksToRemove, i)
				}
			}
		} else {
			if val, err := strconv.Atoi(part); err == nil {
				tracksToRemove = append(tracksToRemove, val)
			}
		}
	}

	if len(tracksToRemove) == 0 {
		_, _ = m.ReplyText(c, "Use numbers from /queue, like <code>/remove 2</code>", replyOpts)
		return nil
	}

	uniqueTracks := make(map[int]bool)
	var sortedTracks []int
	for _, t := range tracksToRemove {
		if t > 0 && t < len(queue) && !uniqueTracks[t] {
			uniqueTracks[t] = true
			sortedTracks = append(sortedTracks, t)
		}
	}

	if len(sortedTracks) == 0 {
		_, _ = m.ReplyText(c, "None of those are in the queue", nil)
		return nil
	}

	sort.Slice(sortedTracks, func(i, j int) bool {
		return sortedTracks[i] > sortedTracks[j]
	})

	for _, t := range sortedTracks {
		cache.ChatCache.RemoveTrack(chatID, t)
	}

	ui.RefreshPanel(c, chatID)

	var err error
	if len(sortedTracks) == 1 {
		_, err = messaging.Reply(c, m, fmt.Sprintf("<b>Removed #%d</b> · by %s", sortedTracks[0], ui.Esc(firstName(c, m))), replyOpts)
	} else {
		_, err = messaging.Reply(c, m, fmt.Sprintf("<b>Removed %d tracks</b> · by %s", len(sortedTracks), ui.Esc(firstName(c, m))), replyOpts)
	}

	return err
}
