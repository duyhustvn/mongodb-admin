package dto

import (
	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
)

// ReplicationAnalysisResponse is the response for GET /analysis/replication.
// @Description Cluster-wide replication health analysis.
type ReplicationAnalysisResponse struct {
	SetName  string                      `json:"set_name"`
	Primary  string                      `json:"primary"`
	Healthy  bool                        `json:"healthy"`
	Findings []FindingDTO                `json:"findings"`
	Members  []MemberReplicationAnalysis `json:"members"`
}

// MemberReplicationAnalysis is the per-member view in the analysis response.
type MemberReplicationAnalysis struct {
	Host             string  `json:"host"`
	State            string  `json:"state"`
	LagSeconds       float64 `json:"lag_seconds"`
	OplogWindowHours float64 `json:"oplog_window_hours"`
	SyncSource       string  `json:"sync_source,omitempty"`
	IsLagging        bool    `json:"is_lagging"`
	IsCritical       bool    `json:"is_critical"`
}

// IndexAnalysisResponse is the response for GET /analysis/indexes.
// @Description Unused index detection and index suggestions from slow queries.
type IndexAnalysisResponse struct {
	UnusedIndexes []UnusedIndexDTO    `json:"unused_indexes"`
	Suggestions   []IndexSuggestionDTO `json:"suggestions"`
}

// UnusedIndexDTO is an index with zero accesses since last restart.
type UnusedIndexDTO struct {
	Host       string                 `json:"host"`
	DB         string                 `json:"db"`
	Collection string                 `json:"collection"`
	IndexName  string                 `json:"index_name"`
	KeySpec    map[string]interface{} `json:"key_spec"`
}

// IndexSuggestionDTO is a recommended index from COLLSCAN profiler analysis.
type IndexSuggestionDTO struct {
	DB         string `json:"db"`
	Collection string `json:"collection"`
	Reason     string `json:"reason"`
}

// LockAnalysisResponse is the response for GET /analysis/locks.
// @Description Lock contention analysis across all nodes.
type LockAnalysisResponse struct {
	Findings          []FindingDTO      `json:"findings"`
	HotspotNamespaces []NamespaceLockDTO `json:"hotspot_namespaces"`
}

// NamespaceLockDTO describes a namespace with lock-waiting operations.
type NamespaceLockDTO struct {
	Namespace string `json:"namespace"`
	WaitCount int    `json:"wait_count"`
}

// MapReplicationAnalysis converts analyzer output to the analysis DTO.
func MapReplicationAnalysis(a *analyzer.ReplicationAnalysis) ReplicationAnalysisResponse {
	findings := mapFindings(a.Findings)
	members := make([]MemberReplicationAnalysis, 0, len(a.Members))
	for _, m := range a.Members {
		members = append(members, MemberReplicationAnalysis{
			Host:             m.Host,
			State:            m.State,
			LagSeconds:       m.LagSeconds,
			OplogWindowHours: m.OplogWindowHours,
			SyncSource:       m.SyncSource,
			IsLagging:        m.IsLagging,
			IsCritical:       m.IsCritical,
		})
	}
	return ReplicationAnalysisResponse{
		SetName:  a.SetName,
		Primary:  a.PrimaryHost,
		Healthy:  a.Healthy,
		Findings: findings,
		Members:  members,
	}
}

// MapIndexAnalysis converts analyzer output to the index analysis DTO.
func MapIndexAnalysis(a *analyzer.IndexAnalysis) IndexAnalysisResponse {
	unused := make([]UnusedIndexDTO, 0, len(a.UnusedIndexes))
	for _, u := range a.UnusedIndexes {
		unused = append(unused, UnusedIndexDTO{
			Host:       u.Host,
			DB:         u.DB,
			Collection: u.Collection,
			IndexName:  u.IndexName,
			KeySpec:    bsonDToMap(u.KeySpec),
		})
	}

	suggestions := make([]IndexSuggestionDTO, 0, len(a.Suggestions))
	for _, s := range a.Suggestions {
		suggestions = append(suggestions, IndexSuggestionDTO{
			DB:         s.DB,
			Collection: s.Collection,
			Reason:     s.Reason,
		})
	}

	return IndexAnalysisResponse{UnusedIndexes: unused, Suggestions: suggestions}
}

// MapLockAnalysis converts analyzer output to the lock analysis DTO.
func MapLockAnalysis(a *analyzer.LockAnalysis) LockAnalysisResponse {
	hotspots := make([]NamespaceLockDTO, 0, len(a.HotspotNamespaces))
	for _, ns := range a.HotspotNamespaces {
		hotspots = append(hotspots, NamespaceLockDTO{Namespace: ns.Namespace, WaitCount: ns.WaitCount})
	}
	return LockAnalysisResponse{
		Findings:          mapFindings(a.Findings),
		HotspotNamespaces: hotspots,
	}
}

func mapFindings(findings []analyzer.Finding) []FindingDTO {
	out := make([]FindingDTO, 0, len(findings))
	for _, f := range findings {
		out = append(out, FindingDTO{Level: f.Level, Code: f.Code, Message: f.Message})
	}
	return out
}
