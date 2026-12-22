/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package bot

import (
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func getHelpCategories() map[string]struct {
	Title   string
	Content string
	Markup  *td.ReplyMarkupInlineKeyboard
} {
	return map[string]struct {
		Title   string
		Content string
		Markup  *td.ReplyMarkupInlineKeyboard
	}{
		"help_user": {
			Title: "🎧 for everyone",
			Content: `<p>anyone in the gc can use these.</p>

<details open>
  <summary>▶️ play stuff</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/play [song]</code></td><td>play a song — name, link, or reply to an audio/video. short: <code>/p</code></td></tr>
    <tr><td><code>/play</code> alone</td><td>admins: plays up to 10 songs from your telegram profile when the vc is idle</td></tr>
    <tr><td><code>/mix [song]</code></td><td>queue a whole mix of songs like this one</td></tr>
    <tr><td><code>/vplay [song]</code></td><td>stream the video into the vc. short: <code>/v</code></td></tr>
    <tr><td><code>/again</code></td><td>play the last song again — right now if the vc is idle, else it joins the queue</td></tr>
    <tr><td><code>/splay</code>, <code>/svplay</code>, <code>/sfplay</code>, <code>/sfvplay</code></td><td>silent mode — plays without the "now vibing" message (errors still show)</td></tr>
    <tr><td><code>/sskip</code>, <code>/sstop</code>, <code>/spause</code>, <code>/sresume</code></td><td>same controls, no reply. put an <b>s</b> in front of any playback command</td></tr>
    <tr><td><code>/fplay [song]</code></td><td>admins: play it right now, cutting the line</td></tr>
    <tr><td><code>/fvplay [song]</code></td><td>admins: same, but video</td></tr>
  </table>
</details>

<details>
  <summary>✨ general</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/start</code></td><td>check i'm alive</td></tr>
    <tr><td><code>/help</code></td><td>this menu</td></tr>
    <tr><td><code>/ping</code></td><td>how fast i'm responding</td></tr>
    <tr><td><code>/privacy</code></td><td>what data i keep</td></tr>
    <tr><td><code>/queue</code></td><td>what's playing + what's next</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_admin": {
			Title: "🛡 for admins",
			Content: `<p>group admins and people they /auth.</p>

<details open>
  <summary>🎛 controls</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/skip</code></td><td>next song pls</td></tr>
    <tr><td><code>/pause</code></td><td>hold up</td></tr>
    <tr><td><code>/resume</code></td><td>and we're back</td></tr>
    <tr><td><code>/stop</code>, <code>/end</code></td><td>end the session and clear the queue</td></tr>
    <tr><td><code>/seek [seconds]</code></td><td>jump ahead in the song</td></tr>
    <tr><td><code>/replay</code></td><td>restart the current song from 0:00</td></tr>
    <tr><td><code>/mute</code></td><td>shh (keeps playing silently)</td></tr>
    <tr><td><code>/unmute</code></td><td>volume back</td></tr>
  </table>
</details>

<details>
  <summary>📜 queue & access</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/remove [number]</code></td><td>kick a song out of the queue</td></tr>
    <tr><td><code>/loop [0-10]</code></td><td>put the current song on repeat</td></tr>
    <tr><td><code>/auth</code></td><td>(reply) let someone use admin controls</td></tr>
    <tr><td><code>/unauth</code></td><td>take that back</td></tr>
    <tr><td><code>/authlist</code></td><td>who's authorized here</td></tr>
    <tr><td><code>/join [link]</code></td><td>bring the assistant into the group</td></tr>
    <tr><td><code>/reload</code></td><td>refresh the admin list (after promoting someone)</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_buttons": {
			Title: "🎛 player buttons",
			Content: `<p>every song comes with a now-playing card and these buttons. queue is open to everyone, the rest follow /settings → who can control.</p>

<details open>
  <summary>🎛 the panel</summary>
  <table bordered striped>
    <tr><th>button</th><th>what it does</th></tr>
    <tr><td>⏸ pause · ▶️ resume</td><td>hold the song / carry on</td></tr>
    <tr><td>⏭ skip</td><td>next song in the queue</td></tr>
    <tr><td>⏹ stop</td><td>end the session and clear the queue</td></tr>
    <tr><td>⏪ 10s · ⏩ 10s</td><td>rewind or skip ahead 10 seconds</td></tr>
    <tr><td>🔁 replay</td><td>start the song over from 0:00</td></tr>
    <tr><td>🔂 loop</td><td>repeat this song (up to 10x) — tap again to stop</td></tr>
    <tr><td>🔇 mute · 🔊 unmute</td><td>silence the vc without stopping</td></tr>
    <tr><td>📜 queue</td><td>peek at what's next (popup, anyone can tap)</td></tr>
    <tr><td>💾 save</td><td>add the song to your playlist · /myplaylists</td></tr>
  </table>
</details>

<details>
  <summary>🔁 after the session</summary>
  <p>when the queue runs out or someone hits stop, tap <b>🔁 play it again</b> to bring the last song back — or send <code>/again</code>.</p>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_devs": {
			Title: "🧑‍💻 for devs",
			Content: `<p>bot owner and devs only.</p>

<details open>
  <summary>⚙️ system</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/stats</code></td><td>bot, server and db stats</td></tr>
    <tr><td><code>/av</code></td><td>every vc i'm in right now</td></tr>
    <tr><td><code>/clearass</code></td><td>reset every assistant</td></tr>
    <tr><td><code>/leaveall</code></td><td>leave every vc</td></tr>
    <tr><td><code>/logger</code></td><td>log settings</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_owner": {
			Title: "👑 for the owner",
			Content: `<p>the group owner runs the show.</p>

<details open>
  <summary>⚙️ settings</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/settings</code></td><td>who can /play, who can control, auto-delete, silent mode, autoplay, language</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_playlist": {
			Title: "📂 playlists",
			Content: `<p>your own playlists — tap 💾 save on the player to add the current song.</p>

<details open>
  <summary>📂 manage</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/createplaylist</code></td><td>make a new playlist</td></tr>
    <tr><td><code>/deleteplaylist</code></td><td>delete one of yours</td></tr>
    <tr><td><code>/addtoplaylist</code></td><td>add a song to it</td></tr>
    <tr><td><code>/removefromplaylist</code></td><td>take a song out</td></tr>
    <tr><td><code>/playlistinfo</code></td><td>see what's inside</td></tr>
    <tr><td><code>/myplaylists</code></td><td>all your playlists</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_autoplay": {
			Title: "♾ autoplay",
			Content: `<p>queue ran out? i'll keep the vibe going with similar songs.</p>

<details open>
  <summary>♾ autoplay</summary>
  <table bordered striped>
    <tr><th>command</th><th>what it does</th></tr>
    <tr><td><code>/autoplay</code></td><td>turn it on or off for this group</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
	}
}

func helpCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()

	user, err := c.GetUser(cb.SenderUserId)
	if err != nil {
		user = &td.User{FirstName: "there", Id: cb.SenderUserId}
	}

	helpCategories := getHelpCategories()

	if strings.Contains(data, "help_all") {
		_ = cb.Answer(c, "📖 commands", nil)
		response := fmt.Sprintf(
			"<h3>📖 the commands</h3>\n"+
				"<p>hey %s — pick a menu below. tip: the <b>/</b> button next to the message box lists every command.</p>\n\n"+
				"<details open><summary>⚡ quick start</summary>"+
				"<p>1️⃣ add me to the group and make me admin</p>"+
				"<p>2️⃣ start a voice chat</p>"+
				"<p>3️⃣ send <code>/play song name</code> — or <code>/vplay</code> for video 🎧</p>"+
				"</details>",
			html.EscapeString(user.FirstName),
		)

		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{
				Text: response,
			},
		}
		_, _ = c.EditRichMessage(cb.ChatId, cb.MessageId, richMessage, &td.EditRichMessageOpts{ReplyMarkup: utils.HelpMenuKeyboard()})
		return nil
	}

	if strings.Contains(data, "help_back") {
		_ = cb.Answer(c, "🏠 home", nil)

		response := welcomeHTML(user.FirstName, c.Me().FirstName)

		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{
				Text: response,
			},
		}
		_, _ = c.EditRichMessage(cb.ChatId, cb.MessageId, richMessage, &td.EditRichMessageOpts{ReplyMarkup: utils.AddMeMarkup(c.Me().Usernames.EditableUsername)})
		return nil
	}

	if category, ok := helpCategories[data]; ok {
		_ = cb.Answer(c, category.Title, nil)
		response := fmt.Sprintf("<h3>%s</h3>\n\n%s", category.Title, category.Content)
		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{
				Text: response,
			},
		}
		_, _ = c.EditRichMessage(cb.ChatId, cb.MessageId, richMessage, &td.EditRichMessageOpts{ReplyMarkup: category.Markup})
		return nil
	}

	_ = cb.Answer(c, "🤔 that menu doesn't exist", &td.CallbackAnswerOpts{ShowAlert: true})
	return nil
}
