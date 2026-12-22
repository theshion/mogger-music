package cache

import (
	"ashokshau/tgmusic/internal/utils"
	"strings"
	"testing"
)

func names(c *ChatCacher, chat int64) string {
	var out []string
	for _, t := range c.GetQueue(chat) {
		out = append(out, t.Name)
	}
	return strings.Join(out, "")
}

func fill(c *ChatCacher, chat int64, s string) {
	for _, r := range s {
		c.AddSong(chat, &utils.PlayerCache{Name: string(r), TrackID: string(r)})
	}
}

func TestQueueTools(t *testing.T) {
	c := newChatCacher()
	fill(c, 1, "abcde")
	for _, tc := range []struct {
		from, to int
		want     string
	}{{4, 1, "aebcd"}, {1, 4, "abcde"}, {2, 3, "abdce"}, {3, 2, "abcde"}, {2, 2, "abcde"}} {
		if c.Move(1, tc.from, tc.to) == nil || names(c, 1) != tc.want {
			t.Fatalf("move %d->%d: %s, want %s", tc.from, tc.to, names(c, 1), tc.want)
		}
	}
	for _, bad := range [][2]int{{0, 1}, {1, 0}, {5, 1}, {1, 5}} {
		if c.Move(1, bad[0], bad[1]) != nil {
			t.Fatalf("move %v must be refused", bad)
		}
	}
	if n := c.Shuffle(1); n != 4 {
		t.Fatalf("shuffled %d", n)
	}
	got := names(c, 1)
	if got[0] != 'a' || len(got) != 5 {
		t.Fatalf("shuffle must keep the current song: %s", got)
	}
	for _, r := range "bcde" {
		if !strings.ContainsRune(got, r) {
			t.Fatalf("lost %c in %s", r, got)
		}
	}
	if n := c.ClearUpcoming(1); n != 4 || names(c, 1) != "a" {
		t.Fatalf("clear: %d %s", n, names(c, 1))
	}
	if c.Shuffle(1) != 0 || c.Shuffle(99) != 0 || c.ClearUpcoming(99) != 0 {
		t.Fatal("nothing waiting must be 0")
	}
}

func TestSessionAndVotes(t *testing.T) {
	s := &sessions{chats: map[int64]*Session{}, votes: map[int64]*ballot{}}
	a := &utils.PlayerCache{Name: "a", User: "Hinata"}
	b := &utils.PlayerCache{Name: "b", User: "Hinata"}
	auto := &utils.PlayerCache{Name: "c", User: utils.AutoPlay}
	if s.Note(1, a) != 1 || s.Note(1, a) != 0 || s.Note(1, b) != 2 || s.Note(1, auto) != 3 {
		t.Fatal("a loop is not a new song")
	}
	if n, added := s.VoteSkip(1, 7, b); n != 1 || !added {
		t.Fatal("first vote")
	}
	if n, added := s.VoteSkip(1, 7, b); n != 1 || added {
		t.Fatal("one person, one vote")
	}
	if n, _ := s.VoteSkip(1, 8, b); n != 2 {
		t.Fatal("second vote")
	}
	if n, _ := s.VoteSkip(1, 8, auto); n != 1 {
		t.Fatal("a new song starts a new ballot")
	}
	got := s.Take(1)
	if got == nil || got.Songs != 3 {
		t.Fatalf("session %+v", got)
	}
	if who, n := got.TopRequester(); who != "Hinata" || n != 2 {
		t.Fatalf("top %s %d", who, n)
	}
	if s.Take(1) != nil {
		t.Fatal("a session ends once")
	}
}
