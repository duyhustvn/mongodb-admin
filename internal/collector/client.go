package collector

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/duydinhle/mongo-repl-admin/internal/config"
)

// newDirectClient opens a direct (non-topology-routing) connection to a single host.
// SetDirect(true) is critical: without it the driver may redirect to a different node
// when the host is a secondary, breaking per-node data collection.
func newDirectClient(host string, auth config.AuthConfig) (*mongo.Client, error) {
	opts := options.Client().
		SetHosts([]string{host}).
		SetDirect(true).
		SetConnectTimeout(5 * time.Second).
		SetServerSelectionTimeout(5 * time.Second)

	if auth.Username != "" {
		opts.SetAuth(options.Credential{
			AuthSource: auth.AuthSource,
			Username:   auth.Username,
			Password:   auth.Password,
		})
	}

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", host, err)
	}
	return client, nil
}
