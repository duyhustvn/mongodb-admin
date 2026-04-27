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
	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
)

// echoGet builds an Echo context for a GET request. Path params are set via
// c.SetParamNames / c.SetParamValues after the call if needed.
func echoGet(target string) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

func TestGetClusterStatus_OK(t *testing.T) {
	now := time.Now()
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return &collector.ReplicaSetStatus{
				SetName: "rs0",
				Members: []collector.MemberStatus{
					{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1, OptimeDate: now},
					{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1, OptimeDate: now.Add(-2 * time.Second)},
				},
			}, nil
		},
	}
	ma := &mockAnalyzer{
		replicationFn: func(_ *collector.ReplicaSetStatus) *analyzer.ReplicationAnalysis {
			return &analyzer.ReplicationAnalysis{SetName: "rs0", Healthy: true, PrimaryHost: "mongo1:27017"}
		},
	}

	h := handler.NewClusterHandler(mc, ma)
	c, rec := echoGet("/api/v1/cluster/status")

	assert.NoError(t, h.GetClusterStatus(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), `"set_name":"rs0"`)
}

func TestGetClusterStatus_CollectorError(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return nil, errors.New("connection refused")
		},
	}

	h := handler.NewClusterHandler(mc, &mockAnalyzer{})
	c, rec := echoGet("/api/v1/cluster/status")

	assert.NoError(t, h.GetClusterStatus(c))
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":false`)
	assert.Contains(t, rec.Body.String(), "ERR_COLLECTOR_STATUS")
}

func TestGetReplication_OK(t *testing.T) {
	now := time.Now()
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return &collector.ReplicaSetStatus{
				SetName: "rs0",
				Members: []collector.MemberStatus{
					{Name: "mongo1:27017", StateStr: "PRIMARY", Health: 1, OptimeDate: now},
					{Name: "mongo2:27017", StateStr: "SECONDARY", Health: 1, OptimeDate: now.Add(-5 * time.Second)},
				},
			}, nil
		},
		oplogWindowFn: func(_ context.Context, _ string) (float64, error) {
			return 48.0, nil
		},
	}
	ma := &mockAnalyzer{
		replicationFn: func(_ *collector.ReplicaSetStatus) *analyzer.ReplicationAnalysis {
			return &analyzer.ReplicationAnalysis{
				SetName:     "rs0",
				Healthy:     true,
				PrimaryHost: "mongo1:27017",
				Members: []analyzer.MemberReplicationInfo{
					{Host: "mongo1:27017", State: "PRIMARY"},
					{Host: "mongo2:27017", State: "SECONDARY", LagSeconds: 5.0},
				},
			}
		},
	}

	h := handler.NewClusterHandler(mc, ma)
	c, rec := echoGet("/api/v1/cluster/replication")

	assert.NoError(t, h.GetReplication(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"success":true`)
	assert.Contains(t, rec.Body.String(), `"primary":"mongo1:27017"`)
}

func TestGetReplication_CollectorError(t *testing.T) {
	mc := &mockCollector{
		rsStatusFn: func(_ context.Context) (*collector.ReplicaSetStatus, error) {
			return nil, errors.New("timeout")
		},
	}
	h := handler.NewClusterHandler(mc, &mockAnalyzer{})
	c, rec := echoGet("/api/v1/cluster/replication")

	assert.NoError(t, h.GetReplication(c))
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}
