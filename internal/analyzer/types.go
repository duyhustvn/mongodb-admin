package analyzer

import "go.mongodb.org/mongo-driver/v2/bson"

// Finding is a single diagnostic result with a severity level.
type Finding struct {
	Level   string // "info" | "warn" | "critical"
	Code    string
	Message string
}

// ReplicationAnalysis is the output of AnalyzeReplication.
type ReplicationAnalysis struct {
	SetName     string
	Healthy     bool
	PrimaryHost string
	Findings    []Finding
	Members     []MemberReplicationInfo
}

// MemberReplicationInfo is the per-member view inside ReplicationAnalysis.
type MemberReplicationInfo struct {
	Host             string
	State            string
	LagSeconds       float64
	OplogWindowHours float64
	SyncSource       string
	IsLagging        bool
	IsCritical       bool
}

// IndexAnalysis is the output of AnalyzeIndexes.
type IndexAnalysis struct {
	UnusedIndexes []UnusedIndex
	Suggestions   []IndexSuggestion
}

// UnusedIndex is an index that has never been accessed since the node last started.
type UnusedIndex struct {
	Host       string
	DB         string
	Collection string
	IndexName  string
	KeySpec    bson.D
}

// IndexSuggestion is a recommended index derived from slow-query analysis.
type IndexSuggestion struct {
	DB         string
	Collection string
	Reason     string
	QueryShape bson.M
}

// LockAnalysis is the output of AnalyzeLocks.
type LockAnalysis struct {
	Findings          []Finding
	HotspotNamespaces []NamespaceLock
}

// NamespaceLock groups operations waiting for a lock on a single namespace.
type NamespaceLock struct {
	Namespace  string
	WaitCount  int
}
