/*
 * Mogger Music - the live player panel
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Every group has at most one player message. This file remembers which one it is and
 * keeps its buttons (progress bar, loop, sound) true. Only the buttons are edited while
 * a song plays, so Telegram never marks the message as "edited".
 */

package ui

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/thumb"
	"ashokshau/tgmusic/internal/utils"
	"strings"
	"sync"
	"time"

	td "github.com/AshokShau/gotdbot"
)

type panel struct {
	messageID  int64
	mode       string    // play, pause, mute
	soundUntil time.Time // the sound page is open: leave the buttons alone until then
	shown      string    // progress text on screen
	next       time.Time // earliest next automatic edit
	fails      int
	idle       int // ticks without a song
}

var (
	panelMu sync.Mutex
	panels  = map[int64]*panel{}

	// Played returns the position in the current song; set by the calls package.
	Played = func(chatID int64) int32 { return 0 }
)

const soundPageTime = 90 * time.Second

// OpenPanel makes a message the chat's player and removes the previous one.
func OpenPanel(c *td.Client, chatID, messageID int64, mode string) {
	panelMu.Lock()
	old := panels[chatID]
	panels[chatID] = &panel{messageID: messageID, mode: mode, next: time.Now().Add(refreshEvery(len(panels) + 1))}
	panelMu.Unlock()
	if old != nil && old.messageID != messageID {
		_ = c.DeleteMessages(chatID, []int64{old.messageID}, &td.DeleteMessagesOpts{Revoke: true})
	}
}

// ForgetPanel stops updating the chat's player and returns its message id (0 = none).
func ForgetPanel(chatID int64) int64 {
	panelMu.Lock()
	defer panelMu.Unlock()
	p := panels[chatID]
	delete(panels, chatID)
	if p == nil {
		return 0
	}
	return p.messageID
}

// RemovePanel deletes the chat's player message, if there is one.
func RemovePanel(c *td.Client, chatID int64) {
	if id := ForgetPanel(chatID); id != 0 {
		_ = c.DeleteMessages(chatID, []int64{id}, &td.DeleteMessagesOpts{Revoke: true})
	}
}

// PanelMode is the mode on screen: play, pause or mute.
func PanelMode(chatID int64) string {
	panelMu.Lock()
	defer panelMu.Unlock()
	if p := panels[chatID]; p != nil {
		return p.mode
	}
	return "play"
}

// Buttons builds the player buttons for the chat's current state.
func Buttons(chatID int64, mode string) *td.ReplyMarkupInlineKeyboard {
	track := cache.ChatCache.GetPlayingTrack(chatID)
	if track == nil {
		return utils.PlayerButtons(utils.Player{})
	}
	return utils.PlayerButtons(utils.Player{
		Mode:     mode,
		Looping:  track.Loop > 0,
		Sound:    !fx.Get(chatID).Default(),
		Progress: ProgressText(Played(chatID), track.Duration),
	})
}

// ProgressText is the bar on the panel: 1:12 ▰▰▰▱▱▱▱▱▱▱ 4:28
func ProgressText(played, total int32) string {
	if total <= 0 {
		return "● Live · " + thumb.FormatDuration(played)
	}
	played = min(max(played, 0), total)
	return thumb.FormatDuration(played) + "  " + Bar(played, total, 10) + "  " + thumb.FormatDuration(total)
}

// TimePopup answers a tap on the progress bar: where the song is and what comes after.
func TimePopup(chatID int64) string {
	queue := cache.ChatCache.GetQueue(chatID)
	if len(queue) == 0 {
		return NoPlayback
	}
	t, played := queue[0], Played(chatID)
	lines := []string{Short(TrackName(t), 60)}
	if t.Duration > 0 {
		left := float64(max(t.Duration-played, 0)) / fx.Get(chatID).Tempo()
		lines = append(lines, thumb.FormatDuration(played)+" of "+thumb.FormatDuration(t.Duration)+" · "+thumb.FormatDuration(int32(left))+" left")
	} else {
		lines = append(lines, "Live · On for "+thumb.FormatDuration(played))
	}
	if label := fx.Get(chatID).Label(); label != "" {
		lines = append(lines, "Sound: "+label)
	}
	if len(queue) > 1 {
		lines = append(lines, "Next: "+Short(TrackName(queue[1]), 50))
	}
	return strings.Join(lines, "\n")
}

// ShowPlayer edits a player message to the given state (caption and buttons).
func ShowPlayer(c *td.Client, chatID, messageID int64, mode, status, by string) {
	track := cache.ChatCache.GetPlayingTrack(chatID)
	if track == nil {
		return
	}
	panelMu.Lock()
	p := panels[chatID]
	var stale int64
	if p == nil { // a player from before a restart: adopt it
		p = &panel{messageID: messageID}
		panels[chatID] = p
	} else if p.messageID != messageID { // an old player: the current one takes over
		stale, messageID = messageID, p.messageID
	}
	p.mode, p.soundUntil, p.shown, p.fails = mode, time.Time{}, "", 0
	p.next = time.Now().Add(refreshEvery(len(panels)))
	panelMu.Unlock()
	if stale != 0 {
		_ = c.DeleteMessages(chatID, []int64{stale}, &td.DeleteMessagesOpts{Revoke: true})
	}
	_ = EditPanel(c, chatID, messageID, NowPlaying(chatID, track, status, by), Buttons(chatID, mode))
}

// ShowSound switches the panel to its sound page.
func ShowSound(c *td.Client, chatID, messageID int64) {
	panelMu.Lock()
	muted := false
	if panels[chatID] == nil { // a player from before a restart: adopt it
		panels[chatID] = &panel{messageID: messageID, mode: "play"}
	}
	if p := panels[chatID]; p != nil {
		muted = p.mode == "mute"
		if p.messageID == messageID {
			p.soundUntil = time.Now().Add(soundPageTime)
			p.shown = ""
		}
	}
	panelMu.Unlock()
	editButtons(c, chatID, messageID, utils.SoundButtons(fx.Get(chatID), muted))
}

// SetPanelMode records a state change made by a command.
func SetPanelMode(chatID int64, mode string) {
	panelMu.Lock()
	defer panelMu.Unlock()
	if p := panels[chatID]; p != nil {
		p.mode = mode
	}
}

// RefreshPanel redraws the chat's player after a change from outside the panel.
func RefreshPanel(c *td.Client, chatID int64) {
	panelMu.Lock()
	p := panels[chatID]
	var id int64
	mode := "play"
	if p != nil {
		id, mode = p.messageID, p.mode
	}
	panelMu.Unlock()
	if id != 0 {
		ShowPlayer(c, chatID, id, mode, statusFor(mode), "")
	}
}

func statusFor(mode string) string {
	switch mode {
	case "pause":
		return Paused
	case "mute":
		return Muted
	}
	return Playing
}

// refreshEvery spaces out edits: groups allow about 20 messages a minute, and all
// chats together share one limit.
func refreshEvery(chats int) time.Duration {
	return max(12*time.Second, time.Duration(chats)*250*time.Millisecond)
}

// TickPanels moves the progress bars. Called every few seconds.
func TickPanels(c *td.Client, now time.Time) {
	type job struct {
		chatID, messageID int64
		mode, text        string
	}
	var due []job
	var orphans []int64
	panelMu.Lock()
	every := refreshEvery(len(panels))
	for chatID, p := range panels {
		// The vc ended or the assistant was removed. Between two songs the queue can be
		// empty for a moment, so wait a few ticks before taking the player down.
		if cache.ChatCache.GetPlayingTrack(chatID) == nil {
			if p.idle++; p.idle >= 4 {
				orphans = append(orphans, chatID)
			}
			continue
		}
		p.idle = 0
		if now.Before(p.next) || now.Before(p.soundUntil) || p.mode == "pause" {
			continue
		}
		due = append(due, job{chatID: chatID, messageID: p.messageID, mode: p.mode, text: p.shown})
		p.next = now.Add(every)
	}
	panelMu.Unlock()

	for _, chatID := range orphans {
		RemovePanel(c, chatID)
	}
	for _, j := range due {
		track := cache.ChatCache.GetPlayingTrack(j.chatID)
		if track == nil {
			continue
		}
		text := ProgressText(Played(j.chatID), track.Duration)
		if text == j.text {
			continue
		}
		_, err := c.EditMessageReplyMarkup(j.chatID, j.messageID, &td.EditMessageReplyMarkupOpts{ReplyMarkup: Buttons(j.chatID, j.mode)})
		noteEdit(j.chatID, j.messageID, text, err)
	}
}

func noteEdit(chatID, messageID int64, text string, err error) {
	panelMu.Lock()
	defer panelMu.Unlock()
	p := panels[chatID]
	if p == nil || p.messageID != messageID {
		return
	}
	if err == nil {
		p.shown, p.fails = text, 0
		return
	}
	msg := strings.ToLower(err.Error())
	p.fails++
	switch {
	case strings.Contains(msg, "not modified"):
		p.shown, p.fails = text, 0
	case strings.Contains(msg, "too many requests") || strings.Contains(msg, "429"):
		p.next = time.Now().Add(time.Minute)
	case p.fails >= 3: // deleted by an admin or by auto-delete
		delete(panels, chatID)
	}
}

func editButtons(c *td.Client, chatID, messageID int64, markup *td.ReplyMarkupInlineKeyboard) {
	_, _ = c.EditMessageReplyMarkup(chatID, messageID, &td.EditMessageReplyMarkupOpts{ReplyMarkup: markup})
}
