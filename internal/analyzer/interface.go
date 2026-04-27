package analyzer

import "github.com/duydinhle/mongo-repl-admin/internal/collector"

// Analyzer derives findings and recommendations from raw collector data.
// Implementations must be stateless — every call is self-contained.
type Analyzer interface {
	// AnalyzeReplication evaluates replication health and returns per-member lag info.
	AnalyzeReplication(status *collector.ReplicaSetStatus) *ReplicationAnalysis

	// AnalyzeIndexes identifies unused indexes and suggests new ones from profiler data.
	AnalyzeIndexes(stats []collector.IndexStat, profiler []collector.ProfilerEntry) *IndexAnalysis

	// AnalyzeLocks identifies lock contention hotspots from active operations.
	AnalyzeLocks(ops []collector.Operation) *LockAnalysis
}
