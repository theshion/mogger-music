/*
 * Mogger Music - play history and the group chart
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * One small document per song played. MongoDB deletes them by itself after 60 days.
 */

package db

import (
	"context"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const playsKept = 60 * 24 * time.Hour

// Play is one song that was played in a chat.
type Play struct {
	ChatID   int64     `bson:"chat"`
	TrackID  string    `bson:"track"`
	Name     string    `bson:"name"`
	Artist   string    `bson:"artist"`
	URL      string    `bson:"url"`
	Cover    string    `bson:"cover"`
	Platform string    `bson:"platform"`
	Duration int32     `bson:"dur"`
	UserID   int64     `bson:"user"`
	User     string    `bson:"user_name"`
	At       time.Time `bson:"at"`
}

// TopSong is a song with how often it was played.
type TopSong struct {
	Play  `bson:"inline"`
	Plays int `bson:"plays"`
}

// TopUser is a member with how many songs they asked for.
type TopUser struct {
	UserID int64  `bson:"_id"`
	Name   string `bson:"name"`
	Plays  int    `bson:"plays"`
}

// Top is a group's chart for a period.
type Top struct {
	Plays   int
	Seconds int64
	Songs   []TopSong
	Users   []TopUser
}

// ensurePlayIndexes makes lookups fast and lets old plays expire.
func (db *Database) ensurePlayIndexes(ctx context.Context) {
	_, err := db.playDB.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "chat", Value: 1}, {Key: "at", Value: -1}}},
		{Keys: bson.D{{Key: "at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(playsKept.Seconds()))},
	})
	if err != nil {
		slog.Warn("[DB] couldn't create the play indexes", "error", err)
	}
}

// AddPlay stores a play.
func (db *Database) AddPlay(p Play) error {
	ctx, cancel := db.ctx()
	defer cancel()
	_, err := db.playDB.InsertOne(ctx, p)
	return err
}

// RecentPlays returns the last different songs of a chat, newest first.
func (db *Database) RecentPlays(chatID int64, limit int) ([]Play, error) {
	ctx, cancel := db.ctx()
	defer cancel()
	cursor, err := db.playDB.Find(ctx, bson.M{"chat": chatID},
		options.Find().SetSort(bson.D{{Key: "at", Value: -1}}).SetLimit(int64(limit*5)))
	if err != nil {
		return nil, err
	}
	var all []Play
	if err = cursor.All(ctx, &all); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []Play
	for _, p := range all {
		if seen[p.TrackID] {
			continue
		}
		seen[p.TrackID] = true
		if out = append(out, p); len(out) == limit {
			break
		}
	}
	return out, nil
}

// TopPlays builds the chart of a chat since a moment.
func (db *Database) TopPlays(chatID int64, since time.Time, songs, users int) (*Top, error) {
	ctx, cancel := db.ctx()
	defer cancel()
	match := bson.D{{Key: "$match", Value: bson.M{"chat": chatID, "at": bson.M{"$gte": since}}}}
	count := bson.M{"$sum": 1}
	cursor, err := db.playDB.Aggregate(ctx, mongo.Pipeline{match, {{Key: "$facet", Value: bson.M{
		"total": bson.A{bson.M{"$group": bson.M{"_id": nil, "plays": count, "seconds": bson.M{"$sum": "$dur"}}}},
		"songs": bson.A{
			bson.M{"$sort": bson.M{"at": -1}},
			bson.M{"$group": bson.M{"_id": "$track", "plays": count, "last": bson.M{"$first": "$$ROOT"}}},
			bson.M{"$sort": bson.D{{Key: "plays", Value: -1}, {Key: "last.at", Value: -1}}},
			bson.M{"$limit": songs},
			bson.M{"$replaceRoot": bson.M{"newRoot": bson.M{"$mergeObjects": bson.A{"$last", bson.M{"plays": "$plays"}}}}},
		},
		"users": bson.A{
			bson.M{"$match": bson.M{"user": bson.M{"$ne": 0}}},
			bson.M{"$sort": bson.M{"at": -1}},
			bson.M{"$group": bson.M{"_id": "$user", "plays": count, "name": bson.M{"$first": "$user_name"}}},
			bson.M{"$sort": bson.D{{Key: "plays", Value: -1}, {Key: "_id", Value: 1}}},
			bson.M{"$limit": users},
		},
	}}}})
	if err != nil {
		return nil, err
	}
	var res []struct {
		Total []struct {
			Plays   int   `bson:"plays"`
			Seconds int64 `bson:"seconds"`
		} `bson:"total"`
		Songs []TopSong `bson:"songs"`
		Users []TopUser `bson:"users"`
	}
	if err = cursor.All(ctx, &res); err != nil {
		return nil, err
	}
	top := &Top{}
	if len(res) > 0 {
		top.Songs, top.Users = res[0].Songs, res[0].Users
		if len(res[0].Total) > 0 {
			top.Plays, top.Seconds = res[0].Total[0].Plays, res[0].Total[0].Seconds
		}
	}
	return top, nil
}

// ForgetUser removes a member's name and id from the play history (/privacy).
func (db *Database) ForgetUser(userID int64) (int64, error) {
	ctx, cancel := db.ctx()
	defer cancel()
	res, err := db.playDB.UpdateMany(ctx, bson.M{"user": userID}, bson.M{"$set": bson.M{"user": int64(0), "user_name": ""}})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}
