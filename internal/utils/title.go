/*
 * Mogger Music - song titles
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 */

package utils

import (
	"regexp"
	"strings"
	"unicode"
)

const titleNoise = `official|lyrics?|lyrical|audio|video|visuali[sz]er|full song|hd|hq|4k|8k|1080p|720p|60fps|jukebox|from\s+["“'].*|from the .*`

var (
	noiseBracket = regexp.MustCompile(`(?i)\s*[(\[【][^()\[\]【】]*\b(?:` + titleNoise + `)(?:\b[^()\[\]【】]*)?[)\]】]`)
	noisePrefix  = regexp.MustCompile(`(?i)^\s*(?:(?:official|full|lyrical|lyric|music|video|audio|song)\s*)+[:\-–—]\s*`)
	noiseTail    = regexp.MustCompile(`(?i)(?:[\s\-–—:,]+(?:official|full|lyrical|lyrics?|music video|video song|video|audio|full song|hd|hq|4k|8k|visuali[sz]er))+\s*$`)
	titleSplit   = regexp.MustCompile(`\s*(?:[|｜•]|//)\s*`)
	manySpaces   = regexp.MustCompile(`\s+`)
)

// CleanTitle keeps the song name of an upload title and drops the label's extras:
//
//	"LYRICAL: Kesariya - Brahmāstra | Ranbir Kapoor | Pritam" -> "Kesariya - Brahmāstra"
//	"Excuses (Official Video) [4K]"                          -> "Excuses"
//
// Remix, slowed, live and cover notes stay, they say which version it is.
func CleanTitle(title string) string {
	original := strings.TrimSpace(manySpaces.ReplaceAllString(title, " "))
	s := noiseBracket.ReplaceAllString(original, "")
	for _, part := range titleSplit.Split(s, -1) {
		part = noisePrefix.ReplaceAllString(part, "")
		if cut := noiseTail.ReplaceAllString(part, ""); letters(cut) >= 2 {
			part = cut
		}
		part = strings.Trim(part, " -–—:,")
		if letters(part) >= 2 {
			return part
		}
	}
	return original
}

func letters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}
