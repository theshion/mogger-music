/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package bot

import (
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/downloader"
	"ashokshau/tgmusic/internal/ui"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"strconv"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func createPlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(c, "<b>new playlist</b>\n<code>/createplaylist late night vibes</code>", replyOpts)
		return err
	}

	userPlaylists, err := db.Instance.GetUserPlaylists(userID)
	if err != nil {
		_, err = m.ReplyText(c, "couldn't load your playlists, try later", nil)
		return err
	}

	if len(userPlaylists) >= 10 {
		_, _ = m.ReplyText(c, "10 playlists max · /deleteplaylist makes room", nil)
		return td.EndGroups
	}

	if len([]rune(args)) > 40 {
		args = string([]rune(args)[:40])
	}

	playlistID, err := db.Instance.CreatePlaylist(args, userID)
	if err != nil {
		_, err = m.ReplyText(c, fmt.Sprintf("couldn't create it: %s", err.Error()), nil)
		return err
	}

	_, err = m.ReplyText(
		c,
		fmt.Sprintf(
			"✓  <b>%s</b> is ready\nid: <code>%s</code>\n<i>tap + save on the player, or /addtoplaylist</i>",
			html.EscapeString(args),
			playlistID,
		),
		replyOpts,
	)

	return td.EndGroups
}

func deletePlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(
			c,
			"<code>/deleteplaylist playlist id</code>",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlist, err := db.Instance.GetPlaylist(args)
	if err != nil {
		_, err := m.ReplyText(
			c,
			"playlist not found · /myplaylists shows your ids",
			nil,
		)
		return err
	}

	if playlist.UserID != userID {
		_, err := m.ReplyText(
			c,
			"that's not your playlist",
			nil,
		)
		return err
	}

	err = db.Instance.DeletePlaylist(args, userID)
	if err != nil {
		_, err := m.ReplyText(
			c,
			fmt.Sprintf("couldn't delete it: %s", err.Error()),
			nil,
		)
		return err
	}

	_, err = m.ReplyText(
		c,
		fmt.Sprintf("<b>%s</b> is gone", html.EscapeString(playlist.Name)),
		&td.SendMessageOpts{ParseMode: "HTML"},
	)

	return err
}
func addToPlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := strings.SplitN(Args(m), " ", 2)
	if len(args) != 2 {
		_, err := m.ReplyText(
			c,
			"<code>/addtoplaylist playlist id song url</code>",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlistID := args[0]
	songURL := args[1]

	playlist, err := db.Instance.GetPlaylist(playlistID)
	if err != nil {
		_, err := m.ReplyText(
			c,
			"playlist not found · /myplaylists shows your ids",
			nil,
		)
		return err
	}

	if playlist.UserID != userID {
		_, err := m.ReplyText(
			c,
			"You can only modify playlists that you created.",
			nil,
		)
		return err
	}

	wrapper := downloader.NewDlWrapper(songURL)
	if !wrapper.IsValid() {
		_, err := m.ReplyText(
			c,
			"The provided URL is invalid or the platform is not supported.",
			nil,
		)
		return err
	}

	trackInfo, err := wrapper.GetInfo()
	if err != nil {
		_, err := m.ReplyText(
			c,
			fmt.Sprintf("couldn't get that track: %s", err.Error()),
			nil,
		)
		return err
	}

	if trackInfo.Results == nil || len(trackInfo.Results) == 0 {
		_, err := m.ReplyText(
			c,
			"No playable tracks were found for the provided link.",
			nil,
		)
		return err
	}

	song := db.Song{
		URL:      trackInfo.Results[0].Url,
		Name:     trackInfo.Results[0].Title,
		TrackID:  trackInfo.Results[0].Id,
		Duration: trackInfo.Results[0].Duration,
		Platform: trackInfo.Results[0].Platform,
	}

	err = db.Instance.AddSongToPlaylist(playlistID, song)
	if err != nil {
		_, err := m.ReplyText(
			c,
			fmt.Sprintf("couldn't add it: %s", err.Error()),
			nil,
		)
		return err
	}

	_, err = m.ReplyText(
		c,
		fmt.Sprintf(
			"Track <b>%s</b> has been added to playlist <b>%s</b>.",
			song.Name,
			playlist.Name,
		),
		replyOpts,
	)

	return err
}

func removeFromPlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := strings.SplitN(Args(m), " ", 2)
	if len(args) != 2 {
		_, err := m.ReplyText(
			c,
			"<code>/removefromplaylist playlist id song number or url</code>",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlistID := args[0]
	songIdentifier := args[1]

	playlist, err := db.Instance.GetPlaylist(playlistID)
	if err != nil {
		_, err = m.ReplyText(c, "playlist not found", nil)
		return err
	}

	if playlist.UserID != userID {
		_, err = m.ReplyText(c, "that's not your playlist", nil)
		return err
	}

	songIndex, err := strconv.Atoi(songIdentifier)
	var trackID string

	if err == nil {
		if songIndex < 1 || songIndex > len(playlist.Songs) {
			_, err := m.ReplyText(c, "that song number doesn't exist", nil)
			return err
		}
		trackID = playlist.Songs[songIndex-1].TrackID
	} else {
		for _, song := range playlist.Songs {
			if song.URL == songIdentifier || song.TrackID == songIdentifier {
				trackID = song.TrackID
				break
			}
		}
	}

	if trackID == "" {
		_, err = m.ReplyText(c, "that song isn't in there", nil)
		return err
	}

	err = db.Instance.RemoveSongFromPlaylist(playlistID, trackID)
	if err != nil {
		_, err = m.ReplyText(c, fmt.Sprintf("couldn't remove it: %s", err.Error()), nil)
		return err
	}

	_, err = m.ReplyText(c, fmt.Sprintf("removed from '%s'", playlist.Name), nil)
	return err
}

func playlistInfoHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(
			c,
			"<code>/playlistinfo playlist id</code>",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlist, err := db.Instance.GetPlaylist(args)
	if err != nil {
		_, err = m.ReplyText(c, "playlist not found", nil)
		return err
	}

	ownerName := "unknown"
	if owner, err := c.GetUser(playlist.UserID); err == nil && owner != nil {
		ownerName = owner.FirstName
	}

	var b strings.Builder
	fmt.Fprintf(&b, "<h3>%s</h3>\n<p>by %s · %d songs · <code>/play %s</code></p>\n",
		ui.Esc(playlist.Name), ui.Esc(ownerName), len(playlist.Songs), ui.Esc(playlist.ID))
	if len(playlist.Songs) > 0 {
		b.WriteString("<details open><summary>songs</summary><table bordered striped>")
		for i, song := range playlist.Songs {
			if i == 100 { // longer tables no longer fit one message
				fmt.Fprintf(&b, "<tr><td></td><td>…and %d more</td><td></td></tr>", len(playlist.Songs)-i)
				break
			}
			name := ui.Esc(ui.Short(utils.CleanTitle(song.Name), 60))
			if strings.HasPrefix(song.URL, "http") {
				name = fmt.Sprintf("<a href=\"%s\">%s</a>", ui.Esc(song.URL), name)
			}
			fmt.Fprintf(&b, "<tr><td>%d</td><td>%s</td><td>%s</td></tr>", i+1, name, ui.Dur(song.Duration))
		}
		b.WriteString("</table></details>")
	}
	_, err = m.ReplyRichMessage(c, &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: b.String()}}, nil)
	return err
}

func myPlaylistsHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)
	_, err := m.ReplyText(c, playlistsText(m.SenderID()), replyOpts)
	return err
}

// playlistsText lists someone's playlists with the ids to play them.
func playlistsText(userID int64) string {
	playlists, err := db.Instance.GetUserPlaylists(userID)
	if err != nil {
		return "couldn't load your playlists rn, try again in a bit"
	}
	if len(playlists) == 0 {
		return "<b>no playlists yet</b>\n\n<blockquote>tap <b>+ save</b> on the player while a song you like is on\nor <code>/createplaylist late night</code></blockquote>"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<b>your playlists</b> · %d\n\n<blockquote>", len(playlists))
	for i, p := range playlists {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "<b>%s</b> · %d songs\n<code>/play %s</code>", ui.Esc(ui.Short(p.Name, 30)), len(p.Songs), ui.Esc(p.ID))
	}
	b.WriteString("</blockquote>\n<i>tap a line to copy it, then send it in your group</i>")
	return b.String()
}
