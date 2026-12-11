package handler

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/PatchMon/PatchMon/server-source-code/internal/agentregistry"
	hostctx "github.com/PatchMon/PatchMon/server-source-code/internal/context"
	"github.com/PatchMon/PatchMon/server-source-code/internal/models"
	"github.com/PatchMon/PatchMon/server-source-code/internal/store"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestNormalizeBulkIDs(t *testing.T) {
	if _, err := normalizeBulkIDs(nil); err == nil {
		t.Error("empty list must be rejected")
	}
	tooMany := make([]string, 101)
	for i := range tooMany {
		tooMany[i] = "h" + strconv.Itoa(i)
	}
	if _, err := normalizeBulkIDs(tooMany); err == nil {
		t.Error("101 ids must be rejected")
	}
	got, err := normalizeBulkIDs([]string{"a", "b", "a", ""})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("got %v, want [a b] (deduplicated, blanks dropped)", got)
	}
}

func TestRebootHostsPartialSuccess(t *testing.T) {
	reg := agentregistry.New()
	got := connectCapturingAgent(t, reg, "patchmon_on")
	h := &HostsHandler{registry: reg}

	results := h.rebootHosts(context.Background(), []models.Host{
		{ID: "id-on", FriendlyName: "online", ApiID: "patchmon_on"},
		{ID: "id-off", FriendlyName: "offline", ApiID: "patchmon_off"},
	})
	if len(results) != 2 {
		t.Fatalf("results = %+v", results)
	}
	if results[0].HostID != "id-on" || results[0].State != "sent" || results[0].Name != "online" {
		t.Errorf("online result = %+v", results[0])
	}
	if results[1].HostID != "id-off" || results[1].State != "offline" {
		t.Errorf("offline result = %+v", results[1])
	}
	select {
	case msg := <-got:
		if msg != `{"type":"reboot"}` {
			t.Errorf("agent got %q", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("online agent received nothing")
	}
	select {
	case msg := <-got:
		t.Fatalf("online agent got a second message: %q", msg)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestBulkRebootStatuses(t *testing.T) {
	ctx := context.Background()
	mr := miniredis.RunT(t)
	rc := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rc.Close() })
	status := store.NewIntegrationStatusStore(&hostctx.RedisResolver{Default: rc})
	h := &HostsHandler{integrationStatus: status}

	_ = status.Set(ctx, "patchmon_a", "reboot", map[string]interface{}{"status": "refused", "message": "not enabled"})
	_ = status.Set(ctx, "patchmon_b", "reboot", map[string]interface{}{"status": "accepted", "message": "Reboot started"})

	out := h.bulkRebootStatuses(ctx, []models.Host{
		{ID: "id-a", ApiID: "patchmon_a"},
		{ID: "id-b", ApiID: "patchmon_b"},
		{ID: "id-c", ApiID: "patchmon_c"},
	})
	if out["id-a"].Status != "refused" || out["id-a"].Message != "not enabled" {
		t.Errorf("a = %+v", out["id-a"])
	}
	if out["id-b"].Status != "accepted" {
		t.Errorf("b = %+v", out["id-b"])
	}
	if c, ok := out["id-c"]; !ok || c.Status != "" {
		t.Errorf("c = %+v, want present with empty status", c)
	}
}
