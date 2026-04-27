package collector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestParseOperation_Microsecs(t *testing.T) {
	op := bson.M{
		"type":              "op",
		"ns":                "mydb.orders",
		"active":            true,
		"waitingForLock":    false,
		"microsecs_running": int64(5_000_000), // 5 seconds
		"client":            "127.0.0.1:50000",
		"appName":           "myapp",
	}

	got := parseOperation(op, "mongo1:27017")

	assert.Equal(t, "mongo1:27017", got.Host)
	assert.Equal(t, "mydb.orders", got.Namespace)
	assert.Equal(t, int64(5_000), got.DurationMs)
	assert.InDelta(t, 5.0, got.SecsRunning, 0.001)
	assert.Equal(t, "myapp", got.AppName)
	assert.Equal(t, "127.0.0.1:50000", got.Client)
	assert.False(t, got.WaitingForLock)
	assert.True(t, got.Active)
}

func TestParseOperation_SecsRunning(t *testing.T) {
	op := bson.M{
		"ns":             "mydb.users",
		"secs_running":   int64(30),
		"waitingForLock": true,
	}

	got := parseOperation(op, "mongo2:27017")

	assert.Equal(t, int64(30_000), got.DurationMs)
	assert.Equal(t, float64(30), got.SecsRunning)
	assert.True(t, got.WaitingForLock)
}

func TestParseOperation_MicrosecsTakesPrecedence(t *testing.T) {
	// When both fields are present, microsecs_running is more precise and wins.
	op := bson.M{
		"microsecs_running": int64(2_500_000), // 2.5 s → 2500 ms
		"secs_running":      int64(2),          // would give 2000 ms
	}

	got := parseOperation(op, "mongo1:27017")

	assert.Equal(t, int64(2_500), got.DurationMs)
	assert.InDelta(t, 2.5, got.SecsRunning, 0.001)
}

func TestParseOperation_NoDuration(t *testing.T) {
	op := bson.M{"ns": "mydb.coll"}

	got := parseOperation(op, "mongo1:27017")

	assert.Equal(t, int64(0), got.DurationMs)
	assert.Equal(t, float64(0), got.SecsRunning)
}
