package cache

import (
	"testing"

	"ashokshau/tgmusic/internal/utils"
)

func TestLastPlayedSurvivesClear(t *testing.T) {
	c := newChatCacher()
	if _, ok := c.GetLastPlayed(1); ok {
		t.Fatal("nothing played yet")
	}
	song := &utils.PlayerCache{Name: "Kesariya", Loop: 3, Silent: true}
	c.AddSong(1, song)
	c.SetLastPlayed(1, song)
	c.ClearChat(1)
	got, ok := c.GetLastPlayed(1)
	if !ok || got.Name != "Kesariya" || got.Loop != 0 || got.Silent {
		t.Fatalf("bad last played: %+v", got)
	}
	got.Name = "changed"
	again, _ := c.GetLastPlayed(1)
	if again.Name != "Kesariya" {
		t.Fatal("GetLastPlayed must return a copy")
	}
}
