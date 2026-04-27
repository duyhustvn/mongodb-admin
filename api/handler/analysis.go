package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/duydinhle/mongo-repl-admin/api/dto"
	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// AnalysisHandler serves cluster-wide analysis endpoints.
type AnalysisHandler struct {
	collector collector.Collector
	analyzer  analyzer.Analyzer
}

// NewAnalysisHandler creates an AnalysisHandler with the given dependencies.
func NewAnalysisHandler(c collector.Collector, a analyzer.Analyzer) *AnalysisHandler {
	return &AnalysisHandler{collector: c, analyzer: a}
}

// RegisterAnalysisRoutes mounts all analysis routes on the given group.
func RegisterAnalysisRoutes(g *echo.Group, h *AnalysisHandler) {
	g.GET("/analysis/replication", h.GetReplicationAnalysis)
	g.GET("/analysis/indexes", h.GetIndexAnalysis)
	g.GET("/analysis/locks", h.GetLockAnalysis)
}

// GetReplicationAnalysis godoc
// @Summary      Analyze replication health
// @Description  Evaluates replication lag and node health across the replica set.
//               Returns findings with warn/critical severity levels.
// @Tags         analysis
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=dto.ReplicationAnalysisResponse}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Failure      503  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /analysis/replication [get]
func (h *AnalysisHandler) GetReplicationAnalysis(c echo.Context) error {
	ctx := c.Request().Context()

	status, err := h.collector.GetReplicaSetStatus(ctx)
	if err != nil {
		return dto.ErrorResp(c, http.StatusServiceUnavailable, "ERR_COLLECTOR_STATUS", err.Error())
	}

	analysis := h.analyzer.AnalyzeReplication(status)

	for i, m := range analysis.Members {
		if window, err := h.collector.GetOplogWindow(ctx, m.Host); err == nil {
			analysis.Members[i].OplogWindowHours = window
		}
	}

	return dto.OK(c, dto.MapReplicationAnalysis(analysis))
}

// GetIndexAnalysis godoc
// @Summary      Analyze index usage
// @Description  Returns indexes with zero accesses (candidates for removal) and
//               index suggestions derived from COLLSCAN profiler entries on the primary node.
// @Tags         analysis
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=dto.IndexAnalysisResponse}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Failure      503  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /analysis/indexes [get]
func (h *AnalysisHandler) GetIndexAnalysis(c echo.Context) error {
	ctx := c.Request().Context()

	status, err := h.collector.GetReplicaSetStatus(ctx)
	if err != nil {
		return dto.ErrorResp(c, http.StatusServiceUnavailable, "ERR_COLLECTOR_STATUS", err.Error())
	}

	primaryHost := primaryFromStatus(status)
	if primaryHost == "" {
		return dto.ErrorResp(c, http.StatusServiceUnavailable, "ERR_COLLECTOR_NO_PRIMARY", "no PRIMARY found in replica set")
	}

	stats, err := h.collector.GetAllIndexStats(ctx, primaryHost)
	if err != nil {
		return dto.ErrorResp(c, http.StatusInternalServerError, "ERR_COLLECTOR_INDEXES", err.Error())
	}

	// Profiler entries are best-effort: silently proceed with nil if disabled.
	profiler, _ := h.collector.GetProfilerEntries(ctx, primaryHost, "", 200)

	analysis := h.analyzer.AnalyzeIndexes(stats, profiler)
	return dto.OK(c, dto.MapIndexAnalysis(analysis))
}

// GetLockAnalysis godoc
// @Summary      Analyze lock contention
// @Description  Collects active operations from all healthy nodes and identifies
//               namespaces with operations waiting for a lock.
// @Tags         analysis
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=dto.LockAnalysisResponse}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Failure      503  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /analysis/locks [get]
func (h *AnalysisHandler) GetLockAnalysis(c echo.Context) error {
	ctx := c.Request().Context()

	status, err := h.collector.GetReplicaSetStatus(ctx)
	if err != nil {
		return dto.ErrorResp(c, http.StatusServiceUnavailable, "ERR_COLLECTOR_STATUS", err.Error())
	}

	var allOps []collector.Operation
	for _, m := range status.Members {
		if m.Health != 1 {
			continue
		}
		ops, err := h.collector.GetActiveOperations(ctx, m.Name, collector.OpFilter{})
		if err != nil {
			continue // skip unreachable nodes
		}
		allOps = append(allOps, ops...)
	}

	analysis := h.analyzer.AnalyzeLocks(allOps)
	return dto.OK(c, dto.MapLockAnalysis(analysis))
}

// primaryFromStatus finds the PRIMARY host name from a replica set status.
func primaryFromStatus(status *collector.ReplicaSetStatus) string {
	for _, m := range status.Members {
		if m.StateStr == "PRIMARY" {
			return m.Name
		}
	}
	return ""
}
