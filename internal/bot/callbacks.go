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
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func playCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()
	chatID := cb.ChatId

	// Anyone may peek at the queue; it changes nothing.
	if data == "play_queue" {
		_ = cb.Answer(c, ui.QueuePopup(cache.ChatCache.GetQueue(chatID)), &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}

	if !adminModeCB(c, cb) {
		return td.EndGroups
	}

	user, err := c.GetUser(cb.SenderUserId)
	if err != nil {
		user = &td.User{FirstName: "someone", Id: cb.SenderUserId}
	}
	idle := func() {
		_ = cb.Answer(c, ui.NoPlayback, nil)
		_ = ui.EditPanel(c, chatID, cb.MessageId, "💤 <b>nothing playing</b> · /play to start the vibe", utils.ControlButtons(""))
	}

	if !cache.ChatCache.IsActive(chatID) {
		idle()
		return nil
	}

	currentTrack := cache.ChatCache.GetPlayingTrack(chatID)
	if currentTrack == nil {
		idle()
		return nil
	}

	panel := func(status, mode string) {
		_ = ui.EditPanel(c, chatID, cb.MessageId, ui.NowPlaying(currentTrack, status, user.FirstName), utils.ControlButtons(mode))
	}
	fail := func(what string) {
		_ = cb.Answer(c, "😵 couldn't "+what+" rn, try again", &td.CallbackAnswerOpts{ShowAlert: true})
	}

	switch {
	case strings.Contains(data, "play_skip"):
		if err := calls.Calls.PlayNext(c, chatID); err != nil {
			fail("skip")
			return nil
		}
		_ = cb.Answer(c, "⏭ skipped", nil)
		_ = c.DeleteMessages(chatID, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true})
		return nil

	case strings.Contains(data, "play_stop"):
		if err := calls.Calls.Stop(chatID, false); err != nil {
			fail("stop")
			return nil
		}
		_ = cb.Answer(c, "⏹ session ended", nil)
		return ui.EditPanel(c, chatID, cb.MessageId, ui.Stopped(user.FirstName), utils.ControlButtons(""))

	case strings.Contains(data, "play_pause"):
		if _, err = calls.Calls.Pause(chatID); err != nil {
			fail("pause")
			return nil
		}
		_ = cb.Answer(c, "⏸ paused", nil)
		panel(ui.Paused, "pause")
		return nil

	case strings.Contains(data, "play_resume"):
		if _, err := calls.Calls.Resume(chatID); err != nil {
			fail("resume")
			return nil
		}
		_ = cb.Answer(c, "▶️ back on", nil)
		panel(ui.Resumed, "resume")
		return nil

	case strings.Contains(data, "play_unmute"):
		if _, err := calls.Calls.Unmute(chatID); err != nil {
			fail("unmute")
			return nil
		}
		_ = cb.Answer(c, "🔊 unmuted", nil)
		panel(ui.Unmuted, "unmute")
		return nil

	case strings.Contains(data, "play_mute"):
		if _, err := calls.Calls.Mute(chatID); err != nil {
			fail("mute")
			return nil
		}
		_ = cb.Answer(c, "🔇 muted", nil)
		panel(ui.Muted, "mute")
		return nil

	case strings.Contains(data, "play_add_to_list"):
		playlists, err := db.Instance.GetUserPlaylists(cb.SenderUserId)
		if err != nil {
			_ = cb.Answer(c, "😵 couldn't open your playlists", nil)
			return nil
		}

		var playlistID string
		if len(playlists) == 0 {
			playlistID, err = db.Instance.CreatePlaylist("saved from the vc 💾", cb.SenderUserId)
			if err != nil {
				_ = cb.Answer(c, "😵 couldn't make a playlist for you", nil)
				return nil
			}
		} else {
			playlistID = playlists[0].ID
		}

		song := db.Song{
			URL:      currentTrack.URL,
			Name:     currentTrack.Name,
			TrackID:  currentTrack.TrackID,
			Duration: currentTrack.Duration,
			Platform: currentTrack.Platform,
		}

		err = db.Instance.AddSongToPlaylist(playlistID, song)
		if err != nil {
			_ = cb.Answer(c, "😵 couldn't save that one", nil)
			return nil
		}

		playlist, err := db.Instance.GetPlaylist(playlistID)
		if err != nil {
			_ = cb.Answer(c, "📂 playlist not found", nil)
			return nil
		}

		_ = cb.Answer(c, fmt.Sprintf("💾 saved to \"%s\" · /myplaylists", ui.Short(playlist.Name, 40)), nil)
		return nil

	case strings.HasPrefix(data, "play_now_"):
		trackID := strings.TrimPrefix(data, "play_now_")
		if strings.HasPrefix(data, "play_now_hash_") {
			trackID = ""
			for _, track := range cache.ChatCache.GetQueue(chatID) {
				if track != nil && utils.PlayNowCallbackData(track.TrackID) == data {
					trackID = track.TrackID
					break
				}
			}
		}
		if ok := cache.ChatCache.MoveTrackToFront(chatID, trackID); !ok {
			_ = cb.Answer(c, "🤷 that track left the queue already", nil)
			return nil
		}

		_ = cb.Answer(c, "▶️ playing it now", nil)
		if err = calls.Calls.PlayNext(c, chatID); err != nil {
			_ = cb.Answer(c, "😵 couldn't play that one", nil)
			return nil
		}

		_ = c.DeleteMessages(chatID, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true})
		return nil
	}

	panel(ui.Playing, "play")
	return nil
}

func vcPlayHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()

	if strings.Contains(data, "vcplay_close") {
		_ = cb.Answer(c, "✕ closed", nil)
		_ = c.DeleteMessages(cb.ChatId, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true})
		return nil
	}

	c.Logger.Info("Received vcplay callback", "data", data)
	return nil
}
