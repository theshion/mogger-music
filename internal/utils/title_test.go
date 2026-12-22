package utils

import "testing"

func TestCleanTitle(t *testing.T) {
	for in, want := range map[string]string{
		"Kesariya - Brahmāstra | Ranbir Kapoor | Alia Bhatt":     "Kesariya - Brahmāstra",
		"LYRICAL: Tum Hi Ho | Aashiqui 2":                        "Tum Hi Ho",
		"Excuses (Official Video) [4K]":                          "Excuses",
		"Full Video: Ghungroo Song | WAR":                        "Ghungroo Song",
		`Kesariya (From "Brahmastra")`:                           "Kesariya",
		"The Weeknd - Blinding Lights (Official Audio)":          "The Weeknd - Blinding Lights",
		"Let Me Down Slowly (Slowed + Reverb)":                   "Let Me Down Slowly (Slowed + Reverb)",
		"Pasoori (Remix) Official Music Video":                   "Pasoori (Remix)",
		"तुम ही हो - Aashiqui 2":                                 "तुम ही हो - Aashiqui 2",
		"Video Games":                                            "Video Games",
		"Lyrics":                                                 "Lyrics",
		"Video Killed The Radio Star":                            "Video Killed The Radio Star",
		"AP Dhillon - Brown Munde Official Video HD":             "AP Dhillon - Brown Munde",
		"Millionaire Song (Full Video): @YoYoHoneySingh | GLORY": "Millionaire Song: @YoYoHoneySingh",
		"Audio: Apna Bana Le | Bhediya":                          "Apna Bana Le",
		"  spaced    out  ":                                      "spaced out",
		"🔥":                                                      "🔥",
	} {
		if got := CleanTitle(in); got != want {
			t.Errorf("CleanTitle(%q) = %q, want %q", in, got, want)
		}
	}
}
