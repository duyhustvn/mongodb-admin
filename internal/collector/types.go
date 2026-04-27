package collector

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// ReplicaSetStatus holds the parsed output of replSetGetStatus.
type ReplicaSetStatus struct {
	SetName string
	MyState int
	Term    int64
	Members []MemberStatus
}

// MemberStatus is the status of a single replica set member.
type MemberStatus struct {
	ID             int
	Name           string
	Health         int    // 1 = healthy, 0 = unhealthy
	State          int
	StateStr       string // PRIMARY, SECONDARY, ARBITER, RECOVERING, …
	UptimeSeconds  int64
	OptimeDate     time.Time
	LastHeartbeat  time.Time
	PingMs         int64
	SyncSourceHost string
	ElectionDate   time.Time
	ConfigVersion  int
	Self           bool
}

// NodeMetrics holds per-node performance data extracted from serverStatus.
type NodeMetrics struct {
	Host  string
	Error string // non-empty when collection failed for this node

	UptimeSeconds int64

	CurrentConnections      int64
	AvailableConnections    int64
	TotalCreatedConnections int64

	OpsInsert  int64
	OpsQuery   int64
	OpsUpdate  int64
	OpsDelete  int64
	OpsGetMore int64
	OpsCommand int64

	ResidentMB int64
	VirtualMB  int64

	CacheBytesInUse int64
	CacheBytesMax   int64
	CacheEvictions  int64

	ReadQueueLength  int64
	WriteQueueLength int64

	NetworkBytesIn  int64
	NetworkBytesOut int64
}

// Operation represents a currently-running MongoDB operation from currentOp.
type Operation struct {
	OpID           interface{}
	Type           string
	Host           string
	Desc           string
	Namespace      string
	Active         bool
	DurationMs     int64
	SecsRunning    float64
	WaitingForLock bool
	Client         string
	AppName        string
	Command        bson.M
}

// OpFilter controls which operations GetActiveOperations returns.
type OpFilter struct {
	MinDurationMs int64
	Namespace     string
	OpType        string
}

// IndexStat is a single entry from the $indexStats aggregation stage.
type IndexStat struct {
	Host        string
	DB          string
	Collection  string
	Name        string
	KeySpec     bson.D
	AccessCount int64
	Since       time.Time
}

// ProfilerEntry is a slow-query record from system.profile.
type ProfilerEntry struct {
	Op           string
	Namespace    string
	Ts           time.Time
	DurationMs   int64
	PlanSummary  string
	KeysExamined int64
	DocsExamined int64
	Returned     int64
	Command      bson.M
}
