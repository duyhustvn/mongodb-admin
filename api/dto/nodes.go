package dto

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// bsonDToMap converts a bson.D (ordered key-value slice) to a plain map,
// producing readable JSON like {"field":1} instead of [{"Key":"field","Value":1}].
func bsonDToMap(d bson.D) map[string]interface{} {
	m := make(map[string]interface{}, len(d))
	for _, e := range d {
		m[e.Key] = e.Value
	}
	return m
}

// NodeSummaryDTO is a lightweight node descriptor for the list endpoint.
type NodeSummaryDTO struct {
	Host     string `json:"host"`
	State    string `json:"state"`
	Health   int    `json:"health"`
	Self     bool   `json:"self"`
}

// NodeMetricsDTO is the full per-node performance payload.
// @Description Per-node serverStatus metrics.
type NodeMetricsDTO struct {
	Host          string             `json:"host"`
	UptimeSeconds int64              `json:"uptime_seconds"`
	Connections   ConnectionsDTO     `json:"connections"`
	Opcounters    OpcountersDTO      `json:"opcounters"`
	Memory        MemoryDTO          `json:"memory"`
	WiredTiger    WiredTigerCacheDTO `json:"wiredtiger_cache"`
	Queues        QueuesDTO          `json:"queues"`
	Network       NetworkDTO         `json:"network"`
}

type ConnectionsDTO struct {
	Current      int64 `json:"current"`
	Available    int64 `json:"available"`
	TotalCreated int64 `json:"total_created"`
}

type OpcountersDTO struct {
	Insert  int64 `json:"insert"`
	Query   int64 `json:"query"`
	Update  int64 `json:"update"`
	Delete  int64 `json:"delete"`
	GetMore int64 `json:"getmore"`
	Command int64 `json:"command"`
}

type MemoryDTO struct {
	ResidentMB int64 `json:"resident_mb"`
	VirtualMB  int64 `json:"virtual_mb"`
}

type WiredTigerCacheDTO struct {
	BytesInUse int64 `json:"bytes_in_use"`
	BytesMax   int64 `json:"bytes_max"`
	Evictions  int64 `json:"evictions"`
}

type QueuesDTO struct {
	Readers int64 `json:"readers"`
	Writers int64 `json:"writers"`
}

type NetworkDTO struct {
	BytesIn  int64 `json:"bytes_in"`
	BytesOut int64 `json:"bytes_out"`
}

// OperationDTO represents one running operation.
type OperationDTO struct {
	OpID           interface{} `json:"op_id"`
	Type           string      `json:"type"`
	Host           string      `json:"host"`
	Namespace      string      `json:"namespace"`
	DurationMs     int64       `json:"duration_ms"`
	SecsRunning    float64     `json:"secs_running"`
	WaitingForLock bool        `json:"waiting_for_lock"`
	Client         string      `json:"client,omitempty"`
	AppName        string      `json:"app_name,omitempty"`
}

// IndexStatDTO is a single index entry for the indexes endpoint.
type IndexStatDTO struct {
	DB          string                 `json:"db"`
	Collection  string                 `json:"collection"`
	Name        string                 `json:"name"`
	KeySpec     map[string]interface{} `json:"key_spec"`
	AccessCount int64                  `json:"access_count"`
	Since       time.Time              `json:"since"`
}

// ProfilerEntryDTO is a slow-query record for the profiler endpoint.
type ProfilerEntryDTO struct {
	Op           string    `json:"op"`
	Namespace    string    `json:"namespace"`
	Timestamp    time.Time `json:"timestamp"`
	DurationMs   int64     `json:"duration_ms"`
	PlanSummary  string    `json:"plan_summary"`
	KeysExamined int64     `json:"keys_examined"`
	DocsExamined int64     `json:"docs_examined"`
	Returned     int64     `json:"returned"`
}

// MapNodeSummaries converts replica set members to the node list DTO.
func MapNodeSummaries(members []collector.MemberStatus) []NodeSummaryDTO {
	out := make([]NodeSummaryDTO, 0, len(members))
	for _, m := range members {
		out = append(out, NodeSummaryDTO{
			Host:   m.Name,
			State:  m.StateStr,
			Health: m.Health,
			Self:   m.Self,
		})
	}
	return out
}

// MapNodeMetrics converts a collector.NodeMetrics to the API DTO.
func MapNodeMetrics(m *collector.NodeMetrics) NodeMetricsDTO {
	return NodeMetricsDTO{
		Host:          m.Host,
		UptimeSeconds: m.UptimeSeconds,
		Connections: ConnectionsDTO{
			Current:      m.CurrentConnections,
			Available:    m.AvailableConnections,
			TotalCreated: m.TotalCreatedConnections,
		},
		Opcounters: OpcountersDTO{
			Insert:  m.OpsInsert,
			Query:   m.OpsQuery,
			Update:  m.OpsUpdate,
			Delete:  m.OpsDelete,
			GetMore: m.OpsGetMore,
			Command: m.OpsCommand,
		},
		Memory: MemoryDTO{
			ResidentMB: m.ResidentMB,
			VirtualMB:  m.VirtualMB,
		},
		WiredTiger: WiredTigerCacheDTO{
			BytesInUse: m.CacheBytesInUse,
			BytesMax:   m.CacheBytesMax,
			Evictions:  m.CacheEvictions,
		},
		Queues: QueuesDTO{
			Readers: m.ReadQueueLength,
			Writers: m.WriteQueueLength,
		},
		Network: NetworkDTO{
			BytesIn:  m.NetworkBytesIn,
			BytesOut: m.NetworkBytesOut,
		},
	}
}

// MapOperations converts collector.Operation slice to the API DTO slice.
func MapOperations(ops []collector.Operation) []OperationDTO {
	out := make([]OperationDTO, 0, len(ops))
	for _, o := range ops {
		out = append(out, OperationDTO{
			OpID:           o.OpID,
			Type:           o.Type,
			Host:           o.Host,
			Namespace:      o.Namespace,
			DurationMs:     o.DurationMs,
			SecsRunning:    o.SecsRunning,
			WaitingForLock: o.WaitingForLock,
			Client:         o.Client,
			AppName:        o.AppName,
		})
	}
	return out
}

// MapIndexStats converts collector.IndexStat slice to the API DTO slice.
func MapIndexStats(stats []collector.IndexStat) []IndexStatDTO {
	out := make([]IndexStatDTO, 0, len(stats))
	for _, s := range stats {
		out = append(out, IndexStatDTO{
			DB:          s.DB,
			Collection:  s.Collection,
			Name:        s.Name,
			KeySpec:     bsonDToMap(s.KeySpec),
			AccessCount: s.AccessCount,
			Since:       s.Since,
		})
	}
	return out
}

// MapProfilerEntries converts collector.ProfilerEntry slice to the API DTO slice.
func MapProfilerEntries(entries []collector.ProfilerEntry) []ProfilerEntryDTO {
	out := make([]ProfilerEntryDTO, 0, len(entries))
	for _, e := range entries {
		out = append(out, ProfilerEntryDTO{
			Op:           e.Op,
			Namespace:    e.Namespace,
			Timestamp:    e.Ts,
			DurationMs:   e.DurationMs,
			PlanSummary:  e.PlanSummary,
			KeysExamined: e.KeysExamined,
			DocsExamined: e.DocsExamined,
			Returned:     e.Returned,
		})
	}
	return out
}
