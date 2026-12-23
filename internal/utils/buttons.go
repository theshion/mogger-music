/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 *  Modified for Mogger Music (new button design).
 */

package utils

import (
	"ashokshau/tgmusic/internal/fx"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"unicode"

	"github.com/AshokShau/gotdbot"
)

func cb(text, data string, style gotdbot.ButtonStyle) gotdbot.InlineKeyboardButton {
	return gotdbot.InlineKeyboardButton{
		Text: text,
		Type: &gotdbot.InlineKeyboardButtonTypeCallback{
			Data: []byte(data),
		},
		Style: style,
	}
}

func url(text, link string, style gotdbot.ButtonStyle) gotdbot.InlineKeyboardButton {
	return gotdbot.InlineKeyboardButton{
		Text: text,
		Type: &gotdbot.InlineKeyboardButtonTypeUrl{
			Url: link,
		},
		Style: style,
	}
}

// Mogger Music look: capitalised labels, single-colour media glyphs (no emoji),
// Telegram's colored button styles.
var (
	primary = gotdbot.ButtonStylePrimary{}
	success = gotdbot.ButtonStyleSuccess{}
	danger  = gotdbot.ButtonStyleDanger{}
	plain   = gotdbot.ButtonStyleDefault{}
)

var CloseBtn = cb("✕ Close", "vcplay_close", plain) // red is only for things that stop or delete
var HomeBtn = cb("Home", "help_back", plain)
var HelpBtn = cb("Commands", "help_all", primary)
var UserBtn = cb("Play music", "help_user", plain)
var AdminBtn = cb("Controls", "help_admin", plain)
var OwnerBtn = cb("Group settings", "help_owner", plain)
var DevsBtn = cb("Bot owner", "help_devs", plain)
var PlaylistBtn = cb("Playlists", "help_playlist", plain)
var ButtonsBtn = cb("Player", "help_buttons", plain)
var SoundBtn = cb("Sound", "help_sound", plain)
var QueueHelpBtn = cb("Queue + charts", "help_queue", plain)

// Cap makes the first letter a capital: labels, lines and sentences all start with one.
func Cap(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

func rows(r ...[]gotdbot.InlineKeyboardButton) *gotdbot.ReplyMarkupInlineKeyboard {
	out := make([][]gotdbot.InlineKeyboardButton, 0, len(r))
	for _, row := range r {
		if len(row) > 0 {
			out = append(out, row)
		}
	}
	return &gotdbot.ReplyMarkupInlineKeyboard{Rows: out}
}

func SupportKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows([]gotdbot.InlineKeyboardButton{HelpBtn, CloseBtn})
}

// SettingsView is everything the /settings keyboard shows.
type SettingsView struct {
	PlayAdmins    bool // only admins can /play
	ControlAdmins bool // only admins can use the controls
	VoteSkip      bool
	Autoplay      bool
	CardStyle     string
	Silent        bool
	DeleteCmds    bool
	CleanMinutes  int // 0 = keep the bot's messages
}

// SettingsKeyboard is a two-column list: the name on the left, its value on the right.
// Tapping the value changes it, tapping the name explains it.
func SettingsKeyboard(v SettingsView) *gotdbot.ReplyMarkupInlineKeyboard {
	who := func(admins bool) (string, gotdbot.ButtonStyle) {
		if admins {
			return "Admins", primary
		}
		return "Everyone", success
	}
	onOff := func(on bool) (string, gotdbot.ButtonStyle) {
		if on {
			return "✓ On", success
		}
		return "Off", plain
	}
	row := func(name, key, value string, style gotdbot.ButtonStyle) []gotdbot.InlineKeyboardButton {
		return []gotdbot.InlineKeyboardButton{cb(name, "settings_info_"+key, plain), cb(value, "settings_"+key, style)}
	}
	playText, playStyle := who(v.PlayAdmins)
	ctrlText, ctrlStyle := who(v.ControlAdmins)
	voteText, voteStyle := onOff(v.VoteSkip)
	autoText, autoStyle := onOff(v.Autoplay)
	silentText, silentStyle := onOff(v.Silent)
	delText, delStyle := onOff(v.DeleteCmds)
	cleanText, cleanStyle := "Off", gotdbot.ButtonStyle(plain)
	if v.CleanMinutes > 0 {
		cleanText, cleanStyle = fmt.Sprintf("After %d min", v.CleanMinutes), success
	}
	return rows(
		row("Who can /play", "play", playText, playStyle),
		row("Who can control", "admin", ctrlText, ctrlStyle),
		row("Vote skip", "vote", voteText, voteStyle),
		row("Card style", "card", Cap(v.CardStyle), primary),
		row("Autoplay", "autoplay", autoText, autoStyle),
		row("Silent mode", "silent", silentText, silentStyle),
		row("Delete commands", "delete", delText, delStyle),
		row("Delete my posts", "clean", cleanText, cleanStyle),
		[]gotdbot.InlineKeyboardButton{CloseBtn},
	)
}

// HelpMenuKeyboard is the list of help pages. The page for the bot's owner only shows
// up for them.
func HelpMenuKeyboard(dev bool) *gotdbot.ReplyMarkupInlineKeyboard {
	last := []gotdbot.InlineKeyboardButton{OwnerBtn, cb("First setup", "help_setup", plain)}
	var owner []gotdbot.InlineKeyboardButton
	if dev {
		owner = append(owner, DevsBtn)
	}
	return rows(
		[]gotdbot.InlineKeyboardButton{UserBtn, ButtonsBtn},
		[]gotdbot.InlineKeyboardButton{AdminBtn, SoundBtn},
		[]gotdbot.InlineKeyboardButton{QueueHelpBtn, PlaylistBtn},
		last,
		owner,
		[]gotdbot.InlineKeyboardButton{cb("‹ Home", "help_back", primary), CloseBtn},
	)
}

func BackHelpMenuKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows(
		[]gotdbot.InlineKeyboardButton{cb("‹ Commands", "help_all", primary), HomeBtn},
	)
}

// HomeKeyboard goes under the /start picture in the bot's own chat.
func HomeKeyboard(username string) *gotdbot.ReplyMarkupInlineKeyboard {
	return rows(
		[]gotdbot.InlineKeyboardButton{addMe(username)},
		[]gotdbot.InlineKeyboardButton{cb("Commands", "help_all", plain), cb("First setup", "help_setup", plain)},
		[]gotdbot.InlineKeyboardButton{cb("My playlists", "help_mine", plain), cb("Sound", "help_sound", plain)},
	)
}

// SetupKeyboard goes under the setup steps.
func SetupKeyboard(username string) *gotdbot.ReplyMarkupInlineKeyboard {
	return rows([]gotdbot.InlineKeyboardButton{addMe(username)}, BackHelpMenuKeyboard().Rows[0])
}

// Player is the state the panel shows.
type Player struct {
	Mode     string // "play", "pause", "mute", or "" when idle
	Looping  bool
	Sound    bool // an effect, speed or volume change is on
	Progress string
}

// PlayerButtons is the player panel. At most three text buttons share a row, so labels
// are never cut off on a phone:
//
//	1:12 ▰▰▰▱▱▱▱▱▱▱ 4:28
//	↺   ◂◂   ❚❚   ▸▸   ▸▸|      replay · -10s · pause · +10s · skip
//	↻ loop   ≡ queue   ♪ sound
//	lyrics   + save   ■ stop
func PlayerButtons(p Player) *gotdbot.ReplyMarkupInlineKeyboard {
	if p.Mode == "" {
		return rows([]gotdbot.InlineKeyboardButton{CloseBtn})
	}
	pause := cb("❚❚", "play_pause", primary)
	if p.Mode == "pause" {
		pause = cb("▸", "play_resume", success)
	}
	loop := cb("↻ Loop", "play_loop", plain)
	if p.Looping {
		loop = cb("↻ On", "play_loop", success)
	}
	sound := cb("♪ Sound", "fx_open", plain)
	if p.Mode == "mute" {
		sound = cb("Unmute", "play_unmute", success)
	} else if p.Sound {
		sound = cb("♪ Sound", "fx_open", success)
	}
	var progress []gotdbot.InlineKeyboardButton
	if p.Progress != "" {
		progress = append(progress, cb(p.Progress, "play_time", plain))
	}
	return rows(
		progress,
		[]gotdbot.InlineKeyboardButton{
			cb("↺", "play_replay", plain), cb("◂◂", "play_back", plain), pause,
			cb("▸▸", "play_fwd", plain), cb("▸▸|", "play_skip", plain),
		},
		[]gotdbot.InlineKeyboardButton{loop, cb("≡ Queue", "play_queue", plain), sound},
		[]gotdbot.InlineKeyboardButton{cb("Lyrics", "play_lyrics", plain), cb("+ Save", "play_add_to_list", plain), cb("■ Stop", "play_stop", danger)},
	)
}

// SoundButtons is the sound page of the panel: effects, speed, volume.
func SoundButtons(s fx.Settings, muted bool) *gotdbot.ReplyMarkupInlineKeyboard {
	var out [][]gotdbot.InlineKeyboardButton
	var row []gotdbot.InlineKeyboardButton
	for _, p := range fx.Presets {
		text, style := p.Name, gotdbot.ButtonStyle(plain)
		if p.Key == s.Preset {
			text, style = "✓ "+p.Name, success
		}
		row = append(row, cb(text, "fx_set_"+p.Key, style))
		if len(row) == 3 {
			out, row = append(out, row), nil
		}
	}
	out = append(out, row)
	mute := cb("Mute", "fx_mute", plain)
	if muted {
		mute = cb("Unmute", "fx_unmute", success)
	}
	out = append(out,
		[]gotdbot.InlineKeyboardButton{cb("−", "fx_speed_-", plain), cb("Speed "+fx.SpeedText(s.SpeedValue()), "fx_speed_0", plain), cb("+", "fx_speed_+", plain)},
		[]gotdbot.InlineKeyboardButton{cb("−", "fx_vol_-", plain), cb(fmt.Sprintf("Vol %d%%", s.VolumeValue()), "fx_vol_0", plain), cb("+", "fx_vol_+", plain)},
		[]gotdbot.InlineKeyboardButton{cb("‹ Player", "fx_back", primary), mute, cb("↺ Reset", "fx_reset", plain)},
	)
	return rows(out...)
}

// QueueButtons go under /queue. page counts from 0.
func QueueButtons(page, pages, waiting int, autoplay bool) *gotdbot.ReplyMarkupInlineKeyboard {
	var nav, tools []gotdbot.InlineKeyboardButton
	if pages > 1 {
		prev, next := max(page-1, 0), min(page+1, pages-1)
		nav = []gotdbot.InlineKeyboardButton{
			cb("‹", fmt.Sprintf("queue_page_%d", prev), plain),
			cb(fmt.Sprintf("%d / %d", page+1, pages), fmt.Sprintf("queue_page_%d", page), plain),
			cb("›", fmt.Sprintf("queue_page_%d", next), plain),
		}
	}
	auto := cb("∞ Autoplay", "queue_auto", plain)
	if autoplay {
		auto = cb("✓ Autoplay", "queue_auto", success)
	}
	if waiting > 1 {
		tools = append(tools, cb("⇄ Shuffle", "queue_shuffle", primary))
	}
	tools = append(tools, auto)
	var clear []gotdbot.InlineKeyboardButton
	if waiting > 0 {
		clear = append(clear, cb("Clear all", "queue_clear", danger))
	}
	clear = append(clear, cb("↻ Refresh", fmt.Sprintf("queue_page_%d", page), plain), CloseBtn)
	return rows(nav, tools, clear)
}

// PickButtons is a numbered row for a list of n songs; token finds the list again.
func PickButtons(token string, n int) *gotdbot.ReplyMarkupInlineKeyboard {
	var out [][]gotdbot.InlineKeyboardButton
	var row []gotdbot.InlineKeyboardButton
	for i := 1; i <= n; i++ {
		row = append(row, cb(fmt.Sprint(i), fmt.Sprintf("pick_%s_%d", token, i-1), primary))
		if len(row) == 5 {
			out, row = append(out, row), nil
		}
	}
	out = append(out, row, []gotdbot.InlineKeyboardButton{CloseBtn})
	return rows(out...)
}

// ChartButtons switch the period of /top.
func ChartButtons(active string) *gotdbot.ReplyMarkupInlineKeyboard {
	var row []gotdbot.InlineKeyboardButton
	for _, p := range []string{"day", "week", "month"} {
		style := gotdbot.ButtonStyle(plain)
		if p == active {
			style = success
		}
		row = append(row, cb(Cap(p), "top_"+p, style))
	}
	return rows(row, []gotdbot.InlineKeyboardButton{CloseBtn})
}

// EndedButtons go under "session ended" / "queue done": bring the last song back.
func EndedButtons() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows([]gotdbot.InlineKeyboardButton{cb("↺ Play it again", "play_again", success), CloseBtn})
}

// CloseMarkup is a single close button.
func CloseMarkup() *gotdbot.ReplyMarkupInlineKeyboard {
	return rows([]gotdbot.InlineKeyboardButton{CloseBtn})
}

// addMe opens Telegram's group picker and asks for the admin rights the bot needs.
func addMe(username string) gotdbot.InlineKeyboardButton {
	return url("+ Add me to your group",
		fmt.Sprintf("https://t.me/%s?startgroup=true&admin=invite_users+delete_messages+manage_video_chats", username), primary)
}

func AddMeMarkup(username string) *gotdbot.ReplyMarkupInlineKeyboard {
	return rows(
		[]gotdbot.InlineKeyboardButton{addMe(username)},
		[]gotdbot.InlineKeyboardButton{HelpBtn},
	)
}

func PlayNowButton(trackID string) gotdbot.InlineKeyboardButton {
	return cb("▸ Play now", PlayNowCallbackData(trackID), primary)
}

func QueueMarkup(trackID string) *gotdbot.ReplyMarkupInlineKeyboard {
	return rows([]gotdbot.InlineKeyboardButton{PlayNowButton(trackID), CloseBtn})
}

// PlayNowCallbackData keeps Telegram remote file IDs within the 64-byte callback
// limit without changing the original IDs needed for downloading queued files.
func PlayNowCallbackData(trackID string) string {
	data := "play_now_" + trackID
	if len(data) <= 64 {
		return data
	}
	hash := sha256.Sum256([]byte(trackID))
	return "play_now_hash_" + base64.RawURLEncoding.EncodeToString(hash[:])
}
