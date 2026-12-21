/*
 * Mogger Music - the now-playing message
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package ui

import (
	"ashokshau/tgmusic/internal/config"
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

// Card renders the player picture for a track and returns its absolute path.
func Card(t *utils.PlayerCache, status string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cover := t.Thumbnail
	if t.Platform == utils.Telegram || t.Platform == utils.DirectLink {
		cover = "" // Telegram files have no fetchable artwork
	}
	title := t.Name
	if t.Platform == utils.Telegram || t.Platform == utils.DirectLink {
		title = prettyFileName(title)
	}
	path, err := thumb.Generate(ctx, thumb.Card{
		Title:     title,
		Artist:    t.Channel,
		Views:     t.Views,
		Duration:  t.Duration,
		Requester: t.User,
		Platform:  t.Platform,
		CoverURL:  cover,
		IsVideo:   t.IsVideo,
		Status:    cardStatus(status),
	}, filepath.Join(config.DownloadsDir, "cards"))
	if err != nil {
		return "", err
	}
	return filepath.Abs(path)
}

// prettyFileName turns "my_song-final.mp3" into "my song-final".
func prettyFileName(name string) string {
	if ext := filepath.Ext(name); len(ext) >= 2 && len(ext) <= 5 {
		name = strings.TrimSuffix(name, ext)
	}
	return strings.TrimSpace(strings.ReplaceAll(name, "_", " "))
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
// Silent playback just removes the progress message.
func NowPlayingMessage(c *td.Client, progress *td.Message, chatID int64, t *utils.PlayerCache, explicitSilent bool) error {
	caption := NowPlaying(t, Playing, "")
	if progress != nil && progress.Id != 0 && progress.ChatId != 0 {
		chatID = progress.ChatId
	}

	if CardsEnabled && !messaging.Silent(chatID, explicitSilent) {
		if path, err := Card(t, Playing); err != nil {
			slog.Info("[nowplaying] card failed", "error", err)
		} else if _, err := c.SendPhoto(chatID, &td.InputFileLocal{Path: path}, &td.SendPhotoOpts{
			Caption:     caption,
			ParseMode:   "HTML",
			ReplyMarkup: utils.ControlButtons("play"),
		}); err != nil {
			slog.Info("[nowplaying] sending card failed", "error", err)
		} else {
			if progress != nil && progress.Id != 0 {
				_ = c.DeleteMessages(progress.ChatId, []int64{progress.Id}, &td.DeleteMessagesOpts{Revoke: true})
			}
			return nil
		}
	}

	if progress == nil || progress.Id == 0 {
		_, err := messaging.Send(c, chatID, caption, &td.SendMessageOpts{
			ParseMode: "HTML", DisableWebPagePreview: true, ReplyMarkup: utils.ControlButtons("play"),
		}, explicitSilent)
		return err
	}
	_, err := messaging.FinishProgress(c, progress, caption, &td.EditMessageTextOpts{
		ReplyMarkup:           utils.ControlButtons("play"),
		ParseMode:             "HTML",
		DisableWebPagePreview: true,
	}, explicitSilent)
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
