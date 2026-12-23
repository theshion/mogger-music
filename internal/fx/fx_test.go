package fx

import (
	"bytes"
	"encoding/binary"
	"math"
	"os/exec"
	"strings"
	"testing"
)

func TestFind(t *testing.T) {
	for in, want := range map[string]string{"bass": "bass", " Bass Boost ": "bass", "8D": "8d", "reverb": "slowed", "nope": "", "": ""} {
		if p, ok := Find(in); p.Key != want || ok != (want != "") {
			t.Errorf("Find(%q) = %q %v", in, p.Key, ok)
		}
	}
}

func TestSettings(t *testing.T) {
	var s Settings
	if !s.Default() || s.Tempo() != 1 || s.Label() != "" || s.VideoFilter() != "" {
		t.Fatalf("zero value must be neutral: %+v %q", s, s.Label())
	}
	s = Settings{Preset: "nightcore", Speed: 1.25, Volume: 80}
	if got := s.Tempo(); math.Abs(got-1.5) > 1e-9 {
		t.Errorf("tempo = %v", got)
	}
	if got := s.Label(); got != "Nightcore · 1.25x · Vol 80%" {
		t.Errorf("label = %q", got)
	}
	Set(-1, s)
	EndSession(-1)
	if got := Get(-1); got != (Settings{Volume: 80}) {
		t.Errorf("after the session: %+v", got)
	}
	if v := (Settings{Speed: 9, Volume: 999}); v.SpeedValue() != MaxSpeed || v.VolumeValue() != MaxVolume {
		t.Error("dials must be clamped")
	}
}

// Every chain must survive ntgcalls' shell-like parsing and really run in ffmpeg,
// change the length by the tempo we promise, and never clip.
func TestChainsInFFmpeg(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	all := []Settings{{}, {Speed: 0.5}, {Speed: 2}, {Volume: 200}, {Volume: 10}}
	for _, p := range Presets {
		all = append(all, Settings{Preset: p.Key}, Settings{Preset: p.Key, Speed: 1.25, Volume: 200})
	}
	const secs = 12.0
	for _, s := range all {
		f := s.AudioFilter()
		if strings.ContainsAny(f, "|&;<>(){}*$ \"'`\\") {
			t.Errorf("%+v: unsafe character in %q", s, f)
		}
		cmd := exec.Command("ffmpeg", "-nostdin", "-v", "error",
			"-f", "lavfi", "-i", "aevalsrc=1.3*sin(110*2*PI*t)+0.4*sin(3000*2*PI*t)|1.3*sin(110*2*PI*t)-0.4*sin(2500*2*PI*t):s=44100:d=12",
			"-af", f, "-f", "s16le", "-ac", "2", "-ar", "48000", "pipe:1")
		var errb bytes.Buffer
		cmd.Stderr = &errb
		out, err := cmd.Output()
		if err != nil {
			t.Errorf("%+v: %v %s", s, err, errb.String())
			continue
		}
		got := float64(len(out)) / 4 / 48000
		if want := secs / s.Tempo(); math.Abs(got-want) > 0.6 {
			t.Errorf("%+v: %.2fs, want %.2fs", s, got, want)
		}
		clipped, peak := 0, 0
		for i := 0; i+1 < len(out); i += 2 {
			v := int(int16(binary.LittleEndian.Uint16(out[i:])))
			if v < 0 {
				v = -v
			}
			peak = max(peak, v)
			if v >= 32767 {
				clipped++
			}
		}
		if clipped > 0 || peak < 500 {
			t.Errorf("%+v: %d clipped samples, peak %d", s, clipped, peak)
		}
	}
}

// ffmpeg filter names are lower-case; the effect names people see are not.
func TestNames(t *testing.T) {
	for _, p := range Presets {
		if p.Name[0] >= 'a' && p.Name[0] <= 'z' {
			t.Errorf("%s: name %q starts with a small letter", p.Key, p.Name)
		}
		s := Settings{Preset: p.Key, Speed: 1.5, Volume: 150}
		for _, chain := range []string{s.AudioFilter(), s.VideoFilter()} {
			for _, f := range strings.Split(chain, ",") {
				if f != "" && (f[0] < 'a' || f[0] > 'z') {
					t.Errorf("%s: filter %q", p.Key, f)
				}
			}
		}
	}
}
