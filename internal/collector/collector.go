package collector

import (
	"context"
	"fmt"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"

	"github.com/duydinhle/mongo-repl-admin/internal/config"
)

// MongoCollector implements Collector using one direct connection per configured host.
type MongoCollector struct {
	clients map[string]*mongo.Client // host:port → client
	hosts   []string                 // ordered list from config
	mu      sync.RWMutex
	cfg     config.ClusterConfig
	logger  *zap.Logger
}

// New creates a MongoCollector and establishes a direct connection to every configured host.
func New(cfg config.ClusterConfig, logger *zap.Logger) (*MongoCollector, error) {
	c := &MongoCollector{
		clients: make(map[string]*mongo.Client, len(cfg.Hosts)),
		hosts:   cfg.Hosts,
		cfg:     cfg,
		logger:  logger,
	}
	for _, host := range cfg.Hosts {
		client, err := newDirectClient(host, cfg.Auth)
		if err != nil {
			return nil, fmt.Errorf("collector.New: %w", err)
		}
		c.clients[host] = client
	}
	return c, nil
}

// Close disconnects all underlying clients.
func (c *MongoCollector) Close(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var lastErr error
	for host, client := range c.clients {
		if err := client.Disconnect(ctx); err != nil {
			lastErr = fmt.Errorf("disconnect %s: %w", host, err)
		}
	}
	return lastErr
}

// clientFor returns the direct client for host, or an error if it is not configured.
func (c *MongoCollector) clientFor(host string) (*mongo.Client, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cl, ok := c.clients[host]
	if !ok {
		return nil, fmt.Errorf("host %q is not in the configured cluster", host)
	}
	return cl, nil
}

// runOnAnyNode tries each configured client in order and returns on the first success.
func (c *MongoCollector) runOnAnyNode(ctx context.Context, cmd bson.D, out interface{}) error {
	c.mu.RLock()
	hosts := make([]string, len(c.hosts))
	copy(hosts, c.hosts)
	clients := make(map[string]*mongo.Client, len(c.clients))
	for h, cl := range c.clients {
		clients[h] = cl
	}
	c.mu.RUnlock()

	var lastErr error
	for _, h := range hosts {
		err := clients[h].Database("admin").RunCommand(ctx, cmd).Decode(out)
		if err == nil {
			return nil
		}
		lastErr = err
	}
	return lastErr
}

// int64Field extracts an int64 from a bson.M, handling int32 and float64 as well.
func int64Field(m bson.M, key string) int64 {
	switch v := m[key].(type) {
	case int64:
		return v
	case int32:
		return int64(v)
	case float64:
		return int64(v)
	}
	return 0
}
