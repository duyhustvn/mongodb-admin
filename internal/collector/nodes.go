package collector

import (
	"context"
	"fmt"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/sync/errgroup"
)

// serverStatusRaw captures only the fields we care about from serverStatus.
type serverStatusRaw struct {
	Host    string `bson:"host"`
	Uptime  int64  `bson:"uptime"`

	Connections struct {
		Current      int64 `bson:"current"`
		Available    int64 `bson:"available"`
		TotalCreated int64 `bson:"totalCreated"`
	} `bson:"connections"`

	Opcounters struct {
		Insert  int64 `bson:"insert"`
		Query   int64 `bson:"query"`
		Update  int64 `bson:"update"`
		Delete  int64 `bson:"delete"`
		GetMore int64 `bson:"getmore"`
		Command int64 `bson:"command"`
	} `bson:"opcounters"`

	Mem struct {
		Resident int64 `bson:"resident"`
		Virtual  int64 `bson:"virtual"`
	} `bson:"mem"`

	// WiredTiger has non-standard key names (with spaces), decoded as raw map.
	WiredTiger bson.M `bson:"wiredTiger"`

	GlobalLock struct {
		CurrentQueue struct {
			Readers int64 `bson:"readers"`
			Writers int64 `bson:"writers"`
		} `bson:"currentQueue"`
	} `bson:"globalLock"`

	Network struct {
		BytesIn  int64 `bson:"bytesIn"`
		BytesOut int64 `bson:"bytesOut"`
	} `bson:"network"`
}

// GetNodeMetrics fetches serverStatus from the given host.
func (c *MongoCollector) GetNodeMetrics(ctx context.Context, host string) (*NodeMetrics, error) {
	client, err := c.clientFor(host)
	if err != nil {
		return nil, fmt.Errorf("collector.GetNodeMetrics: %w", err)
	}

	var raw serverStatusRaw
	if err := client.Database("admin").
		RunCommand(ctx, bson.D{{"serverStatus", 1}}).
		Decode(&raw); err != nil {
		return nil, fmt.Errorf("collector.GetNodeMetrics serverStatus: %w", err)
	}

	m := &NodeMetrics{
		Host:          host,
		UptimeSeconds: raw.Uptime,

		CurrentConnections:      raw.Connections.Current,
		AvailableConnections:    raw.Connections.Available,
		TotalCreatedConnections: raw.Connections.TotalCreated,

		OpsInsert:  raw.Opcounters.Insert,
		OpsQuery:   raw.Opcounters.Query,
		OpsUpdate:  raw.Opcounters.Update,
		OpsDelete:  raw.Opcounters.Delete,
		OpsGetMore: raw.Opcounters.GetMore,
		OpsCommand: raw.Opcounters.Command,

		ResidentMB: raw.Mem.Resident,
		VirtualMB:  raw.Mem.Virtual,

		ReadQueueLength:  raw.GlobalLock.CurrentQueue.Readers,
		WriteQueueLength: raw.GlobalLock.CurrentQueue.Writers,

		NetworkBytesIn:  raw.Network.BytesIn,
		NetworkBytesOut: raw.Network.BytesOut,
	}

	// WiredTiger cache — keys contain spaces, access by string key.
	if cache, ok := raw.WiredTiger["cache"].(bson.M); ok {
		m.CacheBytesInUse = int64Field(cache, "bytes currently in the cache")
		m.CacheBytesMax = int64Field(cache, "maximum bytes configured")
		m.CacheEvictions = int64Field(cache, "pages evicted by application threads")
	}

	return m, nil
}

// GetAllNodeMetrics fans out GetNodeMetrics to all configured nodes in parallel.
// An unreachable node is returned with a non-empty Error field rather than failing the call.
func (c *MongoCollector) GetAllNodeMetrics(ctx context.Context) (map[string]*NodeMetrics, error) {
	c.mu.RLock()
	hosts := make([]string, len(c.hosts))
	copy(hosts, c.hosts)
	c.mu.RUnlock()

	g, gCtx := errgroup.WithContext(ctx)
	var resultsMu sync.Map

	for _, host := range hosts {
		host := host
		g.Go(func() error {
			metrics, err := c.GetNodeMetrics(gCtx, host)
			if err != nil {
				resultsMu.Store(host, &NodeMetrics{Host: host, Error: err.Error()})
				return nil
			}
			resultsMu.Store(host, metrics)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	out := make(map[string]*NodeMetrics, len(hosts))
	resultsMu.Range(func(k, v any) bool {
		out[k.(string)] = v.(*NodeMetrics)
		return true
	})
	return out, nil
}
