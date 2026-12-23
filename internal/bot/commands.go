/*
 * Mogger Music - command menu, /replay and /again
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package bot

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/calls"
	"ashokshau/tgmusic/internal/ui"
	"os"

	td "github.com/AshokShau/gotdbot"
)

// groupCommands is the "/" menu members see in groups, most used first.
var groupCommands = []td.BotCommand{
	{Command: "play", Description: "Play a song: name, link or reply"},
	{Command: "search", Description: "Pick a song from a list"},
	{Command: "vplay", Description: "Stream a video"},
	{Command: "np", Description: "Bring the player back down"},
	{Command: "queue", Description: "What's on and what's next"},
	{Command: "skip", Description: "Next song"},
	{Command: "pause", Description: "Pause the music"},
	{Command: "resume", Description: "Resume the music"},
	{Command: "stop", Description: "End the session"},
	{Command: "lyrics", Description: "Words of this song"},
	{Command: "fx", Description: "Bass, slowed, 8d and more"},
	{Command: "speed", Description: "Faster or slower, e.g. /speed 1.25"},
	{Command: "volume", Description: "10 to 200, e.g. /volume 80"},
	{Command: "again", Description: "Play the last song again"},
	{Command: "history", Description: "The last ten songs"},
	{Command: "top", Description: "This group's chart"},
	{Command: "replay", Description: "Start this song over"},
	{Command: "seek", Description: "Jump ahead, e.g. /seek 30"},
	{Command: "loop", Description: "Repeat this song, e.g. /loop 3"},
	{Command: "shuffle", Description: "Mix up the queue"},
	{Command: "jump", Description: "Play a queued song now, e.g. /jump 3"},
	{Command: "move", Description: "Reorder the queue, e.g. /move 5 1"},
	{Command: "remove", Description: "Take a song out, e.g. /remove 2"},
	{Command: "clear", Description: "Empty the queue"},
	{Command: "mix", Description: "Queue songs like this one"},
	{Command: "autoplay", Description: "Similar songs when the queue ends"},
	{Command: "myplaylists", Description: "Your playlists"},
	{Command: "settings", Description: "Who can play, card style and more"},
	{Command: "help", Description: "All commands"},
}

// privateCommands is the menu in the bot's own chat.
var privateCommands = []td.BotCommand{
	{Command: "start", Description: "Welcome + add me to your group"},
	{Command: "help", Description: "All commands"},
	{Command: "myplaylists", Description: "Your saved playlists"},
	{Command: "createplaylist", Description: "Make a new playlist"},
	{Command: "lyrics", Description: "Words of a song, e.g. /lyrics song name"},
	{Command: "privacy", Description: "What data I keep"},
	{Command: "forgetme", Description: "Take my name out of the play history"},
	{Command: "ping", Description: "Am I alive?"},
}

// SetCommandMenu fills the "/" menu Telegram shows next to the message box.
func SetCommandMenu(c *td.Client) {
	scopes := []struct {
		scope td.BotCommandScope
		cmds  []td.BotCommand
	}{
		{&td.BotCommandScopeDefault{}, groupCommands},
		{&td.BotCommandScopeAllGroupChats{}, groupCommands},
		{&td.BotCommandScopeAllPrivateChats{}, privateCommands},
	}
	for _, s := range scopes {
		if err := c.SetCommands(s.cmds, &td.SetCommandsOpts{Scope: s.scope}); err != nil {
			c.Logger.Warn("couldn't set the command menu", "error", err)
		}
	}
}

// replayHandler restarts the current song from 0:00 (/replay).
func replayHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}
	chatID := m.ChatId
	track := cache.ChatCache.GetPlayingTrack(chatID)
	if !cache.ChatCache.IsActive(chatID) || track == nil {
		_, _ = m.ReplyText(c, ui.NoPlayback, nil)
		return nil
	}
	if track.Duration <= 0 {
		_, _ = m.ReplyText(c, "It's a live stream, can't rewind that", nil)
		return nil
	}
	if err := calls.Calls.SeekTo(c, chatID, 0); err != nil {
		_, _ = m.ReplyText(c, "Couldn't restart it rn, try again", nil)
		return nil
	}
	ui.SetPanelMode(chatID, "play")
	ui.RefreshPanel(c, chatID)
	_, _ = m.ReplyText(c, "↺ <b>From the top</b> · "+ui.Esc(ui.Short(ui.TrackName(track), 60)), &td.SendMessageOpts{ParseMode: "HTML"})
	return nil
}

// againHandler plays the last song again (/again): now if the vc is idle, else queued.
func againHandler(c *td.Client, m *td.Message) error {
	if !playMode(c, m) {
		return td.EndGroups
	}
	chatID := m.ChatId
	song, ok := cache.ChatCache.GetLastPlayed(chatID)
	if !ok {
		_, _ = m.ReplyText(c, "Nothing to replay yet · /play something", nil)
		return nil
	}
	if song.FilePath != "" {
		if _, err := os.Stat(song.FilePath); err != nil {
			song.FilePath = ""
		}
	}
	song.User, song.UserID = firstName(c, m), m.SenderID()

	if cache.ChatCache.IsActive(chatID) {
		pos := cache.ChatCache.AddSong(chatID, song)
		_, _ = m.ReplyText(c, ui.Queued(song, pos-1, waitFor(chatID, pos-1)), &td.SendMessageOpts{ParseMode: "HTML"})
		return nil
	}
	cache.ChatCache.AddSong(chatID, song)
	reply, err := m.ReplyText(c, ui.Downloading(song.Name), &td.SendMessageOpts{ParseMode: "HTML"})
	if err != nil {
		cache.ChatCache.ClearChat(chatID)
		return nil
	}
	if err := calls.Calls.PlayTrackWithMessage(c, reply, chatID, song); err != nil {
		cache.ChatCache.ClearChat(chatID)
	}
	return nil
}
