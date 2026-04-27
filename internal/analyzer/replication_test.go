package analyzer

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/duydinhle/mongo-repl-admin/internal/collector"
	"github.com/duydinhle/mongo-repl-admin/internal/config"
)

func newAnalyzer() *DefaultAnalyzer {
	return New(config.ThresholdConfig{
		ReplicationLagWarnSeconds:     10,
		ReplicationLagCriticalSeconds: 60,
	}, zap.NewNop())
}

func TestAnalyzeReplication_Healthy(t *testing.T) {
	now := time.Now()
	status := &collector.ReplicaSetStatus{
		SetName: "rs0",
		Members: []collector.MemberStatus{
			{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1, OptimeDate: now},
			{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1, OptimeDate: now.Add(-2 * time.Second)},
			{Name: "mongo3:27017", StateStr: "SECONDARY", Health: 1, OptimeDate: now.Add(-1 * time.Second)},
		},
	}

	result := newAnalyzer().AnalyzeReplication(status)

	assert.True(t, result.Healthy)
	assert.Equal(t, "rs0", result.SetName)
	assert.Equal(t, "mongo1:27017", result.PrimaryHost)
	assert.Empty(t, result.Findings)
	assert.Len(t, result.Members, 3)
	// secondary lag ~2s — well below warn threshold of 10s
	assert.InDelta(t, 2.0, result.Members[1].LagSeconds, 0.5)
	assert.False(t, result.Members[1].IsLagging)
}

func TestAnalyzeReplication_LagWarn(t *testing.T) {
	now := time.Now()
	status := &collector.ReplicaSetStatus{
		SetName: "rs0",
		Members: []collector.MemberStatus{
			{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1, OptimeDate: now},
			{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1, OptimeDate: now.Add(-15 * time.Second)},
		},
	}

	result := newAnalyzer().AnalyzeReplication(status)

	// warn lag does not flip the Healthy flag
	assert.True(t, result.Healthy)
	assert.Len(t, result.Findings, 1)
	assert.Equal(t, "warn", result.Findings[0].Level)
	assert.Equal(t, "REPLICATION_LAG_WARN", result.Findings[0].Code)
	assert.True(t, result.Members[1].IsLagging)
	assert.False(t, result.Members[1].IsCritical)
}

func TestAnalyzeReplication_LagCritical(t *testing.T) {
	now := time.Now()
	status := &collector.ReplicaSetStatus{
		SetName: "rs0",
		Members: []collector.MemberStatus{
			{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1, OptimeDate: now},
			{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1, OptimeDate: now.Add(-90 * time.Second)},
		},
	}

	result := newAnalyzer().AnalyzeReplication(status)

	assert.False(t, result.Healthy)
	assert.Len(t, result.Findings, 1)
	assert.Equal(t, "critical", result.Findings[0].Level)
	assert.Equal(t, "REPLICATION_LAG_CRITICAL", result.Findings[0].Code)
	assert.True(t, result.Members[1].IsLagging)
	assert.True(t, result.Members[1].IsCritical)
}

func TestAnalyzeReplication_UnhealthyNode(t *testing.T) {
	now := time.Now()
	status := &collector.ReplicaSetStatus{
		SetName: "rs0",
		Members: []collector.MemberStatus{
			{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1, OptimeDate: now},
			{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 0, OptimeDate: now},
		},
	}

	result := newAnalyzer().AnalyzeReplication(status)

	assert.False(t, result.Healthy)
	assert.Len(t, result.Findings, 1)
	assert.Equal(t, "critical", result.Findings[0].Level)
	assert.Equal(t, "NODE_UNHEALTHY", result.Findings[0].Code)
}

func TestAnalyzeReplication_NoPrimary(t *testing.T) {
	status := &collector.ReplicaSetStatus{
		SetName: "rs0",
		Members: []collector.MemberStatus{
			{Name: "mongo1:27017", StateStr: "SECONDARY", Health: 1},
			{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1},
		},
	}

	result := newAnalyzer().AnalyzeReplication(status)

	assert.False(t, result.Healthy)
	assert.Empty(t, result.PrimaryHost)
	codes := make([]string, len(result.Findings))
	for i, f := range result.Findings {
		codes[i] = f.Code
	}
	assert.Contains(t, codes, "NO_PRIMARY")
}
