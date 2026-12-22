package db

import (
	"ashokshau/tgmusic/internal/config"
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

// TestPlaysWithMongo needs a real server: TEST_MONGO_URI=mongodb://127.0.0.1:27017 go test ./internal/db
func TestPlaysWithMongo(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI not set")
	}
	config.MongoUri, config.DbName = uri, fmt.Sprintf("mogger_test_%d", time.Now().UnixNano())
	if err := InitDatabase(); err != nil {
		t.Fatal(err)
	}
	db := Instance
	defer func() { _ = db.playDB.Database().Drop(context.Background()) }()

	const chat, other = -100123, -100456
	now := time.Now()
	add := func(chatID int64, track string, user int64, ago time.Duration, dur int32) {
		t.Helper()
		name := map[int64]string{0: "", 1: "Hinata", 2: "Rahul"}[user]
		if err := db.AddPlay(Play{ChatID: chatID, TrackID: track, Name: "song " + track, Artist: "artist", URL: "https://x/" + track,
			Platform: "youtube", Duration: dur, UserID: user, User: name, At: now.Add(-ago)}); err != nil {
			t.Fatal(err)
		}
	}
	add(chat, "a", 1, time.Hour, 200)
	add(chat, "b", 1, 50*time.Minute, 100)
	add(chat, "a", 2, 40*time.Minute, 200)
	add(chat, "c", 0, 30*time.Minute, 60) // autoplay
	add(chat, "old", 2, 10*24*time.Hour, 500)
	add(other, "z", 2, time.Minute, 60)

	day, err := db.TopPlays(chat, now.Add(-24*time.Hour), 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if day.Plays != 4 || day.Seconds != 560 || len(day.Songs) != 2 || day.Songs[0].TrackID != "a" || day.Songs[0].Plays != 2 ||
		day.Songs[0].Name != "song a" || day.Songs[1].TrackID != "c" {
		t.Errorf("day: %+v", day)
	}
	if len(day.Users) != 2 || day.Users[0].Name != "Hinata" || day.Users[0].Plays != 2 || day.Users[1].Name != "Rahul" {
		t.Errorf("listeners: %+v", day.Users)
	}
	if month, _ := db.TopPlays(chat, now.Add(-30*24*time.Hour), 5, 3); month == nil || month.Plays != 5 {
		t.Errorf("month: %+v", month)
	}
	if empty, err := db.TopPlays(-1, now.Add(-time.Hour), 5, 3); err != nil || empty.Plays != 0 {
		t.Errorf("empty chat: %+v %v", empty, err)
	}

	recent, err := db.RecentPlays(chat, 3)
	if err != nil || len(recent) != 3 || recent[0].TrackID != "c" || recent[1].TrackID != "a" || recent[2].TrackID != "b" {
		t.Errorf("recent: %+v %v", recent, err)
	}

	if n, err := db.ForgetUser(1); err != nil || n != 2 {
		t.Errorf("forget: %d %v", n, err)
	}
	if day, _ = db.TopPlays(chat, now.Add(-24*time.Hour), 2, 3); day.Plays != 4 || len(day.Users) != 1 {
		t.Errorf("after forget: %+v", day)
	}

	// Group settings survive a round trip without the cache.
	if db.GetCardStyle(chat) != "vinyl" || db.GetVoteSkip(chat) || db.GetAutoplayDefault(chat) {
		t.Error("wrong defaults")
	}
	for _, err := range []error{db.SetCardStyle(chat, "poster"), db.SetVoteSkip(chat, true), db.SetAutoplayDefault(chat, true),
		db.SetAutoDeleteMinutes(chat, 5), db.SetAutoDelete(chat, true)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	db.chatCache.Clear()
	clean, _ := db.GetCleanSettings(chat)
	if db.GetCardStyle(chat) != "poster" || !db.GetVoteSkip(chat) || !db.GetAutoplayDefault(chat) || !clean.AutoDelete || clean.Minutes != 5 {
		t.Errorf("settings lost: %q %+v", db.GetCardStyle(chat), clean)
	}
}
