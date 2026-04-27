package collector

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

// GetAllIndexStats fetches $indexStats for every user collection on host.
// System databases (admin, local, config) are skipped.
func (c *MongoCollector) GetAllIndexStats(ctx context.Context, host string) ([]IndexStat, error) {
	client, err := c.clientFor(host)
	if err != nil {
		return nil, fmt.Errorf("collector.GetAllIndexStats: %w", err)
	}

	dbNames, err := client.ListDatabaseNames(ctx, bson.D{})
	if err != nil {
		return nil, fmt.Errorf("collector.GetAllIndexStats listDatabases: %w", err)
	}

	systemDBs := map[string]bool{"admin": true, "local": true, "config": true}
	var stats []IndexStat

	for _, dbName := range dbNames {
		if systemDBs[dbName] {
			continue
		}

		collNames, err := client.Database(dbName).ListCollectionNames(ctx, bson.D{})
		if err != nil {
			c.logger.Warn("listCollections failed", zap.String("db", dbName), zap.Error(err))
			continue
		}

		for _, collName := range collNames {
			entries, err := indexStatsForCollection(ctx, client, host, dbName, collName)
			if err != nil {
				c.logger.Warn("indexStats failed",
					zap.String("db", dbName), zap.String("collection", collName), zap.Error(err))
				continue
			}
			stats = append(stats, entries...)
		}
	}
	return stats, nil
}

type indexStatRaw struct {
	Name     string `bson:"name"`
	Key      bson.D `bson:"key"`
	Accesses struct {
		Ops   int64     `bson:"ops"`
		Since time.Time `bson:"since"`
	} `bson:"accesses"`
}

func indexStatsForCollection(ctx context.Context, client *mongo.Client, host, db, coll string) ([]IndexStat, error) {
	cursor, err := client.Database(db).Collection(coll).Aggregate(ctx,
		mongo.Pipeline{bson.D{{"$indexStats", bson.D{}}}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var raws []indexStatRaw
	if err := cursor.All(ctx, &raws); err != nil {
		return nil, err
	}

	stats := make([]IndexStat, 0, len(raws))
	for _, r := range raws {
		stats = append(stats, IndexStat{
			Host:        host,
			DB:          db,
			Collection:  coll,
			Name:        r.Name,
			KeySpec:     r.Key,
			AccessCount: r.Accesses.Ops,
			Since:       r.Accesses.Since,
		})
	}
	return stats, nil
}
