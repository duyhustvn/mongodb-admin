package collector

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

func TestInt64Field_AllTypes(t *testing.T) {
	m := bson.M{
		"i64":   int64(100),
		"i32":   int32(200),
		"f64":   float64(300.9),
		"nil":   nil,
		"wrong": "string",
	}
	assert.Equal(t, int64(100), int64Field(m, "i64"))
	assert.Equal(t, int64(200), int64Field(m, "i32"))
	assert.Equal(t, int64(300), int64Field(m, "f64"))  // truncated
	assert.Equal(t, int64(0), int64Field(m, "nil"))
	assert.Equal(t, int64(0), int64Field(m, "wrong"))
	assert.Equal(t, int64(0), int64Field(m, "missing"))
}

func TestClientFor_UnknownHost(t *testing.T) {
	c := &MongoCollector{
		clients: map[string]*mongo.Client{},
		hosts:   []string{},
		logger:  zap.NewNop(),
	}

	_, err := c.clientFor("unknown:27017")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown:27017")
}

func TestClientFor_KnownHost(t *testing.T) {
	// A nil *mongo.Client is enough to verify map membership — clientFor never dereferences it.
	c := &MongoCollector{
		clients: map[string]*mongo.Client{"mongo1:27017": nil},
		hosts:   []string{"mongo1:27017"},
		logger:  zap.NewNop(),
	}

	cl, err := c.clientFor("mongo1:27017")
	assert.NoError(t, err)
	assert.Nil(t, cl)
}

func TestGetOplogWindow_UnknownHost(t *testing.T) {
	c := &MongoCollector{
		clients: map[string]*mongo.Client{},
		logger:  zap.NewNop(),
	}

	_, err := c.GetOplogWindow(context.Background(), "unknown:27017")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown:27017")
}
