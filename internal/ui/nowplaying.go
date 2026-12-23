/*
 * Mogger Music - the now-playing message
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package ui

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/messaging"
	"ashokshau/tgmusic/internal/thumb"
	"ashokshau/tgmusic/internal/utils"
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	td "github.com/AshokShau/gotdbot"
)

// CardsEnabled turns the picture off (NOW_PLAYING_CARD=false) for very small servers.
var CardsEnabled = config.NowPlayingCards

// Card renders the player picture for a track in the group's style and returns its path.
func Card(chatID int64, t *utils.PlayerCache, status string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cover := t.Thumbnail
	if t.Platform == utils.Telegram || t.Platform == utils.DirectLink {
		cover = "" // Telegram files have no fetchable artwork
	}
	path, err := thumb.Generate(ctx, thumb.Card{
		Title:     TrackName(t),
		Artist:    t.Channel,
		Views:     t.Views,
		Duration:  t.Duration,
		Requester: t.User,
		Platform:  t.Platform,
		CoverURL:  cover,
		IsVideo:   t.IsVideo,
		Status:    cardStatus(status),
		Style:     cardStyle(chatID),
		AudioPath: t.FilePath,
	}, filepath.Join(config.DownloadsDir, "cards"))
	if err != nil {
		return "", err
	}
	return filepath.Abs(path)
}

func cardStyle(chatID int64) string {
	if db.Instance == nil {
		return thumb.StyleVinyl
	}
	return db.Instance.GetCardStyle(chatID)
}

// TrackName is the title people see: no "Official Video", no cast list, no file ending.
func TrackName(t *utils.PlayerCache) string {
	if t.Platform == utils.Telegram || t.Platform == utils.DirectLink {
		return prettyFileName(t.Name)
	}
	return utils.CleanTitle(t.Name)
}

// prettyFileName turns "my_song-final.mp3" into "my song-final".
func prettyFileName(name string) string {
	if ext := filepath.Ext(name); len(ext) >= 2 && len(ext) <= 5 {
		name = strings.TrimSuffix(name, ext)
	}
	return utils.Cap(strings.TrimSpace(strings.ReplaceAll(name, "_", " ")))
}

func cardStatus(status string) string {
	switch status {
	case Paused:
		return "PAUSED"
	case Muted:
		return "MUTED"
	}
	return ""
}

// NowPlayingMessage replaces the progress message with the player: the card picture
// with the caption and controls, or the caption alone if the picture can't be made.
// The previous player disappears, so a group never has two. Silent playback just
// removes the progress message.
func NowPlayingMessage(c *td.Client, progress *td.Message, chatID int64, t *utils.PlayerCache, explicitSilent bool) error {
	if progress != nil && progress.Id != 0 && progress.ChatId != 0 {
		chatID = progress.ChatId
	}
	removeProgress := func() {
		if progress != nil && progress.Id != 0 {
			_ = c.DeleteMessages(progress.ChatId, []int64{progress.Id}, &td.DeleteMessagesOpts{Revoke: true})
		}
	}
	if messaging.Silent(chatID, explicitSilent) {
		removeProgress()
		RemovePanel(c, chatID)
		return nil
	}

	if CardsEnabled {
		path, err := Card(chatID, t, Playing)
		if cache.ChatCache.GetPlayingTrack(chatID) != t { // skipped while the card was drawn
			removeProgress()
			return nil
		}
		if err == nil {
			var sent *td.Message
			sent, err = c.SendPhoto(chatID, &td.InputFileLocal{Path: path}, &td.SendPhotoOpts{
				Caption: NowPlaying(chatID, t, Playing, ""), ParseMode: "HTML", ReplyMarkup: Buttons(chatID, "play"),
			})
			if err == nil {
				removeProgress()
				if sent != nil {
					OpenPanel(c, chatID, sent.Id, "play")
				}
				return nil
			}
		}
		slog.Info("[nowplaying] card failed", "error", err)
	}

	caption := NowPlaying(chatID, t, Playing, "")
	if progress == nil || progress.Id == 0 {
		sent, err := c.SendMessage(chatID, caption, &td.SendMessageOpts{
			ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: Buttons(chatID, "play"),
		})
		if err == nil && sent != nil {
			OpenPanel(c, chatID, sent.Id, "play")
		}
		return err
	}
	_, err := progress.EditText(c, caption, &td.EditMessageTextOpts{
		ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: Buttons(chatID, "play"),
	})
	if err == nil {
		OpenPanel(c, chatID, progress.Id, "play")
	}
	return err
}

// EditPanel updates a player message, whether it is a card (caption) or plain text.
func EditPanel(c *td.Client, chatID, messageID int64, text string, markup td.ReplyMarkup) error {
	_, err := c.EditMessageCaption(chatID, messageID, text, &td.EditMessageCaptionOpts{
		ParseMode: "HTML", ReplyMarkup: markup,
	})
	if err == nil {
		return nil
	}
	_, err = c.EditMessageText(chatID, messageID, text, &td.EditMessageTextOpts{
		ParseMode: "HTML", ReplyMarkup: markup, DisableWebPagePreview: true,
	})
	return err
}

// Repost sends the player again at the bottom of the chat and removes the old one.
func Repost(c *td.Client, chatID int64, t *utils.PlayerCache) error {
	mode := PanelMode(chatID)
	opts := func() (string, *td.ReplyMarkupInlineKeyboard) {
		return NowPlaying(chatID, t, statusFor(mode), ""), Buttons(chatID, mode)
	}
	if CardsEnabled {
		path, err := Card(chatID, t, statusFor(mode))
		if err == nil {
			caption, buttons := opts()
			var sent *td.Message
			sent, err = c.SendPhoto(chatID, &td.InputFileLocal{Path: path}, &td.SendPhotoOpts{Caption: caption, ParseMode: "HTML", ReplyMarkup: buttons})
			if err == nil {
				if sent != nil {
					OpenPanel(c, chatID, sent.Id, mode)
				}
				return nil
			}
		}
		slog.Info("[nowplaying] card failed", "error", err)
	}
	caption, buttons := opts()
	sent, err := c.SendMessage(chatID, caption, &td.SendMessageOpts{ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: buttons})
	if err == nil && sent != nil {
		OpenPanel(c, chatID, sent.Id, mode)
	}
	return err
}
