package handler_test

import (
	"context"

	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// mockCollector implements collector.Collector. Any nil fn field returns a safe zero value.
type mockCollector struct {
	rsStatusFn    func(context.Context) (*collector.ReplicaSetStatus, error)
	nodeMetricsFn func(context.Context, string) (*collector.NodeMetrics, error)
	allMetricsFn  func(context.Context) (map[string]*collector.NodeMetrics, error)
	activeOpsFn   func(context.Context, string, collector.OpFilter) ([]collector.Operation, error)
	indexStatsFn  func(context.Context, string) ([]collector.IndexStat, error)
	profilerFn    func(context.Context, string, string, int) ([]collector.ProfilerEntry, error)
	oplogWindowFn func(context.Context, string) (float64, error)
}

func (m *mockCollector) GetReplicaSetStatus(ctx context.Context) (*collector.ReplicaSetStatus, error) {
	if m.rsStatusFn != nil {
		return m.rsStatusFn(ctx)
	}
	return &collector.ReplicaSetStatus{SetName: "rs0"}, nil
}
func (m *mockCollector) GetNodeMetrics(ctx context.Context, host string) (*collector.NodeMetrics, error) {
	if m.nodeMetricsFn != nil {
		return m.nodeMetricsFn(ctx, host)
	}
	return &collector.NodeMetrics{Host: host}, nil
}
func (m *mockCollector) GetAllNodeMetrics(ctx context.Context) (map[string]*collector.NodeMetrics, error) {
	if m.allMetricsFn != nil {
		return m.allMetricsFn(ctx)
	}
	return map[string]*collector.NodeMetrics{}, nil
}
func (m *mockCollector) GetActiveOperations(ctx context.Context, host string, f collector.OpFilter) ([]collector.Operation, error) {
	if m.activeOpsFn != nil {
		return m.activeOpsFn(ctx, host, f)
	}
	return []collector.Operation{}, nil
}
func (m *mockCollector) GetAllIndexStats(ctx context.Context, host string) ([]collector.IndexStat, error) {
	if m.indexStatsFn != nil {
		return m.indexStatsFn(ctx, host)
	}
	return []collector.IndexStat{}, nil
}
func (m *mockCollector) GetProfilerEntries(ctx context.Context, host, db string, limit int) ([]collector.ProfilerEntry, error) {
	if m.profilerFn != nil {
		return m.profilerFn(ctx, host, db, limit)
	}
	return []collector.ProfilerEntry{}, nil
}
func (m *mockCollector) GetOplogWindow(ctx context.Context, host string) (float64, error) {
	if m.oplogWindowFn != nil {
		return m.oplogWindowFn(ctx, host)
	}
	return 0, nil
}
func (m *mockCollector) Close(_ context.Context) error { return nil }

// mockAnalyzer implements analyzer.Analyzer. Any nil fn field returns a safe zero value.
type mockAnalyzer struct {
	replicationFn func(*collector.ReplicaSetStatus) *analyzer.ReplicationAnalysis
	indexesFn     func([]collector.IndexStat, []collector.ProfilerEntry) *analyzer.IndexAnalysis
	locksFn       func([]collector.Operation) *analyzer.LockAnalysis
}

func (m *mockAnalyzer) AnalyzeReplication(s *collector.ReplicaSetStatus) *analyzer.ReplicationAnalysis {
	if m.replicationFn != nil {
		return m.replicationFn(s)
	}
	return &analyzer.ReplicationAnalysis{Healthy: true}
}
func (m *mockAnalyzer) AnalyzeIndexes(stats []collector.IndexStat, profiler []collector.ProfilerEntry) *analyzer.IndexAnalysis {
	if m.indexesFn != nil {
		return m.indexesFn(stats, profiler)
	}
	return &analyzer.IndexAnalysis{}
}
func (m *mockAnalyzer) AnalyzeLocks(ops []collector.Operation) *analyzer.LockAnalysis {
	if m.locksFn != nil {
		return m.locksFn(ops)
	}
	return &analyzer.LockAnalysis{}
}
