/*
 * Mogger Music - sound effects, speed and volume
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * Turns a chat's sound settings into one ffmpeg audio filter chain. The chain is part
 * of a command line that ntgcalls expands like a shell, so it must never contain
 * | & ; < > ( ) { } * $ or spaces (that is why echoes are chained, not "a|b" lists).
 */

package fx

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Preset is one sound effect.
type Preset struct {
	Key   string
	Name  string
	About string
	chain string
	rate  float64 // resampling factor: changes speed and pitch together (1 = off)
}

// Presets in the order the panel shows them.
var Presets = []Preset{
	{Key: "bass", Name: "bass", About: "heavier low end",
		chain: "bass=g=9:f=100:w=0.7"},
	{Key: "slowed", Name: "slowed", About: "slower and deeper, with reverb",
		chain: "aecho=0.8:0.85:55:0.32,aecho=0.8:0.9:97:0.22", rate: 0.86},
	{Key: "nightcore", Name: "nightcore", About: "faster and higher",
		chain: "treble=g=1.5", rate: 1.2},
	{Key: "8d", Name: "8d", About: "the song circles around you (headphones)",
		chain: "apulsator=hz=0.1:amount=0.9"},
	{Key: "lofi", Name: "lofi", About: "warm, soft, a bit slower",
		chain: "highpass=f=110,lowpass=f=4200,aecho=0.8:0.7:38:0.16", rate: 0.95},
	{Key: "concert", Name: "concert", About: "big hall echo",
		chain: "extrastereo=m=1.4,aecho=0.8:0.88:70:0.35,aecho=0.8:0.8:130:0.2"},
	{Key: "karaoke", Name: "karaoke", About: "turns the singer down",
		chain: "stereotools=mlev=0.04:slev=1.35"},
	{Key: "crisp", Name: "crisp", About: "clearer voices and highs",
		chain: "treble=g=5:f=4500,bass=g=2:f=90"},
	{Key: "soft", Name: "soft", About: "evens out loud and quiet, for late nights",
		chain: "acompressor=threshold=0.09:ratio=6:attack=15:release=220:makeup=2,lowpass=f=9000"},
}

// Limits for the two dials.
const (
	MinSpeed, MaxSpeed   = 0.5, 2.0
	MinVolume, MaxVolume = 10, 200
)

// Settings is the sound of one chat. The zero value is "as recorded".
type Settings struct {
	Preset string
	Speed  float64 // 0 = 1.0
	Volume int     // percent, 0 = 100
}

// Find returns a preset by key or name ("bass", "bass boost", "8D").
func Find(name string) (Preset, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, p := range Presets {
		if name == p.Key || name == p.Name {
			return p, true
		}
	}
	switch name {
	case "slow", "slowed+reverb", "slowed reverb", "reverb":
		return Find("slowed")
	case "nc", "fast":
		return Find("nightcore")
	case "vocal", "instrumental":
		return Find("karaoke")
	case "bass boost", "bassboost", "bass-boost":
		return Find("bass")
	}
	return Preset{}, false
}

func (s Settings) preset() Preset {
	p, _ := Find(s.Preset)
	if p.rate == 0 {
		p.rate = 1
	}
	return p
}

// SpeedValue is the speed dial with its default filled in.
func (s Settings) SpeedValue() float64 {
	if s.Speed == 0 {
		return 1
	}
	return min(max(s.Speed, MinSpeed), MaxSpeed)
}

// VolumeValue is the volume dial with its default filled in.
func (s Settings) VolumeValue() int {
	if s.Volume == 0 {
		return 100
	}
	return min(max(s.Volume, MinVolume), MaxVolume)
}

// Tempo is how many seconds of the song play in one real second.
func (s Settings) Tempo() float64 { return s.SpeedValue() * s.preset().rate }

// Default reports whether the song plays exactly as recorded.
func (s Settings) Default() bool {
	return s.preset().Key == "" && s.SpeedValue() == 1 && s.VolumeValue() == 100
}

// Label describes the active changes, e.g. "nightcore · 1.25x · vol 80%", or "".
func (s Settings) Label() string {
	var parts []string
	if p := s.preset(); p.Key != "" {
		parts = append(parts, p.Name)
	}
	if v := s.SpeedValue(); v != 1 {
		parts = append(parts, SpeedText(v))
	}
	if v := s.VolumeValue(); v != 100 {
		parts = append(parts, fmt.Sprintf("vol %d%%", v))
	}
	return strings.Join(parts, " · ")
}

// SpeedText is 1x, 1.25x, 0.9x.
func SpeedText(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) + "x"
}

// AudioFilter is the whole -af chain:
//   - aresample async=1 fills tiny timestamp gaps that otherwise click or stutter;
//   - the effect, then the speed dial (atempo keeps the pitch);
//   - volume leaves ~1.5 dB of headroom: loud masters decode above 0 dBFS and crackle
//     when cut to 16-bit;
//   - alimiter catches the peaks that are left instead of hard-clipping them.
func (s Settings) AudioFilter() string {
	parts := []string{"aresample=48000:async=1:first_pts=0"}
	p := s.preset()
	if p.rate != 1 {
		parts = append(parts, fmt.Sprintf("asetrate=%d", int(math.Round(48000*p.rate))), "aresample=48000")
	}
	if p.chain != "" {
		parts = append(parts, p.chain)
	}
	if v := s.SpeedValue(); v != 1 {
		parts = append(parts, "atempo="+strconv.FormatFloat(v, 'f', 2, 64))
	}
	gain := 0.85 * float64(s.VolumeValue()) / 100
	parts = append(parts, "volume="+strconv.FormatFloat(gain, 'f', 3, 64),
		"alimiter=limit=0.95:attack=5:release=50:level=disabled")
	return strings.Join(parts, ",")
}

// VideoFilter keeps the picture in step with the sound, or "" at normal tempo.
func (s Settings) VideoFilter() string {
	if t := s.Tempo(); t != 1 {
		return "setpts=PTS/" + strconv.FormatFloat(t, 'f', 4, 64)
	}
	return ""
}

// ---------------------------------------------------------------- per chat

var (
	mu    sync.RWMutex
	chats = map[int64]Settings{}
)

// Get returns a chat's sound settings.
func Get(chatID int64) Settings {
	mu.RLock()
	defer mu.RUnlock()
	return chats[chatID]
}

// Set stores a chat's sound settings.
func Set(chatID int64, s Settings) {
	mu.Lock()
	defer mu.Unlock()
	if s.Default() {
		delete(chats, chatID)
		return
	}
	chats[chatID] = s
}

// EndSession drops the effect and the speed but keeps the volume the group likes.
func EndSession(chatID int64) {
	s := Get(chatID)
	Set(chatID, Settings{Volume: s.Volume})
}
