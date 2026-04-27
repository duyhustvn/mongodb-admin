package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"

	"github.com/duydinhle/mongo-repl-admin/api/handler"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// echoGetWithNode builds an Echo context and sets the :node path param.
func echoGetWithNode(target, host string) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("node")
	c.SetParamValues(host)
	return c, rec
}

func TestGetNodes_OK(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return &collector.ReplicaSetStatus{
				SetName: "rs0",
				Members: []collector.MemberStatus{
					{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1},
					{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1},
					{Name: "mongo3:27017", StateStr: "SECONDARY", Health: 1},
				},
			}, nil
		},
	}

	h := handler.NewNodeHandler(mc, &mockAnalyzer{})
	c, rec := echoGet("/api/v1/nodes")

	assert.NoError(t, h.GetNodes(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), "mongo1:27017")
	assert.Contains(t, rec.Body.String(), `"total":3`)
}

func TestGetNodes_CollectorError(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return nil, errors.New("no quorum")
		},
	}
	h := handler.NewNodeHandler(mc, &mockAnalyzer{})
	c, rec := echoGet("/api/v1/nodes")

	assert.NoError(t, h.GetNodes(c))
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

func TestGetNodeMetrics_OK(t *testing.T) {
	mc := &mockCollector{
		nodeMetricsFn: func(_ context.Context, host string) (*collector.NodeMetrics, error) {
			return &collector.NodeMetrics{
				Host:          host,
				UptimeSeconds: 3600,
				ResidentMB:    512,
			}, nil
		},
	}

	h := handler.NewNodeHandler(mc, &mockAnalyzer{})
	c, rec := echoGetWithNode("/api/v1/nodes/mongo1%3A27017/metrics", "mongo1:27017")

	assert.NoError(t, h.GetNodeMetrics(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), `"uptime_seconds":3600`)
}

func TestGetNodeMetrics_NotFound(t *testing.T) {
	mc := &mockCollector{
		nodeMetricsFn: func(_ context.Context, host string) (*collector.NodeMetrics, error) {
			return nil, errors.New("host not configured")
		},
	}
	h := handler.NewNodeHandler(mc, &mockAnalyzer{})
	c, rec := echoGetWithNode("/api/v1/nodes/unknown%3A27017/metrics", "unknown:27017")

	assert.NoError(t, h.GetNodeMetrics(c))
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), "ERR_COLLECTOR_NODE_NOT_FOUND")
}

func TestGetNodeOperations_OK(t *testing.T) {
	mc := &mockCollector{
		activeOpsFn: func(_ context.Context, host string, _ collector.OpFilter) ([]collector.Operation, error) {
			return []collector.Operation{
				{Host: host, Namespace: "mydb.orders", DurationMs: 1500, WaitingForLock: false},
				{Host: host, Namespace: "mydb.users", DurationMs: 500, WaitingForLock: true},
			}, nil
		},
	}
	h := handler.NewNodeHandler(mc, &mockAnalyzer{})
	c, rec := echoGetWithNode("/api/v1/nodes/mongo1%3A27017/operations", "mongo1:27017")

	assert.NoError(t, h.GetNodeOperations(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), `"total":2`)
}

func TestGetNodeOperations_FiltersPassedThrough(t *testing.T) {
	var capturedFilter collector.OpFilter
	mc := &mockCollector{
		activeOpsFn: func(_ context.Context, _ string, f collector.OpFilter) ([]collector.Operation, error) {
			capturedFilter = f
			return []collector.Operation{}, nil
		},
	}
	h := handler.NewNodeHandler(mc, &mockAnalyzer{})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/mongo1%3A27017/operations?min_duration_ms=2000&op_type=query&namespace=mydb.orders", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("node")
	c.SetParamValues("mongo1:27017")

	assert.NoError(t, h.GetNodeOperations(c))
	assert.Equal(t, int64(2000), capturedFilter.MinDurationMs)
	assert.Equal(t, "query", capturedFilter.OpType)
	assert.Equal(t, "mydb.orders", capturedFilter.Namespace)
}

func TestGetNodeIndexes_OK(t *testing.T) {
	mc := &mockCollector{
		indexStatsFn: func(_ context.Context, _ string) ([]collector.IndexStat, error) {
			return []collector.IndexStat{
				{DB: "mydb", Collection: "orders", Name: "_id_", AccessCount: 500},
				{DB: "mydb", Collection: "orders", Name: "idx_status", AccessCount: 0},
			}, nil
		},
	}
	h := handler.NewNodeHandler(mc, &mockAnalyzer{})
	c, rec := echoGetWithNode("/api/v1/nodes/mongo1%3A27017/indexes", "mongo1:27017")

	assert.NoError(t, h.GetNodeIndexes(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), `"total":2`)
}

func TestGetNodeProfiler_OK(t *testing.T) {
	mc := &mockCollector{
		profilerFn: func(_ context.Context, _ string, _ string, limit int) ([]collector.ProfilerEntry, error) {
			return []collector.ProfilerEntry{
				{Op: "query", Namespace: "mydb.orders", DurationMs: 300, Ts: time.Now()},
			}, nil
		},
	}
	h := handler.NewNodeHandler(mc, &mockAnalyzer{})
	c, rec := echoGetWithNode("/api/v1/nodes/mongo1%3A27017/profiler", "mongo1:27017")

	assert.NoError(t, h.GetNodeProfiler(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), "mydb.orders")
}

func TestGetNodeProfiler_DBFilterPassedThrough(t *testing.T) {
	var capturedDB string
	mc := &mockCollector{
		profilerFn: func(_ context.Context, _ string, db string, _ int) ([]collector.ProfilerEntry, error) {
			capturedDB = db
			return []collector.ProfilerEntry{}, nil
		},
	}
	h := handler.NewNodeHandler(mc, &mockAnalyzer{})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/mongo1%3A27017/profiler?db=mydb&limit=10", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("node")
	c.SetParamValues("mongo1:27017")

	assert.NoError(t, h.GetNodeProfiler(c))
	assert.Equal(t, "mydb", capturedDB)
}
