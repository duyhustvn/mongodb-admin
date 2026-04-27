package collector

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// GetActiveOperations returns running operations on host, filtered by f.
func (c *MongoCollector) GetActiveOperations(ctx context.Context, host string, f OpFilter) ([]Operation, error) {
	client, err := c.clientFor(host)
	if err != nil {
		return nil, fmt.Errorf("collector.GetActiveOperations: %w", err)
	}

	// currentOp uses a merged filter: all filter fields are top-level siblings of "currentOp".
	cmd := bson.D{{"currentOp", 1}, {"active", true}}

	if f.MinDurationMs > 0 {
		cmd = append(cmd, bson.E{Key: "secs_running", Value: bson.D{{"$gte", f.MinDurationMs / 1000}}})
	}
	if f.Namespace != "" {
		cmd = append(cmd, bson.E{Key: "ns", Value: f.Namespace})
	}
	if f.OpType != "" {
		cmd = append(cmd, bson.E{Key: "op", Value: f.OpType})
	}

	var result bson.M
	if err := client.Database("admin").RunCommand(ctx, cmd).Decode(&result); err != nil {
		return nil, fmt.Errorf("collector.GetActiveOperations: %w", err)
	}

	inprog, _ := result["inprog"].(bson.A)
	ops := make([]Operation, 0, len(inprog))
	for _, item := range inprog {
		op, ok := item.(bson.M)
		if !ok {
			continue
		}
		ops = append(ops, parseOperation(op, host))
	}
	return ops, nil
}

func parseOperation(op bson.M, host string) Operation {
	o := Operation{Host: host}
	o.OpID = op["opid"]

	if v, ok := op["type"].(string); ok {
		o.Type = v
	}
	if v, ok := op["desc"].(string); ok {
		o.Desc = v
	}
	if v, ok := op["ns"].(string); ok {
		o.Namespace = v
	}
	if v, ok := op["active"].(bool); ok {
		o.Active = v
	}
	if v, ok := op["waitingForLock"].(bool); ok {
		o.WaitingForLock = v
	}
	if v, ok := op["client"].(string); ok {
		o.Client = v
	}
	if v, ok := op["appName"].(string); ok {
		o.AppName = v
	}
	if v, ok := op["command"].(bson.M); ok {
		o.Command = v
	}

	// Prefer microsecs_running for sub-second precision; fall back to secs_running.
	if us := int64Field(op, "microsecs_running"); us > 0 {
		o.DurationMs = us / 1000
		o.SecsRunning = float64(us) / 1e6
	} else if s := int64Field(op, "secs_running"); s > 0 {
		o.DurationMs = s * 1000
		o.SecsRunning = float64(s)
	}

	return o
}
