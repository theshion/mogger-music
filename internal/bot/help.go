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
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

// helpRow is one line of a help table: {command or button, what it does}.
type helpRow [2]string

type helpSection struct {
	title string
	rows  []helpRow
}

type helpPage struct {
	title, intro string
	sections     []helpSection
	outro        string
}

var helpPages = map[string]helpPage{
	"help_user": {
		title: "for everyone",
		intro: "anyone in the group can use these.",
		sections: []helpSection{
			{"play something", []helpRow{
				{"/play song", "a name, a link, or reply to an audio or video · short: /p"},
				{"/search song", "shows five matches, you tap the right one"},
				{"/vplay song", "streams the video · short: /v"},
				{"/mix song", "lines up a whole mix of songs like this one"},
				{"/again", "brings the last song back"},
				{"/history", "the last ten songs, tap one to replay it"},
			}},
			{"look something up", []helpRow{
				{"/np", "brings the player to the bottom of the chat"},
				{"/queue", "what's on and what's next"},
				{"/lyrics", "words of the current song, or /lyrics song name"},
				{"/top", "the group's chart: day, week or month"},
				{"/ping", "how fast i'm responding"},
				{"/privacy", "what data i keep"},
			}},
			{"play without a message", []helpRow{
				{"/splay song", "put an s in front: the music plays, i stay quiet"},
				{"/sskip /spause /sstop", "works for the controls too"},
			}},
		},
	},
	"help_admin": {
		title: "for admins",
		intro: "group admins and people they /auth. /settings can open the controls to everyone.",
		sections: []helpSection{
			{"controls", []helpRow{
				{"/pause /resume", "hold it, carry on"},
				{"/skip", "next song"},
				{"/stop", "ends the session and clears the queue · also /end"},
				{"/seek 30", "jumps 30 seconds ahead"},
				{"/replay", "starts the song over"},
				{"/loop 3", "repeats the song 3 times, /loop 0 stops it"},
				{"/mute /unmute", "keeps running, silently"},
				{"/fplay song", "plays right now and cuts the line · /fvplay for video"},
			}},
			{"people and setup", []helpRow{
				{"/auth /unauth", "reply to someone: let them use the controls, or stop that"},
				{"/authlist", "who is allowed here"},
				{"/settings", "who can play, card style, vote skip, clean-up"},
				{"/join", "brings the assistant into the group"},
				{"/reload", "refreshes the admin list after a promotion"},
			}},
		},
	},
	"help_buttons": {
		title: "player buttons",
		intro: "every song comes with a card and these buttons. queue, lyrics and the time bar are open to everyone, the rest follow /settings.",
		sections: []helpSection{
			{"the player", []helpRow{
				{"1:12 ▰▰▰▱▱ 4:28", "moves with the song, tap it for the time left"},
				{"↺", "starts the song over"},
				{"◂◂ ▸▸", "10 seconds back or ahead"},
				{"❚❚ ▸", "pause, resume"},
				{"▸▸|", "next song"},
				{"↻ loop", "repeats the song, tap again to stop"},
				{"≡ queue", "a quick look at what's next"},
				{"♪ sound", "effects, speed, volume and mute"},
				{"lyrics", "the lines being sung right now"},
				{"+ save", "adds the song to your playlist"},
				{"■ stop", "ends the session"},
			}},
			{"after the last song", []helpRow{
				{"↺ play it again", "brings the last song back, same as /again"},
			}},
		},
	},
	"help_sound": {
		title: "sound + effects",
		intro: "changes the sound for the whole vc, live. it goes back to normal when the session ends.",
		sections: []helpSection{
			{"effects", effectRows()},
			{"dials", []helpRow{
				{"/speed 1.25", "0.5x to 2x, the pitch stays the same"},
				{"/volume 80", "10 to 200"},
				{"/fx off", "back to the original sound"},
			}},
		},
		outro: "all of it is on the ♪ sound button too.",
	},
	"help_queue": {
		title: "queue + charts",
		intro: "everyone can look, admins can rearrange.",
		sections: []helpSection{
			{"the queue", []helpRow{
				{"/queue", "the full list with waiting time and buttons"},
				{"/shuffle", "mixes up the order"},
				{"/move 5 1", "#5 becomes #1"},
				{"/jump 3", "plays #3 right now, the others keep their place"},
				{"/remove 2", "takes #2 out"},
				{"/clear", "empties the queue, the current song plays on"},
				{"/autoplay", "similar songs when the queue runs out"},
			}},
			{"the group's taste", []helpRow{
				{"/top", "the most played songs as a poster · /top day, /top month"},
				{"/history", "the last ten songs"},
			}},
			{"vote skip", []helpRow{
				{"▸▸| or /skip", "turn it on in /settings: 3 members together can skip, and your own song you can skip alone"},
			}},
		},
	},
	"help_playlist": {
		title: "playlists",
		intro: "yours, and they work in every group i'm in.",
		sections: []helpSection{
			{"use them", []helpRow{
				{"+ save", "on the player: adds the current song"},
				{"/myplaylists", "all of yours with their ids"},
				{"/play id", "plays the whole playlist"},
				{"/playlistinfo id", "what's inside"},
			}},
			{"edit them", []helpRow{
				{"/createplaylist name", "makes a new one"},
				{"/addtoplaylist id link", "adds a song"},
				{"/removefromplaylist id 2", "takes song #2 out"},
				{"/deleteplaylist id", "deletes it"},
			}},
		},
	},
	"help_owner": {
		title: "for the group owner",
		intro: "send /settings in your group. tap a value to change it, tap a name to see what it does.",
		sections: []helpSection{
			{"in /settings", []helpRow{
				{"who can /play", "everyone or admins"},
				{"who can control", "everyone or admins"},
				{"vote skip", "3 members can skip together"},
				{"card style", "vinyl, poster, cinema, or a mix"},
				{"autoplay", "never stop when the queue ends"},
				{"silent mode", "music without player messages"},
				{"delete commands", "cleans up the commands people send"},
				{"delete my posts", "cleans up after me in 2 to 7 minutes"},
			}},
		},
	},
	"help_devs": {
		title: "for devs",
		intro: "only for whoever runs this bot.",
		sections: []helpSection{
			{"system", []helpRow{
				{"/stats", "bot, server and database"},
				{"/av", "every vc i'm in right now"},
				{"/broadcast", "reply to a message to send it everywhere"},
				{"/clearass", "resets every assistant"},
				{"/leaveall", "leaves every group call"},
				{"/logger on", "song log in the log channel"},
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
	fmt.Fprintf(&b, "<h3>%s</h3>\n<p>%s</p>\n", ui.Esc(p.title), ui.Esc(p.intro))
	for i, s := range p.sections {
		open := ""
		if i == 0 {
			open = " open"
		}
		fmt.Fprintf(&b, "<details%s><summary>%s</summary><table bordered striped>", open, ui.Esc(s.title))
		for _, r := range s.rows {
			fmt.Fprintf(&b, "<tr><td><code>%s</code></td><td>%s</td></tr>", ui.Esc(r[0]), ui.Esc(r[1]))
		}
		b.WriteString("</table></details>\n")
	}
	if p.outro != "" {
		b.WriteString("<p><i>" + ui.Esc(p.outro) + "</i></p>")
	}
	return b.String()
}

func helpHomeHTML(name string) string {
	return "<h3>the commands</h3>\n" +
		"<p>hey " + ui.Esc(name) + ", pick a page below. the <b>/</b> button next to the message box lists the main ones.</p>\n" +
		"<details open><summary>first time?</summary>" +
		"<p><b>1</b> · add me to your group and make me admin</p>" +
		"<p><b>2</b> · start a voice chat</p>" +
		"<p><b>3</b> · send <code>/play song name</code></p>" +
		"</details>"
}

func helpCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()

	name := "there"
	if user, err := c.GetUser(cb.SenderUserId); err == nil {
		name = user.FirstName
	}

	var text, note string
	markup := utils.BackHelpMenuKeyboard()
	switch page, ok := helpPages[data]; {
	case strings.Contains(data, "help_all"):
		text, note, markup = helpHomeHTML(name), "commands", utils.HelpMenuKeyboard()
	case strings.Contains(data, "help_back"):
		text, note, markup = welcomeHTML(name, c.Me().FirstName), "home", utils.AddMeMarkup(c.Me().Usernames.EditableUsername)
	case ok:
		text, note = page.html(), page.title
	default:
		_ = cb.Answer(c, "that page doesn't exist anymore, open /help again", &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}

	_ = cb.Answer(c, note, nil)
	rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: text}}
	if _, err := c.EditRichMessage(cb.ChatId, cb.MessageId, rich, &td.EditRichMessageOpts{ReplyMarkup: markup}); err != nil {
		c.Logger.Warn("help page failed", "page", data, "error", err)
	}
	return nil
}
