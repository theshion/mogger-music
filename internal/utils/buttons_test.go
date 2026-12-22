package utils

import (
	"testing"

	"github.com/AshokShau/gotdbot"
)

func TestPlayerButtons(t *testing.T) {
	for _, mode := range []string{"play", "pause", "mute"} {
		for _, loop := range []bool{false, true} {
			kb := PlayerButtons(mode, loop)
			if len(kb.Rows) != 3 {
				t.Fatalf("%s: want 3 rows, got %d", mode, len(kb.Rows))
			}
			seen := map[string]bool{}
			for _, row := range kb.Rows {
				for _, b := range row {
					data := string(b.Type.(*gotdbot.InlineKeyboardButtonTypeCallback).Data)
					if len(data) > 64 {
						t.Fatalf("callback data too long: %s", data)
					}
					seen[data] = true
				}
			}
			for _, want := range []string{"play_back", "play_replay", "play_fwd", "play_loop", "play_skip", "play_stop", "play_queue"} {
				if !seen[want] {
					t.Fatalf("%s: missing %s", mode, want)
				}
			}
		}
	}
	if len(PlayerButtons("", false).Rows) != 1 {
		t.Fatal("idle panel should only have close")
	}
	if got := EndedButtons().Rows[0][0].Text; got != "↺ play it again" {
		t.Fatalf("ended button: %q", got)
	}
}
