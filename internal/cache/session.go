/*
 * Mogger Music - what happened in a voice chat session: recap and skip votes
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package cache

import (
	"ashokshau/tgmusic/internal/utils"
	"math/rand"
	"sync"
	"time"
)

// Session is one stretch of music in a voice chat, from the first song to the last.
type Session struct {
	Started time.Time
	Songs   int
	By      map[string]int // requester -> songs

	current *utils.PlayerCache
	stale   time.Time // no new song until then: the session is over
}

type sessions struct {
	mu    sync.Mutex
	chats map[int64]*Session
	votes map[int64]*ballot
}

type ballot struct {
	track  *utils.PlayerCache
	voters map[int64]bool
}

// Sessions tracks every active voice chat.
var Sessions = &sessions{chats: map[int64]*Session{}, votes: map[int64]*ballot{}}

// Note counts a song that started and returns its number in the session (1 = the first),
// or 0 when the same queue entry starts again (loop), which is not a new song.
func (s *sessions) Note(chatID int64, song *utils.PlayerCache) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := s.chats[chatID]
	if session == nil || time.Now().After(session.stale) {
		session = &Session{Started: time.Now(), By: map[string]int{}}
		s.chats[chatID] = session
	}
	// Slow playback at half speed doubles a song; the rest is room for pauses.
	session.stale = time.Now().Add(2*time.Duration(song.Duration)*time.Second + time.Hour)
	if session.current == song {
		return 0
	}
	session.current = song
	session.Songs++
	if song.User != "" && song.User != utils.AutoPlay {
		session.By[song.User]++
	}
	return session.Songs
}

// Take ends the session and returns it, or nil when nothing was played.
func (s *sessions) Take(chatID int64) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := s.chats[chatID]
	delete(s.chats, chatID)
	delete(s.votes, chatID)
	return session
}

// TopRequester is who asked for the most songs; empty when nobody stands out.
func (s *Session) TopRequester() (string, int) {
	name, best, tie := "", 0, false
	for who, n := range s.By {
		switch {
		case n > best:
			name, best, tie = who, n, false
		case n == best:
			tie = true
		}
	}
	if tie || best < 2 {
		return "", 0
	}
	return name, best
}

// VoteSkip adds a vote against the current song and returns how many there are.
// A new song starts a new ballot.
func (s *sessions) VoteSkip(chatID, userID int64, track *utils.PlayerCache) (votes int, added bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.votes[chatID]
	if b == nil || b.track != track {
		b = &ballot{track: track, voters: map[int64]bool{}}
		s.votes[chatID] = b
	}
	added = !b.voters[userID]
	b.voters[userID] = true
	return len(b.voters), added
}

// ---------------------------------------------------------------- queue tools

// Shuffle mixes the waiting tracks (not the current one) and returns how many there are.
func (c *ChatCacher) Shuffle(chatID int64) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok := c.chatCache[chatID]
	if !ok || len(data.Queue) < 3 {
		return max(0, c.waitingLocked(data))
	}
	rest := append([]*utils.PlayerCache(nil), data.Queue[1:]...)
	rand.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	data.Queue = append([]*utils.PlayerCache{data.Queue[0]}, rest...)
	return len(rest)
}

func (c *ChatCacher) waitingLocked(data *VCData) int {
	if data == nil {
		return 0
	}
	return len(data.Queue) - 1
}

// ClearUpcoming removes every waiting track and returns how many there were.
func (c *ChatCacher) ClearUpcoming(chatID int64) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok := c.chatCache[chatID]
	if !ok || len(data.Queue) < 2 {
		return 0
	}
	n := len(data.Queue) - 1
	data.Queue = []*utils.PlayerCache{data.Queue[0]}
	return n
}

// Move puts the waiting track at position from into position to (1 = next song).
func (c *ChatCacher) Move(chatID int64, from, to int) *utils.PlayerCache {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok := c.chatCache[chatID]
	if !ok || from < 1 || to < 1 || from >= len(data.Queue) || to >= len(data.Queue) {
		return nil
	}
	queue := append([]*utils.PlayerCache(nil), data.Queue...)
	track := queue[from]
	queue = append(queue[:from], queue[from+1:]...)
	queue = append(queue[:to], append([]*utils.PlayerCache{track}, queue[to:]...)...)
	data.Queue = queue
	return track
}
