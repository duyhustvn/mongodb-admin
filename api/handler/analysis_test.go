package handler_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/duydinhle/mongo-repl-admin/api/handler"
	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

func primaryStatus() *collector.ReplicaSetStatus {
	now := time.Now()
	return &collector.ReplicaSetStatus{
		SetName: "rs0",
		Members: []collector.MemberStatus{
			{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1, OptimeDate: now},
			{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1, OptimeDate: now.Add(-2 * time.Second)},
		},
	}
}

func TestGetReplicationAnalysis_OK(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return primaryStatus(), nil
		},
		oplogWindowFn: func(_ context.Context, _ string) (float64, error) {
			return 72.0, nil
		},
	}
	ma := &mockAnalyzer{
		replicationFn: func(s *collector.ReplicaSetStatus) *analyzer.ReplicationAnalysis {
			return &analyzer.ReplicationAnalysis{
				SetName:     "rs0",
				Healthy:     true,
				PrimaryHost: "mongo1:27017",
				Members: []analyzer.MemberReplicationInfo{
					{Host: "mongo1:27017", State: "PRIMARY"},
					{Host: "mongo2:27017", State: "SECONDARY", LagSeconds: 2.0},
				},
			}
		},
	}

	h := handler.NewAnalysisHandler(mc, ma)
	c, rec := echoGet("/api/v1/analysis/replication")

	assert.NoError(t, h.GetReplicationAnalysis(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), `"healthy":true`)
}

func TestGetReplicationAnalysis_CollectorError(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return nil, errors.New("replica set not reachable")
		},
	}
	h := handler.NewAnalysisHandler(mc, &mockAnalyzer{})
	c, rec := echoGet("/api/v1/analysis/replication")

	assert.NoError(t, h.GetReplicationAnalysis(c))
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

func TestGetIndexAnalysis_OK(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return primaryStatus(), nil
		},
		indexStatsFn: func(_ context.Context, host string) ([]collector.IndexStat, error) {
			assert.Equal(t, "mongo1:27017", host) // must query the primary
			return []collector.IndexStat{
				{DB: "mydb", Collection: "orders", Name: "idx_status", AccessCount: 0},
			}, nil
		},
	}
	ma := &mockAnalyzer{
		indexesFn: func(stats []collector.IndexStat, _ []collector.ProfilerEntry) *analyzer.IndexAnalysis {
			return &analyzer.IndexAnalysis{
				UnusedIndexes: []analyzer.UnusedIndex{
					{DB: "mydb", Collection: "orders", IndexName: "idx_status"},
				},
			}
		},
	}

	h := handler.NewAnalysisHandler(mc, ma)
	c, rec := echoGet("/api/v1/analysis/indexes")

	assert.NoError(t, h.GetIndexAnalysis(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), "idx_status")
}

func TestGetIndexAnalysis_NoPrimary(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return &collector.ReplicaSetStatus{
				SetName: "rs0",
				Members: []collector.MemberStatus{
					{Name: "mongo1:27017", StateStr: "SECONDARY", Health: 1},
				},
			}, nil
		},
	}
	h := handler.NewAnalysisHandler(mc, &mockAnalyzer{})
	c, rec := echoGet("/api/v1/analysis/indexes")

	assert.NoError(t, h.GetIndexAnalysis(c))
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, rec.Body.String(), "ERR_COLLECTOR_NO_PRIMARY")
}

func TestGetLockAnalysis_OK(t *testing.T) {
	var capturedOps []collector.Operation

	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return primaryStatus(), nil
		},
		activeOpsFn: func(_ context.Context, host string, _ collector.OpFilter) ([]collector.Operation, error) {
			return []collector.Operation{
				{Host: host, Namespace: "mydb.orders", WaitingForLock: true},
			}, nil
		},
	}
	ma := &mockAnalyzer{
		locksFn: func(ops []collector.Operation) *analyzer.LockAnalysis {
			capturedOps = ops
			return &analyzer.LockAnalysis{
				HotspotNamespaces: []analyzer.NamespaceLock{
					{Namespace: "mydb.orders", WaitCount: 2},
				},
			}
		},
	}

	h := handler.NewAnalysisHandler(mc, ma)
	c, rec := echoGet("/api/v1/analysis/locks")

	assert.NoError(t, h.GetLockAnalysis(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	// 2 healthy members × 1 op each = 2 ops passed to the analyzer
	assert.Len(t, capturedOps, 2)
}
