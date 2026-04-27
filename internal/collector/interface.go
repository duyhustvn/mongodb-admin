package collector

import "context"

// Collector fetches raw operational data directly from MongoDB replica set nodes.
type Collector interface {
	// GetReplicaSetStatus returns the full replica set status (replSetGetStatus).
	GetReplicaSetStatus(ctx context.Context) (*ReplicaSetStatus, error)

	// GetNodeMetrics returns performance metrics for a single node via serverStatus.
	GetNodeMetrics(ctx context.Context, host string) (*NodeMetrics, error)

	// GetAllNodeMetrics fans out GetNodeMetrics to all configured nodes in parallel.
	// Nodes that fail to respond are included with a non-empty Error field.
	GetAllNodeMetrics(ctx context.Context) (map[string]*NodeMetrics, error)

	// GetActiveOperations returns running operations on the given node,
	// filtered by the provided OpFilter.
	GetActiveOperations(ctx context.Context, host string, filter OpFilter) ([]Operation, error)

	// GetAllIndexStats returns index access statistics for every user collection
	// on the given node (system databases are excluded).
	GetAllIndexStats(ctx context.Context, host string) ([]IndexStat, error)

	// GetProfilerEntries returns slow-query records from system.profile.
	// Pass an empty db string to query all user databases.
	GetProfilerEntries(ctx context.Context, host string, db string, limit int) ([]ProfilerEntry, error)

	// GetOplogWindow returns the oplog retention window in hours for the given host.
	GetOplogWindow(ctx context.Context, host string) (float64, error)

	// Close disconnects all underlying MongoDB clients.
	Close(ctx context.Context) error
}
