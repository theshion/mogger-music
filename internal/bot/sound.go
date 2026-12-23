/*
 * Mogger Music - /fx, /speed, /volume and the sound page of the player
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package bot

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/calls"
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	td "github.com/AshokShau/gotdbot"
)

// Every sound change restarts the stream at the same position, so taps are spaced out.
var (
	soundMu   sync.Mutex
	lastSound = map[int64]time.Time{}
)

func soundTooSoon(chatID int64) bool {
	soundMu.Lock()
	defer soundMu.Unlock()
	if time.Since(lastSound[chatID]) < 1500*time.Millisecond {
		return true
	}
	lastSound[chatID] = time.Now()
	return false
}

// fxCallbackHandler serves the sound page (fx_...).
func fxCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	if !adminModeCB(c, cb) {
		return td.EndGroups
	}
	chatID, data := cb.ChatId, cb.DataString()
	if cache.ChatCache.GetPlayingTrack(chatID) == nil {
		_ = cb.Answer(c, ui.NoPlayback, nil)
		return nil
	}
	by := "Someone"
	if user, err := c.GetUser(cb.SenderUserId); err == nil {
		by = user.FirstName
	}

	switch data {
	case "fx_open":
		_ = cb.Answer(c, "", nil)
		ui.ShowSound(c, chatID, cb.MessageId)
		return nil
	case "fx_back":
		_ = cb.Answer(c, "", nil)
		ui.RefreshPanel(c, chatID)
		return nil
	case "fx_mute":
		if _, err := calls.Calls.Mute(chatID); err != nil {
			_ = cb.Answer(c, "Couldn't mute rn, try again", nil)
			return nil
		}
		_ = cb.Answer(c, "Muted", nil)
		ui.ShowPlayer(c, chatID, cb.MessageId, "mute", ui.Muted, by)
		return nil
	case "fx_unmute":
		if _, err := calls.Calls.Unmute(chatID); err != nil {
			_ = cb.Answer(c, "Couldn't unmute rn, try again", nil)
			return nil
		}
		_ = cb.Answer(c, "Unmuted", nil)
		ui.ShowPlayer(c, chatID, cb.MessageId, "play", ui.Playing, by)
		return nil
	}

	now := fx.Get(chatID)
	next, note := soundStep(now, data)
	if next == now {
		_ = cb.Answer(c, note, nil)
		return nil
	}
	if soundTooSoon(chatID) {
		_ = cb.Answer(c, "One sec, still changing the last one", nil)
		return nil
	}
	_ = cb.Answer(c, note, nil)
	if err := calls.Calls.SetSound(c, chatID, next); err != nil {
		c.Logger.Warn("sound change failed", "error", err)
	}
	ui.SetPanelMode(chatID, "play") // a restarted stream is playing and unmuted
	ui.ShowSound(c, chatID, cb.MessageId)
	return nil
}

// soundStep applies one button of the sound page.
func soundStep(s fx.Settings, data string) (fx.Settings, string) {
	speed, volume := s.SpeedValue(), s.VolumeValue()
	switch data {
	case "fx_reset":
		return fx.Settings{}, "↺ Back to the original"
	case "fx_speed_-":
		speed = max(speed-0.1, fx.MinSpeed)
	case "fx_speed_+":
		speed = min(speed+0.1, fx.MaxSpeed)
	case "fx_speed_0":
		speed = 1
	case "fx_vol_-":
		volume = max(volume-20, fx.MinVolume)
	case "fx_vol_+":
		volume = min(volume/10*10+20, fx.MaxVolume)
	case "fx_vol_0":
		volume = 100
	default:
		p, ok := fx.Find(strings.TrimPrefix(data, "fx_set_"))
		if !ok {
			return s, "Old button, send /np for a new player"
		}
		if s.Preset == p.Key {
			s.Preset = ""
			return s, p.Name + " off"
		}
		s.Preset = p.Key
		return s, p.Name + " · " + p.About
	}
	s = withDials(s, speed, volume)
	if strings.HasPrefix(data, "fx_speed") {
		return s, "Speed " + fx.SpeedText(speed)
	}
	return s, fmt.Sprintf("Volume %d%%", volume)
}

// withDials stores the dials, with the defaults as zero so Settings compare cleanly.
func withDials(s fx.Settings, speed float64, volume int) fx.Settings {
	s.Speed, s.Volume = float64(int(speed*100+0.5))/100, volume
	if s.Speed == 1 {
		s.Speed = 0
	}
	if s.Volume == 100 {
		s.Volume = 0
	}
	return s
}

func soundPlaying(c *td.Client, m *td.Message) bool {
	if !adminMode(c, m) {
		return false
	}
	if cache.ChatCache.GetPlayingTrack(m.ChatId) == nil {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return false
	}
	return true
}

func applySound(c *td.Client, m *td.Message, s fx.Settings, note string) error {
	if s != fx.Get(m.ChatId) {
		if err := calls.Calls.SetSound(c, m.ChatId, s); err != nil {
			c.Logger.Warn("sound change failed", "error", err)
			_, _ = m.ReplyText(c, "Couldn't change the sound rn, try again", nil)
			return nil
		}
		ui.SetPanelMode(m.ChatId, "play")
		ui.RefreshPanel(c, m.ChatId)
	}
	_, err := m.ReplyText(c, "♪  "+note+" · by "+ui.Esc(firstName(c, m)), replyOpts)
	return err
}

// fxHandler is /fx [effect]: a list without an argument, otherwise turns it on or off.
func fxHandler(c *td.Client, m *td.Message) error {
	if !soundPlaying(c, m) {
		return td.EndGroups
	}
	now, args := fx.Get(m.ChatId), strings.ToLower(Args(m))
	if args == "off" || args == "reset" || args == "none" {
		return applySound(c, m, fx.Settings{}, "<b>Original sound</b>")
	}
	p, ok := fx.Find(args)
	if !ok {
		var b strings.Builder
		b.WriteString("♪  <b>Sound effects</b>\n\n<blockquote>")
		for i, p := range fx.Presets {
			if i > 0 {
				b.WriteString("\n")
			}
			mark := ""
			if p.Key == now.Preset {
				mark = "✓ "
			}
			fmt.Fprintf(&b, "%s<code>/fx %s</code> · %s", mark, p.Key, p.About)
		}
		b.WriteString("</blockquote>\n<code>/fx off</code> · Back to the original\n<i>Or tap ♪ Sound on the player</i>")
		_, err := m.ReplyText(c, b.String(), replyOpts)
		return err
	}
	next := now
	next.Preset = p.Key
	return applySound(c, m, next, "<b>"+p.Name+"</b> on · "+p.About)
}

// speedHandler is /speed 1.25.
func speedHandler(c *td.Client, m *td.Message) error {
	if !soundPlaying(c, m) {
		return td.EndGroups
	}
	now := fx.Get(m.ChatId)
	v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(Args(m)), "x"), 64)
	if err != nil || !(v >= fx.MinSpeed && v <= fx.MaxSpeed) {
		_, _ = m.ReplyText(c, fmt.Sprintf("♪  <b>Speed is %s</b>\n<code>/speed 1.25</code> · Anything from %s to %s, the pitch stays the same",
			fx.SpeedText(now.SpeedValue()), fx.SpeedText(fx.MinSpeed), fx.SpeedText(fx.MaxSpeed)), replyOpts)
		return nil
	}
	return applySound(c, m, withDials(now, v, now.VolumeValue()), "<b>Speed "+fx.SpeedText(v)+"</b>")
}

// volumeHandler is /volume 80.
func volumeHandler(c *td.Client, m *td.Message) error {
	if !soundPlaying(c, m) {
		return td.EndGroups
	}
	now := fx.Get(m.ChatId)
	v, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(Args(m)), "%"))
	if err != nil || v < fx.MinVolume || v > fx.MaxVolume {
		_, _ = m.ReplyText(c, fmt.Sprintf("♪  <b>Volume is %d%%</b>\n<code>/volume 80</code> · Anything from %d to %d",
			now.VolumeValue(), fx.MinVolume, fx.MaxVolume), replyOpts)
		return nil
	}
	return applySound(c, m, withDials(now, now.SpeedValue(), v), fmt.Sprintf("<b>Volume %d%%</b>", v))
}

// nowHandler is /np: brings the player to the bottom of the chat again.
func nowHandler(c *td.Client, m *td.Message) error {
	if !groupOnly(c, m) {
		return td.EndGroups
	}
	chatID := m.ChatId
	track := cache.ChatCache.GetPlayingTrack(chatID)
	if track == nil {
		_, _ = m.ReplyText(c, ui.NoPlayback, &td.SendMessageOpts{ReplyMarkup: utils.EndedButtons()})
		return nil
	}
	return ui.Repost(c, chatID, track)
}

// groupOnly lets every member use a command that only shows something.
func groupOnly(c *td.Client, m *td.Message) bool {
	if m.IsPrivate() {
		_, _ = m.ReplyText(c, "This works in groups, where the music is", nil)
		return false
	}
	deleteCmd(c, m)
	return true
}
