/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package calls

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/ntgcalls"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func getVideoDimensions(filePath string) (int, int) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height", "-of", "csv=s=x:p=0", filePath)
	out, err := cmd.Output()
	if err != nil {
		logger.Warn("[getVideoDimensions] Failed to get video dimensions (%s): %v", filePath, err)
		return 0, 0
	}
	dimensions := strings.Split(strings.TrimSpace(string(out)), "x")
	if len(dimensions) != 2 {
		logger.Warn("[getVideoDimensions] Invalid video dimensions(%s): %s", filePath, string(out))
		return 0, 0
	}

	width, _ := strconv.Atoi(dimensions[0])
	height, _ := strconv.Atoi(dimensions[1])
	return width, height
}

var urlRegex = regexp.MustCompile(`^https?://`)

// shellQuote quotes a path or link for ntgcalls, which expands the command like a shell
// (wordexp). Links come from users, so quotes, $ and backticks must stay plain text.
func shellQuote(s string) string {
	return "\"" + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`", "\n", " ", "\r", " ").Replace(s) + "\""
}

// getMediaDescription creates a media description for ntgcalls based on the provided file path, video status, and ffmpeg parameters.
func getMediaDescription(filePath string, isVideo bool, chatId int64, ffmpegParameters string) ntgcalls.MediaDescription {
	var duration int
	track := cache.ChatCache.GetPlayingTrack(chatId)
	if track != nil {
		duration = int(track.Duration)
	}

	bitrate := uint32(config.AudioBitrate)
	audioDescription := &ntgcalls.AudioDescription{
		MediaSource:  ntgcalls.MediaSourceShell,
		SampleRate:   48000,
		ChannelCount: 2,
		Bitrate:      &bitrate,
	}

	quotedPath := shellQuote(filePath)
	sound := fx.Get(chatId)
	isURL := urlRegex.MatchString(filePath)
	isLive := isURL && duration == 0

	var audioCmd strings.Builder
	audioCmd.WriteString("ffmpeg -nostdin ")
	if isLive {
		audioCmd.WriteString("-reconnect 1 -reconnect_at_eof 1 -reconnect_streamed 1 -reconnect_delay_max 2 ")
	}

	// seekFlags is an input position ("-ss 30 -to 200"); effects, speed and volume
	// come from the chat's sound settings.
	seekFlags := ffmpegParameters
	if seekFlags != "" {
		audioCmd.WriteString(seekFlags + " ")
	}
	audioCmd.WriteString("-i " + quotedPath + " -af " + sound.AudioFilter() + " ")
	audioCmd.WriteString(fmt.Sprintf(
		"-f s16le -ac %d -ar %d -v quiet pipe:1",
		audioDescription.ChannelCount,
		audioDescription.SampleRate,
	))

	audioDescription.Input = audioCmd.String()

	if !isVideo {
		return ntgcalls.MediaDescription{
			Microphone: audioDescription,
		}
	}

	originalWidth, originalHeight := getVideoDimensions(filePath)
	width := 1280
	height := 720

	if originalWidth > 0 && originalHeight > 0 {
		ratio := float64(originalWidth) / float64(originalHeight)

		newW := min(originalWidth, width)
		newH := int(float64(newW) / ratio)

		if newH > height {
			newH = height
			newW = int(float64(newH) * ratio)
		}

		if newW%2 != 0 {
			newW--
		}

		if newH%2 != 0 {
			newH--
		}

		width = newW
		height = newH
	}

	videoDescription := &ntgcalls.VideoDescription{
		MediaSource: ntgcalls.MediaSourceShell,
		Width:       int16(width),
		Height:      int16(height),
		Fps:         30,
	}

	var videoCmd strings.Builder
	videoCmd.WriteString("ffmpeg -nostdin ")
	if isLive {
		videoCmd.WriteString("-reconnect 1 -reconnect_at_eof 1 -reconnect_streamed 1 -reconnect_delay_max 2 ")
	}

	if seekFlags != "" {
		videoCmd.WriteString(seekFlags + " ")
	}
	videoCmd.WriteString("-i " + quotedPath + " ")
	videoFilter := fmt.Sprintf("scale=%d:%d", videoDescription.Width, videoDescription.Height)
	if f := sound.VideoFilter(); f != "" {
		videoFilter = f + "," + videoFilter
	}
	videoCmd.WriteString(fmt.Sprintf(
		"-f rawvideo -r %d -pix_fmt yuv420p -vf %s -v quiet pipe:1",
		videoDescription.Fps,
		videoFilter,
	))

	videoDescription.Input = videoCmd.String()

	return ntgcalls.MediaDescription{
		Microphone: audioDescription,
		Camera:     videoDescription,
	}
}
