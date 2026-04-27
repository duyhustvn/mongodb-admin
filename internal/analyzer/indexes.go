package analyzer

import (
	"fmt"
	"strings"

	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// AnalyzeIndexes identifies unused indexes and suggests new ones from COLLSCAN profiler entries.
func (a *DefaultAnalyzer) AnalyzeIndexes(stats []collector.IndexStat, profiler []collector.ProfilerEntry) *IndexAnalysis {
	analysis := &IndexAnalysis{}

	for _, s := range stats {
		// _id index is always present and always "used" from the driver's perspective;
		// skip it to avoid noise in the unused list.
		if s.Name == "_id_" {
			continue
		}
		if s.AccessCount == 0 {
			analysis.UnusedIndexes = append(analysis.UnusedIndexes, UnusedIndex{
				Host:       s.Host,
				DB:         s.DB,
				Collection: s.Collection,
				IndexName:  s.Name,
				KeySpec:    s.KeySpec,
			})
		}
	}

	seen := map[string]bool{}
	for _, entry := range profiler {
		if !strings.Contains(entry.PlanSummary, "COLLSCAN") {
			continue
		}
		if entry.DocsExamined < 100 {
			continue // too small to matter
		}

		parts := strings.SplitN(entry.Namespace, ".", 2)
		if len(parts) != 2 {
			continue
		}
		key := entry.Namespace
		if seen[key] {
			continue
		}
		seen[key] = true

		analysis.Suggestions = append(analysis.Suggestions, IndexSuggestion{
			DB:         parts[0],
			Collection: parts[1],
			Reason:     fmt.Sprintf("COLLSCAN: %d docs examined, %d ms", entry.DocsExamined, entry.DurationMs),
			QueryShape: entry.Command,
		})
	}

	return analysis
}
