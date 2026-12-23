package utils

import (
	"ashokshau/tgmusic/internal/fx"
	"strings"
	"testing"
	"unicode"

	"github.com/AshokShau/gotdbot"
)

// checkKeyboard fails on anything Telegram rejects or a phone would cut off, and
// returns the callbacks of a keyboard.
func checkKeyboard(t *testing.T, name string, kb *gotdbot.ReplyMarkupInlineKeyboard) map[string]string {
	t.Helper()
	seen := map[string]string{}
	for _, row := range kb.Rows {
		if len(row) == 0 || len(row) > 5 {
			t.Errorf("%s: a row has %d buttons", name, len(row))
		}
		for _, b := range row {
			if n := len([]rune(b.Text)); b.Text == "" || (len(row) >= 3 && n > 11) || (len(row) == 2 && n > 18) {
				t.Errorf("%s: label %q doesn't fit a row of %d", name, b.Text, len(row))
			}
			if first := strings.IndexFunc(b.Text, unicode.IsLetter); first >= 0 && unicode.IsLower([]rune(b.Text[first:])[0]) && !unicode.IsDigit([]rune(b.Text)[0]) {
				t.Errorf("%s: %q starts with a small letter", name, b.Text)
			}
			for _, r := range b.Text {
				if r >= 0x1F000 || r == 0xFE0F || r == 0x20E3 {
					t.Errorf("%s: emoji in %q", name, b.Text)
				}
			}
			c, ok := b.Type.(*gotdbot.InlineKeyboardButtonTypeCallback)
			if !ok {
				continue
			}
			data := string(c.Data)
			if len(data) == 0 || len(data) > 64 {
				t.Errorf("%s: callback data %q", name, data)
			}
			seen[data] = b.Text
		}
	}
	return seen
}

func TestKeyboards(t *testing.T) {
	base := []string{"play_replay", "play_back", "play_fwd", "play_skip", "play_loop", "play_queue", "play_lyrics", "play_add_to_list", "play_stop", "play_time"}
	for mode, extra := range map[string]string{"play": "play_pause", "pause": "play_resume", "mute": "play_unmute"} {
		for _, on := range []bool{false, true} {
			got := checkKeyboard(t, mode, PlayerButtons(Player{Mode: mode, Looping: on, Sound: on, Progress: "1:12:04  ▰▰▰▱▱▱▱▱▱▱  4:28:10"}))
			for _, want := range append(base, extra) {
				if got[want] == "" {
					t.Errorf("%s: no %s button", mode, want)
				}
			}
		}
	}
	if len(PlayerButtons(Player{}).Rows) != 1 {
		t.Error("an idle panel only has close")
	}
	for _, p := range append([]fx.Preset{{}}, fx.Presets...) {
		got := checkKeyboard(t, "sound", SoundButtons(fx.Settings{Preset: p.Key, Speed: 1.25, Volume: 200}, false))
		if p.Key != "" && !strings.HasPrefix(got["fx_set_"+p.Key], "✓") {
			t.Errorf("%s isn't marked as on", p.Key)
		}
	}
	checkKeyboard(t, "settings", SettingsKeyboard(SettingsView{CardStyle: "cinema", CleanMinutes: 7, ControlAdmins: true}))
	checkKeyboard(t, "queue", QueueButtons(1, 12, 111, true))
	checkKeyboard(t, "queue empty", QueueButtons(0, 1, 0, false))
	if got := checkKeyboard(t, "picks", PickButtons("0123456789ab", 10)); got["pick_0123456789ab_9"] != "10" {
		t.Errorf("picks: %v", got)
	}
	checkKeyboard(t, "chart", ChartButtons("week"))
	checkKeyboard(t, "help", HelpMenuKeyboard(true))
	checkKeyboard(t, "home", HomeKeyboard("bot"))
	checkKeyboard(t, "setup", SetupKeyboard("bot"))
	checkKeyboard(t, "back", BackHelpMenuKeyboard())
	checkKeyboard(t, "queued", QueueMarkup(strings.Repeat("x", 90)))
	if got := EndedButtons().Rows[0][0].Text; got != "↺ Play it again" {
		t.Errorf("ended button: %q", got)
	}
}
