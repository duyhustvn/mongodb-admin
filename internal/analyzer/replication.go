package analyzer

import (
	"fmt"

	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// AnalyzeReplication evaluates replica set health and computes per-member lag.
func (a *DefaultAnalyzer) AnalyzeReplication(status *collector.ReplicaSetStatus) *ReplicationAnalysis {
	analysis := &ReplicationAnalysis{
		SetName: status.SetName,
		Healthy: true,
	}

	// Locate the primary optime to compute secondary lag.
	var primaryOptimeNano int64
	for _, m := range status.Members {
		if m.StateStr == "PRIMARY" {
			analysis.PrimaryHost = m.Name
			primaryOptimeNano = m.OptimeDate.UnixNano()
			break
		}
	}

	for _, m := range status.Members {
		mri := MemberReplicationInfo{
			Host:       m.Name,
			State:      m.StateStr,
			SyncSource: m.SyncSourceHost,
		}

		if m.Health == 0 {
			analysis.Healthy = false
			analysis.Findings = append(analysis.Findings, Finding{
				Level:   "critical",
				Code:    "NODE_UNHEALTHY",
				Message: fmt.Sprintf("node %s is unhealthy (state: %s)", m.Name, m.StateStr),
			})
		}

		if m.StateStr == "SECONDARY" && primaryOptimeNano > 0 {
			lag := float64(primaryOptimeNano-m.OptimeDate.UnixNano()) / 1e9
			if lag < 0 {
				lag = 0
			}
			mri.LagSeconds = lag

			switch {
			case lag >= a.thresholds.ReplicationLagCriticalSeconds:
				mri.IsLagging = true
				mri.IsCritical = true
				analysis.Healthy = false
				analysis.Findings = append(analysis.Findings, Finding{
					Level:   "critical",
					Code:    "REPLICATION_LAG_CRITICAL",
					Message: fmt.Sprintf("node %s lag %.1fs exceeds critical threshold %.1fs", m.Name, lag, a.thresholds.ReplicationLagCriticalSeconds),
				})
			case lag >= a.thresholds.ReplicationLagWarnSeconds:
				mri.IsLagging = true
				analysis.Findings = append(analysis.Findings, Finding{
					Level:   "warn",
					Code:    "REPLICATION_LAG_WARN",
					Message: fmt.Sprintf("node %s lag %.1fs exceeds warn threshold %.1fs", m.Name, lag, a.thresholds.ReplicationLagWarnSeconds),
				})
			}
		}

		analysis.Members = append(analysis.Members, mri)
	}

	if analysis.PrimaryHost == "" {
		analysis.Healthy = false
		analysis.Findings = append(analysis.Findings, Finding{
			Level:   "critical",
			Code:    "NO_PRIMARY",
			Message: "no PRIMARY member found in replica set",
		})
	}

	return analysis
}
