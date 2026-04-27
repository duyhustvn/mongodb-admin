package analyzer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/duydinhle/mongo-repl-admin/internal/collector"
	"github.com/duydinhle/mongo-repl-admin/internal/config"
)

func TestAnalyzeLocks_NoContention(t *testing.T) {
	ops := []collector.Operation{
		{Host: "mongo1:27017", Namespace: "mydb.orders", WaitingForLock: false},
		{Host: "mongo1:27017", Namespace: "mydb.users", WaitingForLock: false},
	}

	result := New(config.ThresholdConfig{}, zap.NewNop()).AnalyzeLocks(ops)

	assert.Empty(t, result.Findings)
	assert.Empty(t, result.HotspotNamespaces)
}

func TestAnalyzeLocks_WithContention(t *testing.T) {
	ops := []collector.Operation{
		{Host: "mongo1:27017", Namespace: "mydb.orders", WaitingForLock: true},
		{Host: "mongo1:27017", Namespace: "mydb.orders", WaitingForLock: true},
		{Host: "mongo2:27017", Namespace: "mydb.products", WaitingForLock: true},
		{Host: "mongo1:27017", Namespace: "mydb.logs", WaitingForLock: false}, // not waiting
	}

	result := New(config.ThresholdConfig{}, zap.NewNop()).AnalyzeLocks(ops)

	assert.Len(t, result.Findings, 2)
	assert.Len(t, result.HotspotNamespaces, 2)

	waitByNS := map[string]int{}
	for _, ns := range result.HotspotNamespaces {
		waitByNS[ns.Namespace] = ns.WaitCount
	}
	assert.Equal(t, 2, waitByNS["mydb.orders"])
	assert.Equal(t, 1, waitByNS["mydb.products"])
}

func TestAnalyzeLocks_EmptyOps(t *testing.T) {
	result := New(config.ThresholdConfig{}, zap.NewNop()).AnalyzeLocks(nil)

	assert.Empty(t, result.Findings)
	assert.Empty(t, result.HotspotNamespaces)
}
