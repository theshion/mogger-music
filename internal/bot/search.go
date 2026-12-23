/*
 * Mogger Music - /search, /history, /top and /lyrics
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package bot

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/downloader"
	"ashokshau/tgmusic/internal/lyrics"
	"ashokshau/tgmusic/internal/thumb"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	td "github.com/AshokShau/gotdbot"
)

// ---------------------------------------------------------------- pick from a list

// picks remembers the songs behind numbered buttons for a while.
var picks = cache.NewCache[[]utils.GetUrlTrack](30 * time.Minute)

func rememberPicks(tracks []utils.GetUrlTrack) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	token := hex.EncodeToString(b)
	picks.Set(token, tracks)
	return token
}

// searchHandler is /search: five results, tap a number to play it.
func searchHandler(c *td.Client, m *td.Message) error {
	if !playMode(c, m) {
		return td.EndGroups
	}
	query := Args(m)
	if query == "" {
		_, _ = m.ReplyText(c, "<code>/search song name</code> · I show the best matches, you pick", replyOpts)
		return nil
	}
	reply, err := m.ReplyText(c, ui.Searching(false), replyOpts)
	if err != nil {
		return nil
	}
	found, err := downloader.NewDlWrapper(query).Search()
	if err != nil {
		c.Logger.Warn("search failed", "error", err)
		_, _ = reply.EditText(c, "Search isn't working rn, try again in a bit", nil)
		return nil
	}
	var tracks []utils.GetUrlTrack
	for _, t := range found.Results {
		if t.Duration <= config.SongDurationLimit && len(tracks) < 5 {
			tracks = append(tracks, t)
		}
	}
	if len(tracks) == 0 {
		_, _ = reply.EditText(c, "<b>No results</b> · Try different words or add the artist", &td.EditMessageTextOpts{ParseMode: "HTML"})
		return nil
	}
	_, err = reply.EditText(c, ui.PickList("Results for "+ui.Short(query, 40), tracks), &td.EditMessageTextOpts{
		ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: utils.PickButtons(rememberPicks(tracks), len(tracks)),
	})
	return err
}

// historyHandler is /history: the last songs of the group, tap a number to play again.
func historyHandler(c *td.Client, m *td.Message) error {
	if !groupOnly(c, m) {
		return td.EndGroups
	}
	plays, err := db.Instance.RecentPlays(m.ChatId, 10)
	if err != nil {
		c.Logger.Warn("history failed", "error", err)
		_, _ = m.ReplyText(c, "Couldn't load the history rn", nil)
		return nil
	}
	var tracks []utils.GetUrlTrack
	for _, p := range plays {
		if p.Platform == utils.Telegram { // the file can't be found again by its link
			continue
		}
		tracks = append(tracks, utils.GetUrlTrack{Title: p.Name, Id: p.TrackID, Url: p.URL, Thumbnail: p.Cover,
			Duration: p.Duration, Channel: p.Artist, Platform: p.Platform})
	}
	if len(tracks) == 0 {
		_, _ = m.ReplyText(c, "Nothing played here yet · /play the first one", nil)
		return nil
	}
	_, err = m.ReplyText(c, ui.PickList("Played here lately", tracks), &td.SendMessageOpts{
		ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: utils.PickButtons(rememberPicks(tracks), len(tracks)),
	})
	return err
}

// pickCallbackHandler plays the song behind a number (pick_<token>_<index>).
func pickCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	if !playModeCB(c, cb) {
		return td.EndGroups
	}
	parts := strings.Split(cb.DataString(), "_")
	if len(parts) != 3 {
		return nil
	}
	tracks, ok := picks.Get(parts[1])
	i, err := strconv.Atoi(parts[2])
	if !ok || err != nil || i < 0 || i >= len(tracks) {
		_ = cb.Answer(c, "This list is too old, search again", &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}
	song, chatID := tracks[i], cb.ChatId
	if cache.ChatCache.GetTrackIfExists(chatID, song.Id) != nil {
		_ = cb.Answer(c, "That one's already playing or queued", nil)
		return nil
	}
	if cache.ChatCache.GetQueueLength(chatID) > maxQueue {
		_ = cb.Answer(c, "The queue is full", nil)
		return nil
	}
	who := requester{id: cb.SenderUserId, name: "Someone"}
	if user, err := c.GetUser(cb.SenderUserId); err == nil {
		who.name = user.FirstName
	}
	_ = cb.Answer(c, "+ "+ui.Short(utils.CleanTitle(song.Title), 60), nil)
	// The list stays, so several people can pick from it.
	updater, err := c.SendMessage(chatID, ui.Downloading(song.Title), &td.SendMessageOpts{ParseMode: "HTML"})
	if err != nil {
		return nil
	}
	return handleSingleTrack(c, who, updater, song, chatID, false, false)
}

// ---------------------------------------------------------------- chart

var periods = map[string]struct {
	name string
	back time.Duration
}{
	"day":   {"The last 24 hours", 24 * time.Hour},
	"week":  {"This week", 7 * 24 * time.Hour},
	"month": {"This month", 30 * 24 * time.Hour},
}

// topHandler is /top [day|week|month].
func topHandler(c *td.Client, m *td.Message) error {
	if !groupOnly(c, m) {
		return td.EndGroups
	}
	period := strings.ToLower(Args(m))
	if period == "today" {
		period = "day"
	}
	if _, ok := periods[period]; !ok {
		period = "week"
	}
	path, err := chart(c, m.ChatId, period)
	if err != nil {
		_, _ = m.ReplyText(c, err.Error(), nil)
		return nil
	}
	defer func() { _ = os.Remove(path) }()
	_, err = c.SendPhoto(m.ChatId, &td.InputFileLocal{Path: path}, &td.SendPhotoOpts{ReplyMarkup: utils.ChartButtons(period)})
	return err
}

func topCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	period := strings.TrimPrefix(cb.DataString(), "top_")
	if _, ok := periods[period]; !ok || cb.IsPrivate() {
		return nil
	}
	path, err := chart(c, cb.ChatId, period)
	if err != nil {
		_ = cb.Answer(c, err.Error(), nil)
		return nil
	}
	defer func() { _ = os.Remove(path) }()
	_ = cb.Answer(c, periods[period].name, nil)
	_, err = c.EditMessageMedia(cb.ChatId, &td.InputMessagePhoto{
		Photo: &td.InputPhoto{Photo: &td.InputFileLocal{Path: path}, Width: thumb.ChartW, Height: thumb.ChartH},
	}, cb.MessageId, &td.EditMessageMediaOpts{ReplyMarkup: utils.ChartButtons(period)})
	return err
}

// chart renders the poster; its errors are ready to show in the group.
func chart(c *td.Client, chatID int64, period string) (string, error) {
	p := periods[period]
	top, err := db.Instance.TopPlays(chatID, time.Now().Add(-p.back), 5, 3)
	if err != nil {
		c.Logger.Warn("chart failed", "error", err)
		return "", errors.New("Couldn't load the chart rn, try again")
	}
	if top.Plays == 0 {
		return "", fmt.Errorf("No songs in %s yet · /play something", strings.ToLower(p.name))
	}
	data := thumb.Chart{Period: p.name, Plays: top.Plays, Minutes: int(top.Seconds / 60)}
	if chat, err := c.GetChat(chatID); err == nil {
		data.Group = chat.Title
	}
	for _, s := range top.Songs {
		data.Songs = append(data.Songs, thumb.ChartRow{Name: s.Name, Sub: s.Artist, Plays: s.Plays, Cover: s.Cover})
	}
	for _, u := range top.Users {
		data.Listeners = append(data.Listeners, thumb.ChartRow{Name: u.Name, Plays: u.Plays})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	path, err := thumb.GenerateChart(ctx, data, filepath.Join(config.DownloadsDir, "cards"))
	if err != nil {
		c.Logger.Warn("chart failed", "error", err)
		return "", errors.New("couldn't draw the chart rn, try again")
	}
	return path, nil
}

// ---------------------------------------------------------------- lyrics

type lyricsResult struct {
	l   *lyrics.Lyrics
	err error
}

var lyricsCache = cache.NewCache[lyricsResult](3 * time.Hour)

func findLyrics(key, title, artist string, seconds int32) (*lyrics.Lyrics, error) {
	if hit, ok := lyricsCache.Get(key); ok {
		return hit.l, hit.err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	l, err := lyrics.Find(ctx, title, artist, seconds)
	if err == nil || errors.Is(err, lyrics.ErrNotFound) {
		lyricsCache.Set(key, lyricsResult{l, err})
	}
	return l, err
}

func lyricsOf(t *utils.PlayerCache) (*lyrics.Lyrics, error) {
	return findLyrics("t:"+t.TrackID, ui.TrackName(t), strings.TrimSuffix(t.Channel, " - Topic"), t.Duration)
}

// lyricsPopup shows the lines being sung right now to the person who tapped.
func lyricsPopup(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	alert := &td.CallbackAnswerOpts{ShowAlert: true}
	track := cache.ChatCache.GetPlayingTrack(cb.ChatId)
	if track == nil {
		_ = cb.Answer(c, ui.NoPlayback, nil)
		return nil
	}
	l, err := lyricsOf(track)
	switch {
	case errors.Is(err, lyrics.ErrNotFound):
		_ = cb.Answer(c, "No lyrics for this one · Try /lyrics song name", alert)
	case err != nil:
		c.Logger.Warn("lyrics failed", "error", err)
		_ = cb.Answer(c, "Couldn't reach the lyrics rn, try again", alert)
	default:
		text := l.Around(float64(ui.Played(cb.ChatId)), 190)
		if text == "" {
			text = "No live lines for this one · /lyrics shows the full text"
		}
		_ = cb.Answer(c, text, alert)
	}
	return nil
}

// lyricsHandler is /lyrics [song]: the full text, for the current song without a name.
func lyricsHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)
	query := Args(m)
	track := cache.ChatCache.GetPlayingTrack(m.ChatId)
	if query == "" && track == nil {
		_, _ = m.ReplyText(c, "<code>/lyrics song name</code> · Or just /lyrics while a song plays", replyOpts)
		return nil
	}
	reply, err := m.ReplyText(c, "♪  <b>Looking for the lyrics</b>…", replyOpts)
	if err != nil {
		return nil
	}
	var l *lyrics.Lyrics
	if query == "" {
		l, err = lyricsOf(track)
	} else {
		l, err = findLyrics("q:"+strings.ToLower(query), query, "", 0)
	}
	if err != nil {
		text := "<b>No lyrics found</b> · Add the artist: <code>/lyrics song artist</code>"
		if !errors.Is(err, lyrics.ErrNotFound) {
			c.Logger.Warn("lyrics failed", "error", err)
			text = "Couldn't reach the lyrics rn, try again in a bit"
		}
		_, _ = reply.EditText(c, text, &td.EditMessageTextOpts{ParseMode: "HTML"})
		return nil
	}
	_, err = reply.EditText(c, ui.LyricsText(l.Title, l.Artist, l.Plain), &td.EditMessageTextOpts{
		ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: utils.CloseMarkup(),
	})
	return err
}
