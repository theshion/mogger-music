/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 *  Modified for Mogger Music (new pages and layout).
 */

package bot

import (
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/thumb"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

// helpRow is one line of a page: {command or button, what it does}.
type helpRow [2]string

type helpSection struct {
	title string
	rows  []helpRow
}

// helpPage is a picture strip with the title and a caption of at most 1024 characters.
// Only the first section is unfolded.
type helpPage struct {
	title, intro string
	sections     []helpSection
}

var helpPages = map[string]helpPage{
	"help_user": {
		title: "play music",
		sections: []helpSection{
			{"start here", []helpRow{
				{"/play song", "name, link or a reply"},
				{"/search song", "pick from five matches"},
				{"/vplay song", "with video"},
				{"/again", "the last song once more"},
			}},
			{"more", []helpRow{
				{"/mix song", "a whole mix like this one"},
				{"/lyrics", "words of the current song"},
				{"/np", "brings the player back down"},
				{"/history", "the last ten songs"},
				{"/top", "your group's chart"},
				{"/splay song", "plays without a message"},
			}},
		},
	},
	"help_admin": {
		title: "controls",
		intro: "for admins and people they trust with /auth",
		sections: []helpSection{
			{"playback", []helpRow{
				{"/pause /resume", "hold it, carry on"},
				{"/skip", "next song"},
				{"/stop", "end the session"},
				{"/seek 30", "30 seconds ahead"},
				{"/replay", "start the song over"},
				{"/loop 3", "repeat it 3 times"},
				{"/mute /unmute", "keep running, silently"},
				{"/fplay song", "play it right now"},
			}},
			{"people", []helpRow{
				{"/auth /unauth", "reply: allow, disallow"},
				{"/authlist", "who is allowed"},
				{"/join", "bring the assistant in"},
				{"/reload", "after promoting an admin"},
			}},
		},
	},
	"help_buttons": {
		title: "player",
		intro: "the buttons under every song",
		sections: []helpSection{
			{"on the player", []helpRow{
				{"↺", "start over"},
				{"◂◂  ▸▸", "10 seconds back, ahead"},
				{"❚❚  ▸", "pause, resume"},
				{"▸▸|", "next song"},
				{"↻ loop", "repeat this song"},
				{"≡ queue", "what comes next"},
				{"♪ sound", "effects, speed, volume"},
				{"lyrics", "the line being sung now"},
				{"+ save", "into your playlist"},
			}},
			{"good to know", []helpRow{
				{"time bar", "tap it for the time left"},
				{"↺ play it again", "after the last song"},
			}},
		},
	},
	"help_sound": {
		title: "sound",
		intro: "changes the voice chat live, for everyone",
		sections: []helpSection{
			{"effects", effectRows()},
			{"speed and volume", []helpRow{
				{"/speed 1.25", "0.5x to 2x, same pitch"},
				{"/volume 80", "10 to 200"},
				{"/fx off", "back to the original"},
			}},
		},
	},
	"help_queue": {
		title: "queue + charts",
		sections: []helpSection{
			{"queue", []helpRow{
				{"/queue", "the list, with waiting time"},
				{"/shuffle", "mix up the order"},
				{"/move 5 1", "#5 becomes #1"},
				{"/jump 3", "play #3 right now"},
				{"/remove 2", "take #2 out"},
				{"/clear", "empty it"},
				{"/autoplay", "similar songs when it ends"},
			}},
			{"charts", []helpRow{
				{"/top", "most played this week"},
				{"/top day", "or /top month"},
				{"/history", "tap a song to replay it"},
			}},
		},
	},
	"help_playlist": {
		title: "playlists",
		intro: "yours, in every group i'm in",
		sections: []helpSection{
			{"use", []helpRow{
				{"+ save", "on the player, adds the song"},
				{"/myplaylists", "all of yours, with ids"},
				{"/play id", "plays the whole list"},
				{"/playlistinfo id", "what's inside"},
			}},
			{"edit", []helpRow{
				{"/createplaylist name", "a new one"},
				{"/addtoplaylist id link", "add a song"},
				{"/removefromplaylist id 2", "take #2 out"},
				{"/deleteplaylist id", "delete it"},
			}},
		},
	},
	"help_owner": {
		title: "group settings",
		intro: "send /settings in your group",
		sections: []helpSection{
			{"what you can change", []helpRow{
				{"who can /play", "everyone or admins"},
				{"who can control", "everyone or admins"},
				{"vote skip", "3 members skip together"},
				{"card style", "zine, vinyl, poster, cinema, mix"},
				{"autoplay", "music never runs out"},
				{"silent mode", "no player messages"},
				{"delete commands", "keeps the chat clean"},
				{"delete my posts", "after 2 to 7 minutes"},
			}},
		},
	},
	"help_devs": {
		title: "bot owner",
		sections: []helpSection{
			{"only for you", []helpRow{
				{"/stats", "bot, server, database"},
				{"/av", "every active voice chat"},
				{"/broadcast", "reply to a message to send it"},
				{"/logger on", "song log in the log channel"},
				{"/clearass", "resets every assistant"},
				{"/leaveall", "leaves every group call"},
			}},
		},
	},
}

func effectRows() []helpRow {
	var out []helpRow
	for _, p := range fx.Presets {
		out = append(out, helpRow{"/fx " + p.Key, p.About})
	}
	return out
}

func (p helpPage) html() string {
	var b strings.Builder
	if p.intro != "" {
		b.WriteString("<i>" + ui.Esc(p.intro) + "</i>\n")
	}
	for i, s := range p.sections {
		tag := "<blockquote>"
		if i > 0 {
			tag = "\n<blockquote expandable>"
		}
		b.WriteString(tag + "<b>" + ui.Esc(s.title) + "</b>")
		for _, r := range s.rows {
			fmt.Fprintf(&b, "\n<code>%s</code>  %s", ui.Esc(r[0]), ui.Esc(r[1]))
		}
		b.WriteString("</blockquote>")
	}
	return b.String()
}

const commandsText = "<b>what do you want to do?</b>\n<i>tap a page, or type / in your group to see the list</i>"

const setupText = "<blockquote><b>1</b>  add me to your group\n<b>2</b>  make me admin\n<b>3</b>  start a voice chat\n<b>4</b>  send <code>/play song name</code></blockquote>\n" +
	"<i>i bring my own assistant into the call, that's the account you hear</i>"

// screen is one page of the bot's menu: a picture (the /start banner when title is
// empty), a caption and buttons.
type screen struct {
	title, text string
	markup      *td.ReplyMarkupInlineKeyboard
}

// menuScreen builds a page from its button, or returns nil for an unknown one.
func menuScreen(data, name, botName, username string, userID int64) *screen {
	switch data {
	case "help_back":
		return &screen{"", welcomeText(name, botName), utils.HomeKeyboard(username)}
	case "help_all":
		return &screen{"commands", commandsText, utils.HelpMenuKeyboard(slices.Contains(config.DEVS, userID))}
	case "help_setup":
		return &screen{"first setup", setupText, utils.SetupKeyboard(username)}
	case "help_mine":
		return &screen{"my playlists", playlistsText(userID), utils.BackHelpMenuKeyboard()}
	}
	if page, ok := helpPages[data]; ok {
		return &screen{page.title, page.html(), utils.BackHelpMenuKeyboard()}
	}
	return nil
}

// picture is the screen's image. The home page picks one of its pictures at random,
// unless START_IMG is set.
func (s *screen) picture() (td.InputFile, error) {
	if s.title == "" && config.StartImg != "" {
		return &td.InputFileRemote{Id: config.StartImg}, nil
	}
	path, err := thumb.Picture(s.title, rand.IntN(thumb.Homes), filepath.Join(config.DownloadsDir, "cards"))
	if err != nil {
		return nil, err
	}
	return &td.InputFileLocal{Path: path}, nil
}

// send posts the screen as a new message.
func (s *screen) send(c *td.Client, chatID int64) error {
	pic, err := s.picture()
	if err == nil {
		_, err = c.SendPhoto(chatID, pic, &td.SendPhotoOpts{Caption: s.text, ParseMode: "HTML", ReplyMarkup: s.markup})
	}
	if err != nil { // never leave /start without an answer
		c.Logger.Warn("menu picture failed", "page", s.title, "error", err)
		text := s.text
		if s.title != "" {
			text = "<b>" + ui.Esc(s.title) + "</b>\n\n" + text
		}
		_, err = c.SendMessage(chatID, text, &td.SendMessageOpts{ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: s.markup})
	}
	return err
}

// show turns an existing menu message into this screen. Messages from older versions
// had no picture and can't get one, so they are replaced.
func (s *screen) show(c *td.Client, chatID, messageID int64) error {
	pic, err := s.picture()
	if err == nil {
		var caption *td.FormattedText
		if caption, err = c.ParseText(s.text, "HTML"); err == nil {
			h := int32(thumb.StripH)
			if s.title == "" {
				h = thumb.H
			}
			_, err = c.EditMessageMedia(chatID, &td.InputMessagePhoto{
				Caption: caption, Photo: &td.InputPhoto{Photo: pic, Width: thumb.W, Height: h},
			}, messageID, &td.EditMessageMediaOpts{ReplyMarkup: s.markup})
		}
	}
	if err == nil || strings.Contains(strings.ToLower(err.Error()), "not modified") {
		return nil
	}
	c.Logger.Info("menu page sent again", "page", s.title, "error", err)
	if err = s.send(c, chatID); err != nil {
		return err
	}
	return c.DeleteMessages(chatID, []int64{messageID}, &td.DeleteMessagesOpts{Revoke: true})
}

func helpCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	name := "there"
	if user, err := c.GetUser(cb.SenderUserId); err == nil {
		name = user.FirstName
	}
	me := c.Me()
	s := menuScreen(cb.DataString(), name, me.FirstName, me.Usernames.EditableUsername, cb.SenderUserId)
	if s == nil {
		_ = cb.Answer(c, "that page doesn't exist anymore, open /help again", &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}
	_ = cb.Answer(c, "", nil)
	if err := s.show(c, cb.ChatId, cb.MessageId); err != nil {
		c.Logger.Warn("help page failed", "page", s.title, "error", err)
	}
	return nil
}
