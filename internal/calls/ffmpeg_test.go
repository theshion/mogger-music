package calls

import (
	"ashokshau/tgmusic/internal/fx"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The command goes through a shell-like expansion in ntgcalls. Run it through a real
// shell with every effect: it must yield audio, about as long as the tempo says.
func TestAudioCommandRuns(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	const chat = -4242
	defer fx.EndSession(chat)
	file := filepath.Join(t.TempDir(), "it's a $HOME (live) & more; `x`.mp3")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=f=440:d=6", file).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	settings := []fx.Settings{{}, {Speed: 2, Volume: 200}, {Speed: 0.5, Volume: 10}}
	for _, p := range fx.Presets {
		settings = append(settings, fx.Settings{Preset: p.Key, Speed: 1.25, Volume: 80})
	}
	for _, s := range settings {
		fx.Set(chat, s)
		desc := getMediaDescription(file, false, chat, "")
		var stderr strings.Builder
		cmd := exec.Command("sh", "-c", desc.Microphone.Input)
		cmd.Stderr = &stderr
		pcm, err := cmd.Output()
		if err != nil {
			t.Fatalf("%+v: %v %s\n%s", s, err, stderr.String(), desc.Microphone.Input)
		}
		seconds := float64(len(pcm)) / float64(int(desc.Microphone.SampleRate)*int(desc.Microphone.ChannelCount)*2)
		want := 6 / s.Tempo()
		if seconds < want-0.5 || seconds > want+1.5 {
			t.Errorf("%+v: %.1fs of audio, want about %.1fs", s, seconds, want)
		}
	}
}
