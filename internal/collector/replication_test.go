package collector

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMemberStatusMapping(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	raw := memberRaw{
		ID:             1,
		Name:           "mongo2:27017",
		Health:         1,
		State:          2,
		StateStr:       "SECONDARY",
		Uptime:         7200,
		OptimeDate:     now,
		PingMs:         5,
		SyncSourceHost: "mongo1:27017",
		ConfigVersion:  3,
		Self:           false,
	}

	ms := MemberStatus{
		ID:             int(raw.ID),
		Name:           raw.Name,
		Health:         int(raw.Health),
		State:          int(raw.State),
		StateStr:       raw.StateStr,
		UptimeSeconds:  raw.Uptime,
		OptimeDate:     raw.OptimeDate,
		PingMs:         raw.PingMs,
		SyncSourceHost: raw.SyncSourceHost,
		ConfigVersion:  int(raw.ConfigVersion),
		Self:           raw.Self,
	}

	assert.Equal(t, 1, ms.ID)
	assert.Equal(t, "mongo2:27017", ms.Name)
	assert.Equal(t, 1, ms.Health)
	assert.Equal(t, "SECONDARY", ms.StateStr)
	assert.Equal(t, int64(7200), ms.UptimeSeconds)
	assert.Equal(t, int64(5), ms.PingMs)
	assert.Equal(t, "mongo1:27017", ms.SyncSourceHost)
	assert.Equal(t, 3, ms.ConfigVersion)
	assert.Equal(t, now, ms.OptimeDate)
	assert.False(t, ms.Self)
}

func TestRsStatusRawFields(t *testing.T) {
	raw := rsStatusRaw{
		SetName: "rs0",
		MyState: 1,
		Term:    7,
		Members: []memberRaw{
			{ID: 0, Name: "mongo1:27017", StateStr: "PRIMARY"},
			{ID: 1, Name: "mongo2:27017", StateStr: "SECONDARY"},
		},
	}

	assert.Equal(t, "rs0", raw.SetName)
	assert.Equal(t, int32(1), raw.MyState)
	assert.Equal(t, int64(7), raw.Term)
	assert.Len(t, raw.Members, 2)
	assert.Equal(t, "PRIMARY", raw.Members[0].StateStr)
}
