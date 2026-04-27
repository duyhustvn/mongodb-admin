package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/duydinhle/mongo-repl-admin/api/dto"
	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// ClusterHandler serves cluster-level read endpoints.
type ClusterHandler struct {
	collector collector.Collector
	analyzer  analyzer.Analyzer
}

// NewClusterHandler creates a ClusterHandler with the given dependencies.
func NewClusterHandler(c collector.Collector, a analyzer.Analyzer) *ClusterHandler {
	return &ClusterHandler{collector: c, analyzer: a}
}

// RegisterClusterRoutes mounts all cluster routes on the given group.
func RegisterClusterRoutes(g *echo.Group, h *ClusterHandler) {
	g.GET("/cluster/status", h.GetClusterStatus)
	g.GET("/cluster/replication", h.GetReplication)
}

// GetClusterStatus godoc
// @Summary      Get replica set status
// @Description  Returns health, state, uptime and replication lag for every replica set member.
// @Tags         cluster
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=dto.ClusterStatusResponse}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Failure      503  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /cluster/status [get]
func (h *ClusterHandler) GetClusterStatus(c echo.Context) error {
	ctx := c.Request().Context()

	status, err := h.collector.GetReplicaSetStatus(ctx)
	if err != nil {
		return dto.ErrorResp(c, http.StatusServiceUnavailable, "ERR_COLLECTOR_STATUS", err.Error())
	}

	analysis := h.analyzer.AnalyzeReplication(status)
	return dto.OK(c, dto.MapClusterStatus(status, analysis))
}

// GetReplication godoc
// @Summary      Get replication details
// @Description  Returns per-member replication lag, oplog window, and sync source.
//               Computes lag from optimeDate diff against the primary.
// @Tags         cluster
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=dto.ReplicationResponse}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Failure      503  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /cluster/replication [get]
func (h *ClusterHandler) GetReplication(c echo.Context) error {
	ctx := c.Request().Context()

	status, err := h.collector.GetReplicaSetStatus(ctx)
	if err != nil {
		return dto.ErrorResp(c, http.StatusServiceUnavailable, "ERR_COLLECTOR_STATUS", err.Error())
	}

	analysis := h.analyzer.AnalyzeReplication(status)

	// Enrich each member with oplog window (best-effort; failures don't block the response).
	for i, m := range analysis.Members {
		window, err := h.collector.GetOplogWindow(ctx, m.Host)
		if err == nil {
			analysis.Members[i].OplogWindowHours = window
		}
	}

	return dto.OK(c, dto.MapReplication(analysis))
}
