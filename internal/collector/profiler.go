package collector

import (
	"context"
	"fmt"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type profileDoc struct {
	Op          string    `bson:"op"`
	Ns          string    `bson:"ns"`
	Ts          time.Time `bson:"ts"`
	Millis      int64     `bson:"millis"`
	PlanSummary string    `bson:"planSummary"`
	KeysExamined int64   `bson:"keysExamined"`
	DocsExamined int64   `bson:"docsExamined"`
	Nreturned   int64    `bson:"nreturned"`
	Command     bson.M   `bson:"command"`
}

// GetProfilerEntries returns slow-query records from system.profile.
// If db is empty, all user databases are queried and results merged by recency.
func (c *MongoCollector) GetProfilerEntries(ctx context.Context, host, db string, limit int) ([]ProfilerEntry, error) {
	client, err := c.clientFor(host)
	if err != nil {
		return nil, fmt.Errorf("collector.GetProfilerEntries: %w", err)
	}

	var dbNames []string
	if db != "" {
		dbNames = []string{db}
	} else {
		all, err := client.ListDatabaseNames(ctx, bson.D{})
		if err != nil {
			return nil, fmt.Errorf("collector.GetProfilerEntries listDatabases: %w", err)
		}
		systemDBs := map[string]bool{"admin": true, "local": true, "config": true}
		for _, name := range all {
			if !systemDBs[name] {
				dbNames = append(dbNames, name)
			}
		}
	}

	var entries []ProfilerEntry
	findOpts := options.Find().
		SetSort(bson.D{{"ts", -1}}).
		SetLimit(int64(limit))

	for _, dbName := range dbNames {
		cursor, err := client.Database(dbName).Collection("system.profile").Find(ctx, bson.D{}, findOpts)
		if err != nil {
			// Profiling might not be enabled — skip silently.
			continue
		}

		var docs []profileDoc
		if err := cursor.All(ctx, &docs); err != nil {
			cursor.Close(ctx)
			continue
		}
		cursor.Close(ctx)

		for _, d := range docs {
			entries = append(entries, ProfilerEntry{
				Op:           d.Op,
				Namespace:    d.Ns,
				Ts:           d.Ts,
				DurationMs:   d.Millis,
				PlanSummary:  d.PlanSummary,
				KeysExamined: d.KeysExamined,
				DocsExamined: d.DocsExamined,
				Returned:     d.Nreturned,
				Command:      d.Command,
			})
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Ts.After(entries[j].Ts)
	})
	if len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}
