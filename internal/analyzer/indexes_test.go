package analyzer

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/duydinhle/mongo-repl-admin/internal/collector"
	"github.com/duydinhle/mongo-repl-admin/internal/config"
)

func TestAnalyzeIndexes_UnusedDetected(t *testing.T) {
	stats := []collector.IndexStat{
		{Host: "mongo1:27017", DB: "mydb", Collection: "orders", Name: "_id_", AccessCount: 5000},
		{Host: "mongo1:27017", DB: "mydb", Collection: "orders", Name: "idx_status", AccessCount: 0},
		{Host: "mongo1:27017", DB: "mydb", Collection: "orders", Name: "idx_email", AccessCount: 200},
		{Host: "mongo1:27017", DB: "mydb", Collection: "orders", Name: "idx_old_field", AccessCount: 0},
	}

	result := New(config.ThresholdConfig{}, zap.NewNop()).AnalyzeIndexes(stats, nil)

	// _id_ is always skipped; 2 indexes with AccessCount==0
	assert.Len(t, result.UnusedIndexes, 2)
	names := make([]string, len(result.UnusedIndexes))
	for i, u := range result.UnusedIndexes {
		names[i] = u.IndexName
	}
	assert.Contains(t, names, "idx_status")
	assert.Contains(t, names, "idx_old_field")
	assert.Empty(t, result.Suggestions)
}

func TestAnalyzeIndexes_CollscanSuggestionDeduped(t *testing.T) {
	profiler := []collector.ProfilerEntry{
		{Namespace: "mydb.orders", PlanSummary: "COLLSCAN", DocsExamined: 50000, DurationMs: 300, Ts: time.Now()},
		{Namespace: "mydb.orders", PlanSummary: "COLLSCAN", DocsExamined: 20000, DurationMs: 150, Ts: time.Now()}, // duplicate NS
		{Namespace: "mydb.users", PlanSummary: "COLLSCAN", DocsExamined: 10000, DurationMs: 200, Ts: time.Now()},
		{Namespace: "mydb.logs", PlanSummary: "IXSCAN { _id: 1 }", DocsExamined: 1, DurationMs: 1, Ts: time.Now()}, // not a COLLSCAN
		{Namespace: "mydb.tiny", PlanSummary: "COLLSCAN", DocsExamined: 5, DurationMs: 1, Ts: time.Now()},          // too small
	}

	result := New(config.ThresholdConfig{}, zap.NewNop()).AnalyzeIndexes(nil, profiler)

	// mydb.orders (deduped to 1), mydb.users → 2 suggestions
	assert.Len(t, result.Suggestions, 2)
	nss := make([]string, len(result.Suggestions))
	for i, s := range result.Suggestions {
		nss[i] = s.DB + "." + s.Collection
	}
	assert.Contains(t, nss, "mydb.orders")
	assert.Contains(t, nss, "mydb.users")
	assert.NotContains(t, nss, "mydb.logs")
	assert.NotContains(t, nss, "mydb.tiny")
}

func TestAnalyzeIndexes_EmptyInput(t *testing.T) {
	result := New(config.ThresholdConfig{}, zap.NewNop()).AnalyzeIndexes(nil, nil)

	assert.Empty(t, result.UnusedIndexes)
	assert.Empty(t, result.Suggestions)
}
