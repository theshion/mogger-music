package calls

import (
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/ntgcalls"
	"fmt"
)

func (c *TelegramCalls) setPlayedTimeOffset(chatID int64, offset uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.timeOffsets[chatID] = offset
}

func (c *TelegramCalls) getPlayedTimeOffset(chatID int64) uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.timeOffsets[chatID]
}

func (c *TelegramCalls) clearPlayedTimeOffset(chatID int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.timeOffsets, chatID)
}

// PlayedTime is the position in the song, in seconds.
func (c *TelegramCalls) PlayedTime(chatId int64) (uint64, error) {
	t, err := c.playedTime(chatId)
	if err != nil {
		logger.Warn("Failed to get played time", "error", err, "chat", chatId)
	}
	return t, err
}

func (c *TelegramCalls) playedTime(chatId int64) (uint64, error) {
	acc, _, err := c.GetAccount(chatId)
	if err != nil {
		return 0, err
	}
	elapsed, err := acc.binding.Time(chatId, ntgcalls.CaptureStream)
	if err != nil {
		return 0, fmt.Errorf("failed to get played time: %w", err)
	}
	// With speed or an effect on, one real second is not one second of the song.
	return uint64(float64(elapsed)*fx.Get(chatId).Tempo()) + c.getPlayedTimeOffset(chatId), nil
}
