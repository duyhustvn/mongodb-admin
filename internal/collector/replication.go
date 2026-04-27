package collector

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// rsStatusRaw mirrors the replSetGetStatus wire document for bson decoding.
type rsStatusRaw struct {
	SetName string      `bson:"set"`
	MyState int32       `bson:"myState"`
	Term    int64       `bson:"term"`
	Members []memberRaw `bson:"members"`
}

type memberRaw struct {
	ID             int32     `bson:"_id"`
	Name           string    `bson:"name"`
	Health         float64   `bson:"health"`
	State          int32     `bson:"state"`
	StateStr       string    `bson:"stateStr"`
	Uptime         int64     `bson:"uptime"`
	OptimeDate     time.Time `bson:"optimeDate"`
	LastHeartbeat  time.Time `bson:"lastHeartbeat"`
	PingMs         int64     `bson:"pingMs"`
	SyncSourceHost string    `bson:"syncSourceHost"`
	ElectionDate   time.Time `bson:"electionDate"`
	ConfigVersion  int32     `bson:"configVersion"`
	Self           bool      `bson:"self"`
}

// GetReplicaSetStatus fetches replSetGetStatus from any available node.
func (c *MongoCollector) GetReplicaSetStatus(ctx context.Context) (*ReplicaSetStatus, error) {
	var raw rsStatusRaw
	if err := c.runOnAnyNode(ctx, bson.D{{"replSetGetStatus", 1}}, &raw); err != nil {
		return nil, fmt.Errorf("collector.GetReplicaSetStatus: %w", err)
	}

	status := &ReplicaSetStatus{
		SetName: raw.SetName,
		MyState: int(raw.MyState),
		Term:    raw.Term,
		Members: make([]MemberStatus, 0, len(raw.Members)),
	}
	for _, m := range raw.Members {
		status.Members = append(status.Members, MemberStatus{
			ID:             int(m.ID),
			Name:           m.Name,
			Health:         int(m.Health),
			State:          int(m.State),
			StateStr:       m.StateStr,
			UptimeSeconds:  m.Uptime,
			OptimeDate:     m.OptimeDate,
			LastHeartbeat:  m.LastHeartbeat,
			PingMs:         m.PingMs,
			SyncSourceHost: m.SyncSourceHost,
			ElectionDate:   m.ElectionDate,
			ConfigVersion:  int(m.ConfigVersion),
			Self:           m.Self,
		})
	}
	return status, nil
}

// GetOplogWindow returns the oplog retention window in hours for the given host.
// Returns 0 without error if the oplog cannot be read (e.g. profiling disabled or arbiter).
func (c *MongoCollector) GetOplogWindow(ctx context.Context, host string) (float64, error) {
	client, err := c.clientFor(host)
	if err != nil {
		return 0, fmt.Errorf("collector.GetOplogWindow: %w", err)
	}

	type oplogDoc struct {
		Ts bson.Timestamp `bson:"ts"`
	}

	oplogColl := client.Database("local").Collection("oplog.rs")

	var newest oplogDoc
	if err := oplogColl.FindOne(ctx, bson.D{},
		options.FindOne().SetSort(bson.D{{"ts", -1}})).Decode(&newest); err != nil {
		return 0, nil // oplog inaccessible — return 0 silently
	}

	var oldest oplogDoc
	if err := oplogColl.FindOne(ctx, bson.D{},
		options.FindOne().SetSort(bson.D{{"ts", 1}})).Decode(&oldest); err != nil {
		return 0, nil
	}

	windowSecs := float64(int64(newest.Ts.T) - int64(oldest.Ts.T))
	if windowSecs < 0 {
		windowSecs = 0
	}
	return windowSecs / 3600.0, nil
}
