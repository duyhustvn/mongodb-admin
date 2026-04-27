package dto

import (
	"time"

	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// ClusterStatusResponse is the response for GET /cluster/status.
// @Description Replica set status with per-member health and lag.
type ClusterStatusResponse struct {
	SetName string               `json:"set_name"`
	MyState int                  `json:"my_state"`
	Healthy bool                 `json:"healthy"`
	Primary string               `json:"primary"`
	Members []MemberStatusDTO    `json:"members"`
}

// MemberStatusDTO describes a single replica set member.
type MemberStatusDTO struct {
	ID            int       `json:"id"`
	Host          string    `json:"host"`
	State         string    `json:"state"`
	Health        int       `json:"health"`
	UptimeSeconds int64     `json:"uptime_seconds"`
	LagSeconds    float64   `json:"lag_seconds"`
	SyncSource    string    `json:"sync_source,omitempty"`
	ElectionDate  time.Time `json:"election_date,omitempty"`
	Self          bool      `json:"self"`
}

// ReplicationResponse is the response for GET /cluster/replication.
// @Description Per-member replication lag and oplog window.
type ReplicationResponse struct {
	SetName  string                `json:"set_name"`
	Primary  string                `json:"primary"`
	Healthy  bool                  `json:"healthy"`
	Findings []FindingDTO          `json:"findings"`
	Members  []MemberReplicationDTO `json:"members"`
}

// MemberReplicationDTO is the per-member view in the replication response.
type MemberReplicationDTO struct {
	Host             string  `json:"host"`
	State            string  `json:"state"`
	LagSeconds       float64 `json:"lag_seconds"`
	OplogWindowHours float64 `json:"oplog_window_hours"`
	SyncSource       string  `json:"sync_source,omitempty"`
	IsLagging        bool    `json:"is_lagging"`
	IsCritical       bool    `json:"is_critical"`
}

// FindingDTO is a single diagnostic result in an analysis response.
type FindingDTO struct {
	Level   string `json:"level"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// MapClusterStatus converts raw replica set status to the API DTO.
func MapClusterStatus(status *collector.ReplicaSetStatus, analysis *analyzer.ReplicationAnalysis) ClusterStatusResponse {
	lagByHost := map[string]float64{}
	for _, m := range analysis.Members {
		lagByHost[m.Host] = m.LagSeconds
	}

	members := make([]MemberStatusDTO, 0, len(status.Members))
	for _, m := range status.Members {
		members = append(members, MemberStatusDTO{
			ID:            m.ID,
			Host:          m.Name,
			State:         m.StateStr,
			Health:        m.Health,
			UptimeSeconds: m.UptimeSeconds,
			LagSeconds:    lagByHost[m.Name],
			SyncSource:    m.SyncSourceHost,
			ElectionDate:  m.ElectionDate,
			Self:          m.Self,
		})
	}

	return ClusterStatusResponse{
		SetName: status.SetName,
		MyState: status.MyState,
		Healthy: analysis.Healthy,
		Primary: analysis.PrimaryHost,
		Members: members,
	}
}

// MapReplication converts analyzer output (with oplog windows) to the replication DTO.
func MapReplication(analysis *analyzer.ReplicationAnalysis) ReplicationResponse {
	findings := make([]FindingDTO, 0, len(analysis.Findings))
	for _, f := range analysis.Findings {
		findings = append(findings, FindingDTO{Level: f.Level, Code: f.Code, Message: f.Message})
	}

	members := make([]MemberReplicationDTO, 0, len(analysis.Members))
	for _, m := range analysis.Members {
		members = append(members, MemberReplicationDTO{
			Host:             m.Host,
			State:            m.State,
			LagSeconds:       m.LagSeconds,
			OplogWindowHours: m.OplogWindowHours,
			SyncSource:       m.SyncSource,
			IsLagging:        m.IsLagging,
			IsCritical:       m.IsCritical,
		})
	}

	return ReplicationResponse{
		SetName:  analysis.SetName,
		Primary:  analysis.PrimaryHost,
		Healthy:  analysis.Healthy,
		Findings: findings,
		Members:  members,
	}
}
