/*
 * Mogger Music - now-playing cards
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 * Fonts: Unbounded, Outfit, Noto Sans Devanagari (SIL Open Font License, see fonts/OFL.txt).
 */

package thumb

import (
	"embed"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed fonts/*.ttf
var fontFiles embed.FS

// Font styles used on the cards.
const (
	Display  = "Unbounded-ExtraBold.ttf" // brand, badges
	Heavy    = "Outfit-ExtraBold.ttf"    // titles
	Semi     = "Outfit-SemiBold.ttf"     // labels
	Regular  = "Outfit-Regular.ttf"      // secondary text
	hindi    = "NotoSansDevanagari-SemiBold.ttf"
	faceDPI  = 72
	maxFaces = 64
)

var (
	fontMu   sync.Mutex
	parsed   = map[string]*opentype.Font{}
	faces    = map[faceKey]font.Face{}
	fontErrs = map[string]error{}
)

type faceKey struct {
	name string
	size float64
}

func loadFont(name string) (*opentype.Font, error) {
	if f, ok := parsed[name]; ok {
		return f, nil
	}
	if err, ok := fontErrs[name]; ok {
		return nil, err
	}
	data, err := fontFiles.ReadFile("fonts/" + name)
	if err == nil {
		var f *opentype.Font
		if f, err = opentype.Parse(data); err == nil {
			parsed[name] = f
			return f, nil
		}
	}
	fontErrs[name] = err
	return nil, err
}

func face(name string, size float64) font.Face {
	key := faceKey{name, size}
	if f, ok := faces[key]; ok {
		return f
	}
	f, err := loadFont(name)
	if err != nil {
		return nil
	}
	ff, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: faceDPI, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	if len(faces) > maxFaces {
		faces = map[faceKey]font.Face{}
	}
	faces[key] = ff
	return ff
}

// stack returns the face for a style plus fallbacks for characters it lacks
// (Hindi titles, symbols). Characters no font has are skipped.
func stack(name string, size float64) []font.Face {
	out := make([]font.Face, 0, 3)
	for _, n := range []string{name, Semi, hindi} {
		if f := face(n, size); f != nil {
			out = append(out, f)
		}
	}
	return out
}
