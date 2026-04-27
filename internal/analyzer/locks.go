package analyzer

import (
	"fmt"

	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// AnalyzeLocks finds namespaces with operations waiting for a lock.
func (a *DefaultAnalyzer) AnalyzeLocks(ops []collector.Operation) *LockAnalysis {
	analysis := &LockAnalysis{}

	nsCount := map[string]int{}
	for _, op := range ops {
		if op.WaitingForLock {
			nsCount[op.Namespace]++
		}
	}

	for ns, count := range nsCount {
		analysis.HotspotNamespaces = append(analysis.HotspotNamespaces, NamespaceLock{
			Namespace: ns,
			WaitCount: count,
		})
		analysis.Findings = append(analysis.Findings, Finding{
			Level:   "warn",
			Code:    "LOCK_CONTENTION",
			Message: fmt.Sprintf("namespace %s has %d operation(s) waiting for lock", ns, count),
		})
	}

	return analysis
}
