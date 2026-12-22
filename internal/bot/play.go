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
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/downloader"
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/messaging"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"slices"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

// playHandler handles the /play command.
func playHandler(c *td.Client, m *td.Message) error {
	if !playMode(c, m) {
		return td.EndGroups
	}

	return handlePlay(c, m, false, false)
}

// vPlayHandler handles the /vplay command.
func vPlayHandler(c *td.Client, m *td.Message) error {
	if !playMode(c, m) {
		return td.EndGroups
	}

	if !config.EnableVideoPlayback {
		_, _ = m.ReplyText(c, "<b>video mode is off here</b>\nkeeping the vc smooth for the music. use /play for audio", &td.SendMessageOpts{ParseMode: "HTML"})
		return td.EndGroups
	}
	return handlePlay(c, m, true, false)
}

// fPlayHandler handles the /fplay command.
func fPlayHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	return handlePlay(c, m, false, true)
}

// fVPlayHandler handles the /fvplay command.
func fVPlayHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	if !config.EnableVideoPlayback {
		_, _ = m.ReplyText(c, "<b>video mode is off here</b>\nkeeping the vc smooth for the music. use /play for audio", &td.SendMessageOpts{ParseMode: "HTML"})
		return td.EndGroups
	}
	return handlePlay(c, m, true, true)
}

// requester is who asked for a song, and how.
type requester struct {
	id     int64
	name   string
	silent bool
}

func requesterOf(c *td.Client, m *td.Message) requester {
	return requester{id: m.SenderID(), name: firstName(c, m), silent: messaging.SilentCommand(m)}
}

func (r requester) track(song utils.GetUrlTrack, isVideo bool) *utils.PlayerCache {
	return &utils.PlayerCache{
		URL: song.Url, Name: song.Title, User: r.name, UserID: r.id, Silent: r.silent,
		Thumbnail: song.Thumbnail, TrackID: song.Id, Duration: song.Duration, Channel: song.Channel, Views: song.Views,
		IsVideo: isVideo, Platform: song.Platform,
	}
}

// maxQueue is how many songs one group can line up with /play.
const maxQueue = 50

var queueFull = fmt.Sprintf("<b>queue is full</b> · %d songs max\n<i>let a few play out, or /clear the line</i>", maxQueue)

func handlePlay(c *td.Client, m *td.Message, isVideo bool, force bool) error {
	chatID := m.ChatId
	who := requesterOf(c, m)

	if queueLen := cache.ChatCache.GetQueueLength(chatID); queueLen > maxQueue {
		_, _ = m.ReplyText(c, queueFull, &td.SendMessageOpts{ParseMode: "HTML"})
		return td.EndGroups
	}

	isReply := m.ReplyToMessageID() != 0
	args := Args(m)
	rMsg := m
	var err error
	if isReply {
		rMsg, err = getRepliedMessage(c, m)
		if err != nil {
			_, err = m.ReplyText(c, "couldn't read the message you replied to", nil)
			return err
		}
	}
	url := getUrl(rMsg)
	if isReply && args == "" && url == "" {
		args = rMsg.Text()
	}

	input := coalesce(url, args)

	if strings.HasPrefix(input, "tgpl_") {
		playlist, err := db.Instance.GetPlaylist(input)
		if err != nil {
			_, err = m.ReplyText(c, "that playlist doesn't exist (anymore?)", nil)
			return err
		}

		tracks := db.ConvertSongsToTracks(playlist.Songs)
		if len(tracks) == 0 {
			_, err = m.ReplyText(c, "that playlist is empty · add songs with /addtoplaylist", nil)
			return err
		}

		updater, err := m.ReplyText(c, "<b>loading the playlist</b>…", &td.SendMessageOpts{ParseMode: "HTML"})
		if err != nil {
			c.Logger.Warn("failed to send message", "error", err)
			return td.EndGroups
		}

		return handleMultipleTracks(c, who, updater, tracks, chatID, isVideo, force)
	}

	if match := utils.TelegramMessageRegex.FindStringSubmatch(input); match != nil {
		rMsg, err = utils.GetMessage(c, input)
		if err != nil {
			c.Logger.Warn("failed to parse message", "error", err.Error())
			_, err = m.ReplyText(c, "that telegram link doesn't work for me", nil)
			return err
		}
	}

	if isValid := isValidMedia(rMsg); isValid {
		isReply = true
	}

	if url == "" && args == "" && (!isReply || !isValidMedia(rMsg)) {
		if !isVideo && !force && !isReply && !m.IsPrivate() && m.SenderID() > 0 && !cache.ChatCache.IsActive(chatID) {
			if _, adminErr := cache.GetUserAdmin(c, chatID, m.SenderID(), false); adminErr == nil {
				tracks := getProfileTracks(c, m.SenderID())
				if len(tracks) > 0 && !cache.ChatCache.IsActive(chatID) {
					updater, sendErr := m.ReplyText(c, "<b>loading songs from your profile</b>…", &td.SendMessageOpts{ParseMode: "HTML"})
					if sendErr != nil {
						return sendErr
					}
					return handleMultipleTracks(c, who, updater, tracks, chatID, false, false)
				}
			}
		}
		_, _ = m.ReplyText(c, "<b>what are we playing?</b>\n\n<blockquote><code>/play song name</code> · plays the best match\n<code>/search song name</code> · you pick from a list\n<code>/vplay song name</code> · video\nor reply /play to an audio, video or link</blockquote>\n<i>youtube, spotify, jiosaavn, apple music, soundcloud & more</i>", &td.SendMessageOpts{ReplyMarkup: utils.SupportKeyboard(), ParseMode: "HTML"})
		return td.EndGroups
	}

	updater, err := m.ReplyText(c, ui.Searching(isVideo), &td.SendMessageOpts{ParseMode: "HTML"})
	if err != nil {
		c.Logger.Warn("failed to send message", "error", err)
		return td.EndGroups
	}

	if isReply && isValidMedia(rMsg) {
		return handleMedia(c, who, updater, rMsg, chatID, isVideo, force)
	}

	wrapper := downloader.NewDlWrapper(input)
	if url != "" {
		if !wrapper.IsValid() {
			_, _ = updater.EditText(c, "<b>can't play that link</b>\n<i>try youtube, spotify, jiosaavn, apple music or soundcloud</i>", &td.EditMessageTextOpts{ReplyMarkup: utils.SupportKeyboard(), ParseMode: "HTML"})
			return td.EndGroups
		}

		trackInfo, err := wrapper.GetInfo()
		if err != nil {
			_, _ = updater.EditText(c, fmt.Sprintf("couldn't get that track: <code>%s</code>", html.EscapeString(err.Error())), &td.EditMessageTextOpts{ParseMode: "HTML"})
			return td.EndGroups
		}

		if trackInfo.Results == nil || len(trackInfo.Results) == 0 {
			_, _ = updater.EditText(c, "found nothing there", nil)
			return td.EndGroups
		}

		return handleUrl(c, who, updater, trackInfo, chatID, isVideo, force)
	}

	return handleTextSearch(c, who, updater, wrapper, chatID, isVideo, force)
}

// handleMedia handles playing media from a message.
func handleMedia(c *td.Client, who requester, updater *td.Message, dlMsg *td.Message, chatId int64, isVideo bool, force bool) error {
	file, fileName := getFile(dlMsg)
	if file == nil {
		_, err := updater.EditText(c, "no audio or video in that message", nil)
		return err
	}

	if file.Size > config.MaxFileSize {
		_, err := updater.EditText(c, fmt.Sprintf("that file is too big (max %d MB)", config.MaxFileSize/(1024*1024)), nil)
		if err != nil {
			c.Logger.Warn("Edit message failed", "error", err)
		}
		return nil
	}

	fileId := dlMsg.RemoteFileID()
	if _track := cache.ChatCache.GetTrackIfExists(chatId, fileId); _track != nil {
		_, err := updater.EditText(c, "↺ that one's already playing or queued", nil)
		return err
	}

	dur := dlMsg.RemoteDuration()
	var linkURL string
	link, err := dlMsg.GetLink(c)
	if err != nil {
		c.Logger.Warn("Failed to get file link", "error", err)
	} else if link != nil {
		linkURL = link.Link
	}

	saveCache := utils.PlayerCache{
		URL: linkURL, Name: fileName, User: who.name, UserID: who.id, Silent: who.silent, TrackID: fileId,
		Duration: dur, IsVideo: isVideo, Platform: utils.Telegram,
	}
	if audio, ok := dlMsg.Content.(*td.MessageAudio); ok && audio.Audio != nil {
		saveCache.Channel = audio.Audio.Performer
	}

	if queued, err := enqueueTrack(c, updater, chatId, &saveCache, force); queued {
		return err
	}

	filePath, err := downloader.DlCachedTrack(&saveCache, c, dlMsg)
	if err != nil {
		cache.ChatCache.RemoveCurrentSong(chatId)
		_, err = updater.EditText(c, fmt.Sprintf("download failed: <code>%s</code>", html.EscapeString(err.Error())), &td.EditMessageTextOpts{ParseMode: "HTML"})
		return err
	}

	if dur == 0 {
		dur = utils.GetMediaDuration(filePath)
		saveCache.Duration = dur
	}

	saveCache.FilePath = filePath

	if err = calls.Calls.PlayMedia(c, chatId, saveCache.FilePath, saveCache.IsVideo); err != nil {
		cache.ChatCache.RemoveCurrentSong(chatId)
		_, err = updater.EditText(c, err.Error(), &td.EditMessageTextOpts{ParseMode: "HTML", DisableWebPagePreview: true})
		return err
	}

	return sendStartedStreaming(c, updater, &saveCache)
}

// handleTextSearch handles a text search for a song.
func handleTextSearch(c *td.Client, who requester, updater *td.Message, wrapper *downloader.DlWrapper, chatId int64, isVideo bool, force bool) error {
	searchResult, err := wrapper.Search()
	if err != nil {
		_, err = updater.EditText(c, fmt.Sprintf("search failed: <code>%s</code>", html.EscapeString(err.Error())), &td.EditMessageTextOpts{ParseMode: "HTML"})
		return err
	}

	if searchResult.Results == nil || len(searchResult.Results) == 0 {
		_, err = updater.EditText(c, "<b>no results</b> · try different words (or the artist name)", &td.EditMessageTextOpts{ParseMode: "HTML"})
		return err
	}

	song := searchResult.Results[0]
	if _track := cache.ChatCache.GetTrackIfExists(chatId, song.Id); _track != nil {
		_, err := updater.EditText(c, "↺ that one's already playing or queued", nil)
		return err
	}

	return handleSingleTrack(c, who, updater, song, chatId, isVideo, force)
}

// handleUrl handles a URL search for a song.
func handleUrl(c *td.Client, who requester, updater *td.Message, trackInfo *utils.PlatformTracks, chatId int64, isVideo bool, force bool) error {
	if len(trackInfo.Results) == 1 {
		track := trackInfo.Results[0]
		if _track := cache.ChatCache.GetTrackIfExists(chatId, track.Id); _track != nil {
			_, err := updater.EditText(c, "↺ that one's already playing or queued", nil)
			return err
		}
		return handleSingleTrack(c, who, updater, track, chatId, isVideo, force)
	}

	return handleMultipleTracks(c, who, updater, trackInfo.Results, chatId, isVideo, force)
}

// handleSingleTrack handles a single track.
func handleSingleTrack(c *td.Client, who requester, updater *td.Message, song utils.GetUrlTrack, chatId int64, isVideo bool, force bool) error {
	if song.Duration > config.SongDurationLimit {
		_, err := updater.EditText(c, fmt.Sprintf("too long · max is %d min per track", config.SongDurationLimit/60), nil)
		return err
	}

	saveCache := who.track(song, isVideo)
	if queued, err := enqueueTrack(c, updater, chatId, saveCache, force); queued {
		return err
	}

	path, err := downloader.DlCachedTrack(saveCache, c, nil)
	if err != nil {
		cache.ChatCache.RemoveCurrentSong(chatId)
		_, err = updater.EditText(c, fmt.Sprintf("download failed: <code>%s</code>", html.EscapeString(err.Error())), &td.EditMessageTextOpts{ParseMode: "HTML"})
		return err
	}
	saveCache.FilePath = path

	if err := calls.Calls.PlayMedia(c, chatId, saveCache.FilePath, saveCache.IsVideo); err != nil {
		cache.ChatCache.RemoveCurrentSong(chatId)
		_, err = updater.EditText(c, err.Error(), &td.EditMessageTextOpts{ParseMode: "HTML", DisableWebPagePreview: true})
		return err
	}

	if err := sendStartedStreaming(c, updater, saveCache); err != nil {
		c.Logger.Warn("Edit message failed", "error", err)
		return err
	}

	return nil
}

// handleMultipleTracks handles multiple tracks.
func handleMultipleTracks(c *td.Client, who requester, updater *td.Message, tracks []utils.GetUrlTrack, chatId int64, isVideo bool, force bool) error {
	if len(tracks) == 0 {
		_, err := updater.EditText(c, "found nothing there", nil)
		return err
	}

	var tracksToAdd []*utils.PlayerCache
	var skippedTracks []string

	for _, track := range tracks {
		if track.Duration > config.SongDurationLimit {
			skippedTracks = append(skippedTracks, track.Title)
			continue
		}

		tracksToAdd = append(tracksToAdd, who.track(track, isVideo))
	}

	if len(tracksToAdd) == 0 {
		if len(skippedTracks) > 0 {
			_, err := updater.EditText(c, fmt.Sprintf("every track was longer than %d min, skipped them all", config.SongDurationLimit/60), nil)
			return err
		}
		_, err := updater.EditText(c, "no playable tracks in there", nil)
		return err
	}

	var qLenAfter int
	var startLen int

	if force {
		qLenAfter = 0
		for _, t := range slices.Backward(tracksToAdd) {
			qLenAfter = cache.ChatCache.AddSongToFront(chatId, t)
		}
		startLen = qLenAfter - len(tracksToAdd)
		if startLen > 0 {
			_ = calls.Calls.PlayNext(c, chatId)
			_ = c.DeleteMessages(chatId, []int64{updater.Id}, &td.DeleteMessagesOpts{Revoke: true})
			return nil
		}
	} else {
		qLenAfter = cache.ChatCache.AddSongs(chatId, tracksToAdd)
		startLen = qLenAfter - len(tracksToAdd)
	}

	if startLen == 0 {
		return calls.Calls.PlayTrackWithMessage(c, updater, chatId, tracksToAdd[0])
	}

	var sb strings.Builder
	var totalDuration int32
	for i, track := range tracksToAdd {
		totalDuration += track.Duration
		if i < 25 {
			fmt.Fprintf(&sb, "<b>%d.</b> %s · <code>%s</code>\n", startLen+i, ui.Esc(ui.Short(ui.TrackName(track), 45)), ui.Dur(track.Duration))
		}
	}
	if more := len(tracksToAdd) - 25; more > 0 {
		fmt.Fprintf(&sb, "…and %d more\n", more)
	}
	fullMessage := fmt.Sprintf("+  <b>queued %d songs</b> · %s\n\n<blockquote expandable>%s</blockquote>\n<i>asked by %s · %d in line now</i>",
		len(tracksToAdd), ui.About(totalDuration), strings.TrimSpace(sb.String()), ui.Esc(who.name), qLenAfter-1)
	if len(skippedTracks) > 0 {
		fullMessage += fmt.Sprintf("\n<i>left out %d longer than %d min</i>", len(skippedTracks), config.SongDurationLimit/60)
	}

	_, err := messaging.FinishProgress(c, updater, fullMessage, &td.EditMessageTextOpts{
		ParseMode:             "HTML",
		ReplyMarkup:           utils.QueueMarkup(tracksToAdd[0].TrackID),
		DisableWebPagePreview: true,
	}, who.silent)
	ui.RefreshPanel(c, chatId)

	return err
}

// waitFor is how long until the queue entry at position (1 = next) starts, in real
// seconds, or 0 when a live stream makes that unknowable.
func waitFor(chatId int64, position int) int32 {
	queue := cache.ChatCache.GetQueue(chatId)
	if len(queue) == 0 || queue[0] == nil || queue[0].Loop > 0 {
		return 0
	}
	var total int32
	for i, t := range queue {
		if i >= position {
			break
		}
		if t.Duration <= 0 {
			return 0
		}
		total += t.Duration
	}
	left := float64(total - ui.Played(chatId))
	return int32(max(left, 0) / fx.Get(chatId).Tempo())
}

func enqueueTrack(c *td.Client, updater *td.Message, chatId int64, saveCache *utils.PlayerCache, force bool) (bool, error) {
	var qLen int
	if force {
		qLen = cache.ChatCache.AddSongToFront(chatId, saveCache)
	} else {
		qLen = cache.ChatCache.AddSong(chatId, saveCache)
	}

	if qLen > 1 {
		if force {
			_ = calls.Calls.PlayNext(c, chatId)
			_ = c.DeleteMessages(chatId, []int64{updater.Id}, &td.DeleteMessagesOpts{Revoke: true})
			return true, nil
		}
		queueInfo := ui.Queued(saveCache, qLen-1, waitFor(chatId, qLen-1))

		_, err := messaging.FinishProgress(c, updater, queueInfo, &td.EditMessageTextOpts{
			ReplyMarkup:           utils.QueueMarkup(saveCache.TrackID),
			ParseMode:             "HTML",
			DisableWebPagePreview: true,
		}, saveCache.Silent)
		if qLen == 2 { // the player shows what's next
			ui.RefreshPanel(c, chatId)
		}
		return true, err
	}

	return false, nil
}

func sendStartedStreaming(c *td.Client, updater *td.Message, saveCache *utils.PlayerCache) error {
	calls.Calls.Started(updater.ChatId, saveCache)
	return ui.NowPlayingMessage(c, updater, updater.ChatId, saveCache, saveCache.Silent)
}
