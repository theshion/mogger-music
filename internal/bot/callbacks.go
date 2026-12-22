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
	"ashokshau/tgmusic/internal/thumb"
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

	// Looking is free for everyone: the queue, the time and the lyrics change nothing.
	switch data {
	case "play_queue":
		_ = cb.Answer(c, ui.QueuePopup(cache.ChatCache.GetQueue(chatID)), &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	case "play_time":
		_ = cb.Answer(c, ui.TimePopup(chatID), &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	case "play_lyrics":
		return lyricsPopup(c, cb)
	case "play_add_to_list":
		return saveSong(c, cb)
	case "play_again":
		if !playModeCB(c, cb) {
			return td.EndGroups
		}
		return playAgain(c, cb)
	}

	if data == "play_skip" && cache.ChatCache.IsActive(chatID) {
		allowed, note := maySkip(chatID, cb.SenderUserId)
		if !allowed {
			_ = cb.Answer(c, note, &td.CallbackAnswerOpts{ShowAlert: true})
			return td.EndGroups
		}
	} else if !adminModeCB(c, cb) {
		return td.EndGroups
	}

	user, err := c.GetUser(cb.SenderUserId)
	if err != nil {
		user = &td.User{FirstName: "someone", Id: cb.SenderUserId}
	}

	currentTrack := cache.ChatCache.GetPlayingTrack(chatID)
	if currentTrack == nil {
		_ = cb.Answer(c, ui.NoPlayback, nil)
		_ = ui.EditPanel(c, chatID, cb.MessageId, "■  <b>nothing playing</b> · /play to start", utils.EndedButtons())
		return nil
	}

	panel := func(status, mode string) {
		ui.ShowPlayer(c, chatID, cb.MessageId, mode, status, user.FirstName)
	}
	fail := func(what string) {
		_ = cb.Answer(c, "couldn't "+what+" rn, try again", &td.CallbackAnswerOpts{ShowAlert: true})
	}
	seek := func(delta int, replay bool) {
		if currentTrack.Duration <= 0 {
			_ = cb.Answer(c, "it's a live stream, can't rewind that", &td.CallbackAnswerOpts{ShowAlert: true})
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
				_ = cb.Answer(c, "almost over already · ▸▸| skips", nil)
				return
			}
			fail("seek")
			return
		}
		switch {
		case replay:
			_ = cb.Answer(c, "↺ from the top", nil)
		case delta < 0:
			_ = cb.Answer(c, "◂◂ "+thumb.FormatDuration(int32(max(pos, 0))), nil)
		default:
			_ = cb.Answer(c, "▸▸ "+thumb.FormatDuration(int32(pos)), nil)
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
			_ = cb.Answer(c, "↻ loop off", nil)
		} else {
			cache.ChatCache.SetLoopCount(chatID, 10)
			_ = cb.Answer(c, "↻ on repeat (10x) · tap again to stop", nil)
		}
		ui.RefreshPanel(c, chatID)
		return nil

	case data == "play_skip":
		_ = cb.Answer(c, "▸▸| skipped", nil)
		if err := calls.Calls.PlayNext(c, chatID); err != nil {
			c.Logger.Warn("skip failed", "error", err)
		}
		return nil

	case data == "play_stop":
		if err := calls.Calls.Stop(chatID, false); err != nil {
			fail("stop")
			return nil
		}
		_ = cb.Answer(c, "■ session ended", nil)
		if id := ui.ForgetPanel(chatID); id != 0 && id != cb.MessageId {
			_ = c.DeleteMessages(chatID, []int64{id}, &td.DeleteMessagesOpts{Revoke: true})
		}
		return ui.EditPanel(c, chatID, cb.MessageId, ui.Stopped(user.FirstName, cache.Sessions.Take(chatID)), utils.EndedButtons())

	case data == "play_pause":
		if _, err = calls.Calls.Pause(chatID); err != nil {
			fail("pause")
			return nil
		}
		_ = cb.Answer(c, "❚❚ paused", nil)
		panel(ui.Paused, "pause")
		return nil

	case data == "play_resume":
		if _, err := calls.Calls.Resume(chatID); err != nil {
			fail("resume")
			return nil
		}
		_ = cb.Answer(c, "▸ back on", nil)
		panel(ui.Playing, "play")
		return nil

	case data == "play_unmute":
		if _, err := calls.Calls.Unmute(chatID); err != nil {
			fail("unmute")
			return nil
		}
		_ = cb.Answer(c, "unmuted", nil)
		panel(ui.Playing, "play")
		return nil

	case data == "play_mute":
		if _, err := calls.Calls.Mute(chatID); err != nil {
			fail("mute")
			return nil
		}
		_ = cb.Answer(c, "muted", nil)
		panel(ui.Muted, "mute")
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
			_ = cb.Answer(c, "that track left the queue already", nil)
			return nil
		}

		_ = cb.Answer(c, "▸ playing it now", nil)
		if err = calls.Calls.PlayNext(c, chatID); err != nil {
			c.Logger.Warn("play now failed", "error", err)
			return nil
		}

		_ = c.DeleteMessages(chatID, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true})
		return nil
	}

	ui.RefreshPanel(c, chatID)
	return nil
}

// saveSong adds the current song to the tapper's first playlist, making one if needed.
func saveSong(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	answer := func(text string) error {
		_ = cb.Answer(c, text, nil)
		return nil
	}
	track := cache.ChatCache.GetPlayingTrack(cb.ChatId)
	if track == nil {
		return answer(ui.NoPlayback)
	}
	if track.Platform == utils.Telegram {
		return answer("telegram files can't be saved, only songs from links or search")
	}
	playlists, err := db.Instance.GetUserPlaylists(cb.SenderUserId)
	if err != nil {
		return answer("couldn't open your playlists")
	}
	var id, name string
	if len(playlists) == 0 {
		name = "saved from the vc"
		if id, err = db.Instance.CreatePlaylist(name, cb.SenderUserId); err != nil {
			return answer("couldn't make a playlist for you")
		}
	} else {
		id, name = playlists[0].ID, playlists[0].Name
		for _, song := range playlists[0].Songs {
			if song.TrackID == track.TrackID {
				return answer("✓ already in your playlist")
			}
		}
	}
	if err = db.Instance.AddSongToPlaylist(id, db.Song{
		URL: track.URL, Name: track.Name, TrackID: track.TrackID, Duration: track.Duration, Platform: track.Platform,
	}); err != nil {
		return answer("couldn't save that one")
	}
	return answer(fmt.Sprintf("✓ saved to \"%s\" · /myplaylists", ui.Short(name, 40)))
}

// skipVotes is how many members it takes to skip when only admins control the player.
const skipVotes = 3

// maySkip decides whether a member can skip the current song: admins always, and with
// "vote skip" on also whoever asked for the song, or enough votes together.
func maySkip(chatID, userID int64) (bool, string) {
	if db.Instance.GetAdminMode(chatID) == utils.Everyone || db.Instance.IsAdmin(chatID, userID) || db.Instance.IsAuthUser(chatID, userID) {
		return true, ""
	}
	track := cache.ChatCache.GetPlayingTrack(chatID)
	if !db.Instance.GetVoteSkip(chatID) || track == nil {
		return false, "admins only, bestie"
	}
	if track.UserID != 0 && track.UserID == userID {
		return true, ""
	}
	votes, added := cache.Sessions.VoteSkip(chatID, userID, track)
	if votes >= skipVotes {
		return true, ""
	}
	if !added {
		return false, fmt.Sprintf("you voted already · %d of %d", votes, skipVotes)
	}
	return false, fmt.Sprintf("skip vote %d of %d · %d more to skip", votes, skipVotes, skipVotes-votes)
}

// playAgain brings back the last song played in the chat: it starts right away when
// the vc is idle, otherwise it joins the end of the queue.
func playAgain(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	chatID := cb.ChatId
	song, ok := cache.ChatCache.GetLastPlayed(chatID)
	if !ok {
		_ = cb.Answer(c, "nothing to replay yet · /play something", &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}
	if song.FilePath != "" {
		if _, err := os.Stat(song.FilePath); err != nil {
			song.FilePath = "" // cleaned up since: download it again
		}
	}
	if user, err := c.GetUser(cb.SenderUserId); err == nil {
		song.User, song.UserID = user.FirstName, user.Id
	}

	if cache.ChatCache.IsActive(chatID) {
		pos := cache.ChatCache.AddSong(chatID, song)
		_ = cb.Answer(c, fmt.Sprintf("+ queued again · #%d", pos-1), nil)
		return nil
	}

	cache.ChatCache.AddSong(chatID, song)
	_ = cb.Answer(c, "↺ run it back", nil)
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
