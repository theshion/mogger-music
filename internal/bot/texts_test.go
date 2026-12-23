package bot

import (
	"ashokshau/tgmusic/internal/fx"
	"ashokshau/tgmusic/internal/utils"
	"html"
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"ashokshau/tgmusic/internal/thumb"
	td "github.com/AshokShau/gotdbot"
)

func balanced(t *testing.T, text string) {
	t.Helper()
	var open []string
	for _, m := range regexp.MustCompile(`<(/?)([a-z0-9]+)[^>]*?(/?)>`).FindAllStringSubmatch(text, -1) {
		switch {
		case m[3] == "/":
		case m[1] == "":
			open = append(open, m[2])
		case len(open) == 0 || open[len(open)-1] != m[2]:
			t.Fatalf("tag </%s> closes nothing in:\n%s", m[2], text)
		default:
			open = open[:len(open)-1]
		}
	}
	if len(open) > 0 {
		t.Fatalf("unclosed %v in:\n%s", open, text)
	}
}

// Everything the bot tells people to type or tap must exist.
func TestHelpMatchesCommands(t *testing.T) {
	load, err := os.ReadFile("load.go")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, m := range regexp.MustCompile(`(OnCommand|register)\("(\w+)"`).FindAllStringSubmatch(string(load), -1) {
		name := strings.ToLower(m[2])
		known[name] = true
		if m[1] == "register" {
			known["s"+name] = true
		}
	}
	check := func(where, text string) {
		for _, m := range regexp.MustCompile(`(?:^|[\s>(])/([a-z_]+)`).FindAllStringSubmatch(text, -1) {
			if !known[m[1]] {
				t.Errorf("%s mentions /%s, which doesn't exist", where, m[1])
			}
		}
	}
	for key, page := range helpPages {
		if page.title == "" {
			t.Errorf("%s has no title", key)
		}
	}
	texts := map[string]string{"commands": commandsText, "setup": setupText, "home": welcomeText("<x>", "Bot & co")}
	for key, page := range helpPages {
		texts[key] = page.html()
	}
	for key, text := range texts {
		balanced(t, text)
		check(key, text)
		for _, line := range strings.FieldsFunc(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(strings.ReplaceAll(text, "</code>", "\n"), ""), func(r rune) bool { return r == '\n' }) {
			if line = strings.TrimSpace(line); line != "" && unicode.IsLower([]rune(line)[0]) && line[0] != 'x' {
				t.Errorf("%s: small letter: %q", key, line)
			}
		}
		plain := html.UnescapeString(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(text, ""))
		if n := len([]rune(plain)); n > 1000 {
			t.Errorf("%s: %d characters, a caption holds 1024", key, n)
		}
	}
	for _, list := range [][]td.BotCommand{groupCommands, privateCommands} {
		for _, c := range list {
			if !known[c.Command] || len(c.Description) > 40 || unicode.IsLower(rune(c.Description[0])) {
				t.Errorf("menu entry /%s: missing or too long", c.Command)
			}
		}
	}
	for key, text := range settingInfo {
		if n := len([]rune(text)); n > 200 {
			t.Errorf("%s: popup has %d characters", key, n)
		}
	}
	for _, row := range utils.SettingsKeyboard(utils.SettingsView{}).Rows {
		for _, b := range row {
			data := string(b.Type.(*td.InlineKeyboardButtonTypeCallback).Data)
			key := strings.TrimPrefix(strings.TrimPrefix(data, "settings_"), "info_")
			if strings.HasPrefix(data, "settings_") && settingInfo[key] == "" {
				t.Errorf("no handler for %s", data)
			}
		}
	}
	for _, kb := range []*td.ReplyMarkupInlineKeyboard{utils.HelpMenuKeyboard(true), utils.HomeKeyboard("b"), utils.SetupKeyboard("b"), utils.BackHelpMenuKeyboard()} {
		for _, row := range kb.Rows {
			for _, b := range row {
				c, ok := b.Type.(*td.InlineKeyboardButtonTypeCallback)
				if !ok || string(c.Data) == "vcplay_close" || string(c.Data) == "help_mine" { // needs the database
					continue
				}
				if s := menuScreen(string(c.Data), "x", "y", "z", 1); s == nil || s.text == "" || s.markup == nil {
					t.Errorf("no page for %s", c.Data)
				} else if _, err := thumb.Picture(s.title, 0, t.TempDir()); err != nil {
					t.Error(err)
				}
			}
		}
	}
}

func TestSoundStep(t *testing.T) {
	step := func(s fx.Settings, taps ...string) fx.Settings {
		for _, tap := range taps {
			s, _ = soundStep(s, tap)
		}
		return s
	}
	if got := step(fx.Settings{}, "fx_set_bass", "fx_speed_+", "fx_speed_+", "fx_vol_-"); got != (fx.Settings{Preset: "bass", Speed: 1.2, Volume: 80}) {
		t.Errorf("%+v", got)
	}
	if got := step(fx.Settings{}, "fx_speed_+", "fx_speed_-", "fx_vol_+", "fx_vol_-", "fx_set_8d", "fx_set_8d"); got != (fx.Settings{}) {
		t.Errorf("there and back: %+v", got)
	}
	low, high := fx.Settings{}, fx.Settings{}
	for range 20 {
		low, high = step(low, "fx_speed_-", "fx_vol_-"), step(high, "fx_speed_+", "fx_vol_+")
	}
	if low != (fx.Settings{Speed: fx.MinSpeed, Volume: fx.MinVolume}) || high != (fx.Settings{Speed: fx.MaxSpeed, Volume: fx.MaxVolume}) {
		t.Errorf("limits: %+v %+v", low, high)
	}
	if got := step(high, "fx_reset"); got != (fx.Settings{}) {
		t.Errorf("reset: %+v", got)
	}
}

func TestCleanSteps(t *testing.T) {
	var got []int
	for m := 0; len(got) < 6; {
		m = nextCleanStep(m)
		got = append(got, m)
	}
	if want := []int{2, 3, 5, 7, 0, 2}; !equal(got, want) {
		t.Errorf("%v", got)
	}
	if nextCleanStep(4) != 5 {
		t.Error("odd values from older versions go to the next step")
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
