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
		title: "Play music",
		sections: []helpSection{
			{"Start here", []helpRow{
				{"/play song", "Name, link or a reply"},
				{"/search song", "Pick from five matches"},
				{"/vplay song", "With video"},
				{"/again", "The last song once more"},
			}},
			{"More", []helpRow{
				{"/mix song", "A whole mix like this one"},
				{"/lyrics", "Words of the current song"},
				{"/np", "Brings the player back down"},
				{"/history", "The last ten songs"},
				{"/top", "Your group's chart"},
				{"/splay song", "Plays without a message"},
			}},
		},
	},
	"help_admin": {
		title: "Controls",
		intro: "For admins and people they trust with /auth",
		sections: []helpSection{
			{"Playback", []helpRow{
				{"/pause /resume", "Hold it, carry on"},
				{"/skip", "Next song"},
				{"/stop", "End the session"},
				{"/seek 30", "30 seconds ahead"},
				{"/replay", "Start the song over"},
				{"/loop 3", "Repeat it 3 times"},
				{"/mute /unmute", "Keep running, silently"},
				{"/fplay song", "Play it right now"},
			}},
			{"People", []helpRow{
				{"/auth /unauth", "Reply: allow, disallow"},
				{"/authlist", "Who is allowed"},
				{"/join", "Bring the assistant in"},
				{"/reload", "After promoting an admin"},
			}},
		},
	},
	"help_buttons": {
		title: "Player",
		intro: "The buttons under every song",
		sections: []helpSection{
			{"On the player", []helpRow{
				{"↺", "Start over"},
				{"◂◂  ▸▸", "10 seconds back, ahead"},
				{"❚❚  ▸", "Pause, resume"},
				{"▸▸|", "Next song"},
				{"↻ Loop", "Repeat this song"},
				{"≡ Queue", "What comes next"},
				{"♪ Sound", "Effects, speed, volume"},
				{"Lyrics", "The line being sung now"},
				{"+ Save", "Into your playlist"},
			}},
			{"Good to know", []helpRow{
				{"Time bar", "Tap it for the time left"},
				{"↺ Play it again", "After the last song"},
			}},
		},
	},
	"help_sound": {
		title: "Sound",
		intro: "Changes the voice chat live, for everyone",
		sections: []helpSection{
			{"Effects", effectRows()},
			{"Speed and volume", []helpRow{
				{"/speed 1.25", "0.5x to 2x, same pitch"},
				{"/volume 80", "10 to 200"},
				{"/fx off", "Back to the original"},
			}},
		},
	},
	"help_queue": {
		title: "Queue + charts",
		sections: []helpSection{
			{"Queue", []helpRow{
				{"/queue", "The list, with waiting time"},
				{"/shuffle", "Mix up the order"},
				{"/move 5 1", "#5 becomes #1"},
				{"/jump 3", "Play #3 right now"},
				{"/remove 2", "Take #2 out"},
				{"/clear", "Empty it"},
				{"/autoplay", "Similar songs when it ends"},
			}},
			{"Charts", []helpRow{
				{"/top", "Most played this week"},
				{"/top day", "Or /top month"},
				{"/history", "Tap a song to replay it"},
			}},
		},
	},
	"help_playlist": {
		title: "Playlists",
		intro: "Yours, in every group I'm in",
		sections: []helpSection{
			{"Use", []helpRow{
				{"+ Save", "On the player, adds the song"},
				{"/myplaylists", "All of yours, with IDs"},
				{"/play id", "Plays the whole list"},
				{"/playlistinfo id", "What's inside"},
			}},
			{"Edit", []helpRow{
				{"/createplaylist name", "A new one"},
				{"/addtoplaylist id link", "Add a song"},
				{"/removefromplaylist id 2", "Take #2 out"},
				{"/deleteplaylist id", "Delete it"},
			}},
		},
	},
	"help_owner": {
		title: "Group settings",
		intro: "Send /settings in your group",
		sections: []helpSection{
			{"What you can change", []helpRow{
				{"Who can /play", "Everyone or admins"},
				{"Who can control", "Everyone or admins"},
				{"Vote skip", "3 members skip together"},
				{"Card style", "Zine, vinyl, poster, cinema, mix"},
				{"Autoplay", "Music never runs out"},
				{"Silent mode", "No player messages"},
				{"Delete commands", "Keeps the chat clean"},
				{"Delete my posts", "After 2 to 7 minutes"},
			}},
		},
	},
	"help_devs": {
		title: "Bot owner",
		sections: []helpSection{
			{"Only for you", []helpRow{
				{"/stats", "Bot, server, database"},
				{"/av", "Every active voice chat"},
				{"/broadcast", "Reply to a message to send it"},
				{"/logger on", "Song log in the log channel"},
				{"/clearass", "Resets every assistant"},
				{"/leaveall", "Leaves every group call"},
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

const commandsText = "<b>What do you want to do?</b>\n<i>Tap a page, or type / in your group to see the list</i>"

const setupText = "<blockquote><b>1</b>  Add me to your group\n<b>2</b>  Make me admin\n<b>3</b>  Start a voice chat\n<b>4</b>  Send <code>/play song name</code></blockquote>\n" +
	"<i>I bring my own assistant into the call, that's the account you hear</i>"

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
		return &screen{"Commands", commandsText, utils.HelpMenuKeyboard(slices.Contains(config.DEVS, userID))}
	case "help_setup":
		return &screen{"First setup", setupText, utils.SetupKeyboard(username)}
	case "help_mine":
		return &screen{"My playlists", playlistsText(userID), utils.BackHelpMenuKeyboard()}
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
		_ = cb.Answer(c, "That page doesn't exist anymore, open /help again", &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}
	_ = cb.Answer(c, "", nil)
	if err := s.show(c, cb.ChatId, cb.MessageId); err != nil {
		c.Logger.Warn("help page failed", "page", s.title, "error", err)
	}
	return nil
}
