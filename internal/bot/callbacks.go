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
	"os"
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

	if data == "play_again" {
		if !playModeCB(c, cb) {
			return td.EndGroups
		}
		return playAgain(c, cb)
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
		looping := cache.ChatCache.GetLoopCount(chatID) > 0
		_ = ui.EditPanel(c, chatID, cb.MessageId, ui.NowPlaying(currentTrack, status, user.FirstName), utils.PlayerButtons(mode, looping))
	}
	fail := func(what string) {
		_ = cb.Answer(c, "😵 couldn't "+what+" rn, try again", &td.CallbackAnswerOpts{ShowAlert: true})
	}
	seek := func(delta int, replay bool) {
		if currentTrack.Duration <= 0 {
			_ = cb.Answer(c, "🔴 it's a live stream, can't rewind that", &td.CallbackAnswerOpts{ShowAlert: true})
			return
		}
		pos := 0
		if !replay {
			played, err := calls.Calls.PlayedTime(chatID)
			if err != nil {
				fail("seek")
				return
			}
			pos = int(played) + delta
		}
		if err := calls.Calls.SeekTo(c, chatID, pos); err != nil {
			if delta > 0 {
				_ = cb.Answer(c, "⏩ almost over already — try ⏭ skip", nil)
				return
			}
			fail("seek")
			return
		}
		switch {
		case replay:
			_ = cb.Answer(c, "🔁 from the top", nil)
		case delta < 0:
			_ = cb.Answer(c, "⏪ "+ui.Dur(int32(max(pos, 0))), nil)
		default:
			_ = cb.Answer(c, "⏩ "+ui.Dur(int32(pos)), nil)
		}
		panel(ui.Playing, "play")
	}

	switch {
	case data == "play_back":
		seek(-10, false)
		return nil

	case data == "play_fwd":
		seek(10, false)
		return nil

	case data == "play_replay":
		seek(0, true)
		return nil

	case data == "play_loop":
		if cache.ChatCache.GetLoopCount(chatID) > 0 {
			cache.ChatCache.SetLoopCount(chatID, 0)
			_ = cb.Answer(c, "🔂 loop off", nil)
		} else {
			cache.ChatCache.SetLoopCount(chatID, 10)
			_ = cb.Answer(c, "🔂 on repeat (10x) · tap again to stop", nil)
		}
		panel(ui.Playing, "play")
		return nil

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
		return ui.EditPanel(c, chatID, cb.MessageId, ui.Stopped(user.FirstName), utils.EndedButtons())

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

// playAgain brings back the last song played in the chat: it starts right away when
// the vc is idle, otherwise it joins the end of the queue.
func playAgain(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	chatID := cb.ChatId
	song, ok := cache.ChatCache.GetLastPlayed(chatID)
	if !ok {
		_ = cb.Answer(c, "🤷 nothing to replay yet · /play something", &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}
	if song.FilePath != "" {
		if _, err := os.Stat(song.FilePath); err != nil {
			song.FilePath = "" // cleaned up since: download it again
		}
	}
	if user, err := c.GetUser(cb.SenderUserId); err == nil {
		song.User = user.FirstName
	}

	if cache.ChatCache.IsActive(chatID) {
		pos := cache.ChatCache.AddSong(chatID, song)
		_ = cb.Answer(c, fmt.Sprintf("➕ queued again · #%d", pos-1), nil)
		return nil
	}

	cache.ChatCache.AddSong(chatID, song)
	_ = cb.Answer(c, "🔁 run it back", nil)
	_ = c.DeleteMessages(chatID, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true})
	reply, err := c.SendMessage(chatID, ui.Downloading(song.Name), &td.SendMessageOpts{ParseMode: "HTML"})
	if err != nil {
		cache.ChatCache.ClearChat(chatID)
		return nil
	}
	if err := calls.Calls.PlayTrackWithMessage(c, reply, chatID, song); err != nil {
		cache.ChatCache.ClearChat(chatID)
	}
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
