/*
 * Mogger Music - things that run while a song plays
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * One ticker serves every chat: it moves the progress bars and downloads the next song
 * ahead of time, so tracks follow each other without a "loading" pause.
 */

package calls

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/downloader"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"errors"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	td "github.com/AshokShau/gotdbot"
)

const (
	liveTick     = 4 * time.Second
	preloadAfter = 8 // seconds into a song before the next one is fetched
)

// startLive runs the ticker for the life of the bot.
func (c *TelegramCalls) startLive(bot *td.Client) {
	ui.Played = c.played
	go func() {
		for now := range time.Tick(liveTick) {
			ui.TickPanels(bot, now)
			for _, chatID := range cache.ChatCache.GetActiveChats() {
				next := cache.ChatCache.GetUpcomingTrack(chatID)
				if next != nil && next.FilePath == "" && c.played(chatID) >= preloadAfter {
					preloads.start(next, func() (string, error) { return downloader.DlCachedTrack(next, bot, nil) })
				}
			}
		}
	}()
}

// played is PlayedTime for display: 0 when it can't be read.
func (c *TelegramCalls) played(chatID int64) int32 {
	if !cache.ChatCache.IsActive(chatID) {
		return 0
	}
	t, err := c.playedTime(chatID)
	if err != nil || t > math.MaxInt32 {
		return 0
	}
	return int32(t)
}

// Started records a song that just began: for "play it again", the session recap and
// the group chart. Call it once per start; loops are recognised and not counted again.
func (c *TelegramCalls) Started(chatID int64, song *utils.PlayerCache) {
	cache.ChatCache.SetLastPlayed(chatID, song)
	number := cache.Sessions.Note(chatID, song)
	if number == 0 || db.Instance == nil {
		return
	}
	if number == 1 && db.Instance.GetAutoplayDefault(chatID) {
		cache.ChatCache.SetAutoplay(chatID, true)
	}
	play := db.Play{
		ChatID: chatID, TrackID: song.TrackID, Name: ui.TrackName(song), Artist: strings.TrimSuffix(song.Channel, " - Topic"),
		URL: song.URL, Cover: song.Thumbnail, Platform: song.Platform, Duration: song.Duration,
		UserID: song.UserID, User: song.User, At: time.Now(),
	}
	if song.User == utils.AutoPlay {
		play.UserID, play.User = 0, ""
	}
	go func() {
		if err := db.Instance.AddPlay(play); err != nil {
			logger.Warn("couldn't save the play", "error", err)
		}
	}()
}

// ---------------------------------------------------------------- preloading

type preload struct {
	done  chan struct{}
	path  string
	err   error
	began time.Time
}

type preloader struct {
	mu   sync.Mutex
	jobs map[*utils.PlayerCache]*preload
}

var preloads = &preloader{jobs: map[*utils.PlayerCache]*preload{}}

// start fetches a queued song in the background, once.
func (p *preloader) start(song *utils.PlayerCache, fetch func() (string, error)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.jobs[song] != nil {
		return
	}
	for s, j := range p.jobs { // songs that were removed from a queue
		if time.Since(j.began) > 2*time.Hour {
			delete(p.jobs, s)
		}
	}
	job := &preload{done: make(chan struct{}), began: time.Now()}
	p.jobs[song] = job
	go func() {
		defer close(job.done)
		job.path, job.err = fetch()
	}()
}

// take waits for a running preload and hands over the file. ok is false when there was
// no preload, it failed, or the file has been cleaned up since.
func (p *preloader) take(song *utils.PlayerCache) (path string, ok bool) {
	p.mu.Lock()
	job := p.jobs[song]
	delete(p.jobs, song)
	p.mu.Unlock()
	if job == nil {
		return "", false
	}
	<-job.done
	if job.err != nil || job.path == "" {
		return "", false
	}
	if !strings.Contains(job.path, "://") {
		if _, err := os.Stat(job.path); err != nil {
			return "", false
		}
	}
	return job.path, true
}

// fetch returns the song's file: the preloaded one, or a fresh download.
func (c *TelegramCalls) fetch(bot *td.Client, song *utils.PlayerCache) error {
	if song.FilePath != "" {
		if strings.Contains(song.FilePath, "://") {
			return nil
		}
		if _, err := os.Stat(song.FilePath); err == nil {
			return nil
		}
		song.FilePath = "" // cleaned up while it waited in the queue
	}
	path, ok := preloads.take(song)
	if !ok {
		var err error
		if path, err = downloader.DlCachedTrack(song, bot, nil); err != nil {
			return err
		}
	}
	if path == "" {
		return errors.New("download returned no file")
	}
	song.FilePath = path
	return nil
}
