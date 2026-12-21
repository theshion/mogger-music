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
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/downloader"
	"ashokshau/tgmusic/internal/utils"
	"context"
	"strings"
	"time"

	td "github.com/AshokShau/gotdbot"
)

func mixHandler(c *td.Client, m *td.Message) error {
	if !playMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if queueLen := cache.ChatCache.GetQueueLength(chatID); queueLen >= 10 {
		_, _ = m.ReplyText(c, "🚦 <b>queue is full</b> (10 tracks max)\nlet a few play out, or /end to clear it", &td.SendMessageOpts{ParseMode: "HTML"})
		return td.EndGroups
	}

	isReply := m.ReplyToMessageID() != 0
	args := Args(m)
	source := m
	if isReply {
		if replied, err := getRepliedMessage(c, m); err == nil {
			source = replied
		}
	}
	url := getUrl(source)
	if isReply && source != m && args == "" && url == "" {
		args = source.Text()
	}

	input := coalesce(url, args)
	targetURL := ""

	if input == "" {
		playing := cache.ChatCache.GetPlayingTrack(chatID)
		if playing == nil {
			_, _ = m.ReplyText(c, "🌀 <b>make a mix</b>\n\n<code>/mix song name</code> · queue songs like it\nor just /mix while something's playing", &td.SendMessageOpts{ParseMode: "HTML"})
			return td.EndGroups
		}
		targetURL = playing.URL
		if playing.Platform == utils.Telegram || playing.Platform == utils.DirectLink {
			targetURL = strings.TrimSpace(playing.Name + " " + playing.Channel)
		}
	} else {
		targetURL = input
	}

	updater, err := m.ReplyText(c, "🌀 <b>cooking a mix</b>…", &td.SendMessageOpts{ParseMode: "HTML"})
	if err != nil {
		c.Logger.Warn("failed to send message", "error", err)
		return td.EndGroups
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	limit := int(config.AutoPlayLimit)
	tracks, err := downloader.GetRecommendations(ctx, targetURL, limit)
	if err != nil {
		_, err = updater.EditText(c, "😵 couldn't make a mix rn, try later", nil)
		return err
	}

	if len(tracks) == 0 {
		_, err = updater.EditText(c, "😕 found nothing to mix with that", nil)
		return err
	}

	var filtered []utils.GetUrlTrack
	for _, track := range tracks {
		if _track := cache.ChatCache.GetTrackIfExists(chatID, track.Id); _track == nil {
			filtered = append(filtered, track)
		}
	}

	if len(filtered) == 0 {
		_, err = updater.EditText(c, "🔁 every song in that mix is already queued", nil)
		return err
	}

	return handleMultipleTracks(c, m, updater, filtered, chatID, false, false)
}
