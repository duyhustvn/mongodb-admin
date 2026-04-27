package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/duydinhle/mongo-repl-admin/api/dto"
	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// NodeHandler serves per-node read endpoints.
type NodeHandler struct {
	collector collector.Collector
	analyzer  analyzer.Analyzer
}

// NewNodeHandler creates a NodeHandler with the given dependencies.
func NewNodeHandler(c collector.Collector, a analyzer.Analyzer) *NodeHandler {
	return &NodeHandler{collector: c, analyzer: a}
}

// RegisterNodeRoutes mounts all node routes on the given group.
func RegisterNodeRoutes(g *echo.Group, h *NodeHandler) {
	g.GET("/nodes", h.GetNodes)
	g.GET("/nodes/:node/metrics", h.GetNodeMetrics)
	g.GET("/nodes/:node/operations", h.GetNodeOperations)
	g.GET("/nodes/:node/indexes", h.GetNodeIndexes)
	g.GET("/nodes/:node/profiler", h.GetNodeProfiler)
}

// GetNodes godoc
// @Summary      List replica set nodes
// @Description  Returns every node in the replica set with its current state and health.
// @Tags         nodes
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=[]dto.NodeSummaryDTO}
// @Failure      503  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /nodes [get]
func (h *NodeHandler) GetNodes(c echo.Context) error {
	ctx := c.Request().Context()

	status, err := h.collector.GetReplicaSetStatus(ctx)
	if err != nil {
		return dto.ErrorResp(c, http.StatusServiceUnavailable, "ERR_COLLECTOR_STATUS", err.Error())
	}

	nodes := dto.MapNodeSummaries(status.Members)
	return dto.OKList(c, nodes, dto.Meta{Total: len(nodes), Page: 1, PageSize: len(nodes)})
}

// GetNodeMetrics godoc
// @Summary      Get node performance metrics
// @Description  Returns connections, opcounters, memory, WiredTiger cache, lock queues,
//               and network I/O from serverStatus for the given node.
// @Tags         nodes
// @Produce      json
// @Param        node  path  string  true  "Node host:port (URL-encoded colon, e.g. mongo1%3A27017)"
// @Success      200   {object}  dto.APIResponse{data=dto.NodeMetricsDTO}
// @Failure      404   {object}  dto.APIResponse{error=dto.APIError}
// @Failure      500   {object}  dto.APIResponse{error=dto.APIError}
// @Router       /nodes/{node}/metrics [get]
func (h *NodeHandler) GetNodeMetrics(c echo.Context) error {
	ctx := c.Request().Context()
	host := c.Param("node")

	metrics, err := h.collector.GetNodeMetrics(ctx, host)
	if err != nil {
		return dto.ErrorResp(c, http.StatusNotFound, "ERR_COLLECTOR_NODE_NOT_FOUND", err.Error())
	}

	return dto.OK(c, dto.MapNodeMetrics(metrics))
}

// GetNodeOperations godoc
// @Summary      List active operations on a node
// @Description  Returns currently-running operations from currentOp,
//               with optional filters for duration, namespace, and op type.
// @Tags         nodes
// @Produce      json
// @Param        node             path   string  true   "Node host:port"
// @Param        min_duration_ms  query  int     false  "Minimum duration in ms"   default(0)
// @Param        namespace        query  string  false  "Filter by namespace (db.collection)"
// @Param        op_type          query  string  false  "Filter by op type"  Enums(query,insert,update,delete,command)
// @Success      200  {object}  dto.APIResponse{data=[]dto.OperationDTO}
// @Failure      404  {object}  dto.APIResponse{error=dto.APIError}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /nodes/{node}/operations [get]
func (h *NodeHandler) GetNodeOperations(c echo.Context) error {
	ctx := c.Request().Context()
	host := c.Param("node")

	var minDurMs int64
	if v := c.QueryParam("min_duration_ms"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			minDurMs = n
		}
	}

	filter := collector.OpFilter{
		MinDurationMs: minDurMs,
		Namespace:     c.QueryParam("namespace"),
		OpType:        c.QueryParam("op_type"),
	}

	ops, err := h.collector.GetActiveOperations(ctx, host, filter)
	if err != nil {
		return dto.ErrorResp(c, http.StatusNotFound, "ERR_COLLECTOR_NODE_NOT_FOUND", err.Error())
	}

	result := dto.MapOperations(ops)
	return dto.OKList(c, result, dto.Meta{Total: len(result), Page: 1, PageSize: len(result)})
}

// GetNodeIndexes godoc
// @Summary      Get index stats for a node
// @Description  Returns $indexStats for every user collection on the given node.
//               Access count of 0 may indicate an unused index.
// @Tags         nodes
// @Produce      json
// @Param        node  path  string  true  "Node host:port"
// @Success      200   {object}  dto.APIResponse{data=[]dto.IndexStatDTO}
// @Failure      404   {object}  dto.APIResponse{error=dto.APIError}
// @Failure      500   {object}  dto.APIResponse{error=dto.APIError}
// @Router       /nodes/{node}/indexes [get]
func (h *NodeHandler) GetNodeIndexes(c echo.Context) error {
	ctx := c.Request().Context()
	host := c.Param("node")

	stats, err := h.collector.GetAllIndexStats(ctx, host)
	if err != nil {
		return dto.ErrorResp(c, http.StatusNotFound, "ERR_COLLECTOR_NODE_NOT_FOUND", err.Error())
	}

	result := dto.MapIndexStats(stats)
	return dto.OKList(c, result, dto.Meta{Total: len(result), Page: 1, PageSize: len(result)})
}

// GetNodeProfiler godoc
// @Summary      Get profiler slow queries from a node
// @Description  Returns recent slow-query records from system.profile.
//               Pass ?db= to scope to a single database; omit for all user databases.
//               Profiling must be enabled on the target database (db.setProfilingLevel(1)).
// @Tags         nodes
// @Produce      json
// @Param        node   path   string  true   "Node host:port"
// @Param        db     query  string  false  "Database name (empty = all user databases)"
// @Param        limit  query  int     false  "Max entries to return"  default(50)
// @Success      200    {object}  dto.APIResponse{data=[]dto.ProfilerEntryDTO}
// @Failure      404    {object}  dto.APIResponse{error=dto.APIError}
// @Failure      500    {object}  dto.APIResponse{error=dto.APIError}
// @Router       /nodes/{node}/profiler [get]
func (h *NodeHandler) GetNodeProfiler(c echo.Context) error {
	ctx := c.Request().Context()
	host := c.Param("node")
	db := c.QueryParam("db")

	limit := 50
	if v := c.QueryParam("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	entries, err := h.collector.GetProfilerEntries(ctx, host, db, limit)
	if err != nil {
		return dto.ErrorResp(c, http.StatusNotFound, "ERR_COLLECTOR_NODE_NOT_FOUND", err.Error())
	}

	result := dto.MapProfilerEntries(entries)
	return dto.OKList(c, result, dto.Meta{Total: len(result), Page: 1, PageSize: len(result)})
}
