package calls

import (
	"ashokshau/tgmusic/internal/utils"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestPreload(t *testing.T) {
	p := &preloader{jobs: map[*utils.PlayerCache]*preload{}}
	file := filepath.Join(t.TempDir(), "a.mp3")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var runs atomic.Int32
	good, bad, gone := &utils.PlayerCache{}, &utils.PlayerCache{}, &utils.PlayerCache{}
	fetch := func() (string, error) { runs.Add(1); time.Sleep(30 * time.Millisecond); return file, nil }
	for range 5 {
		p.start(good, fetch)
	}
	p.start(bad, func() (string, error) { return "", errors.New("no") })
	p.start(gone, func() (string, error) { return file + ".deleted", nil })
	if path, ok := p.take(good); !ok || path != file || runs.Load() != 1 {
		t.Errorf("take waits for the one download: %q %v, %d runs", path, ok, runs.Load())
	}
	for name, song := range map[string]*utils.PlayerCache{"taken twice": good, "failed": bad, "cleaned up": gone, "never started": {}} {
		if _, ok := p.take(song); ok {
			t.Errorf("%s: should download again", name)
		}
	}
	if len(p.jobs) != 0 {
		t.Errorf("%d jobs left behind", len(p.jobs))
	}
}
