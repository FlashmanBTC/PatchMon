package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PatchMon/PatchMon/server-source-code/internal/agentregistry"
	hostctx "github.com/PatchMon/PatchMon/server-source-code/internal/context"
	"github.com/PatchMon/PatchMon/server-source-code/internal/store"
	"github.com/alicebob/miniredis/v2"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

// connectCapturingAgent registers a fake agent whose received text frames land on the returned channel.
func connectCapturingAgent(t *testing.T, reg *agentregistry.Registry, apiID string) <-chan string {
	t.Helper()
	got := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		go func() {
			defer func() { _ = conn.Close() }()
			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					return
				}
				got <- string(msg)
			}
		}()
	}))
	t.Cleanup(srv.Close)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	reg.Register(apiID, false, "")
	reg.SetConnection(apiID, conn)
	return got
}

func TestRequestRebootAgentOffline(t *testing.T) {
	h := &HostsHandler{registry: agentregistry.New()}
	status, msg := h.requestReboot(context.Background(), "patchmon_offline")
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
	if !strings.Contains(msg, "not connected") {
		t.Fatalf("msg = %q, want 'not connected'", msg)
	}
}

func TestRequestRebootSendsRebootMessage(t *testing.T) {
	reg := agentregistry.New()
	got := connectCapturingAgent(t, reg, "patchmon_online")
	h := &HostsHandler{registry: reg}

	status, _ := h.requestReboot(context.Background(), "patchmon_online")
	if status != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", status)
	}
	select {
	case msg := <-got:
		if msg != `{"type":"reboot"}` {
			t.Fatalf("agent got %q, want {\"type\":\"reboot\"}", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("agent received no message")
	}
}

func TestMarkRebootRequestedOverwritesOldResult(t *testing.T) {
	ctx := context.Background()
	mr := miniredis.RunT(t)
	rc := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rc.Close() })
	status := store.NewIntegrationStatusStore(&hostctx.RedisResolver{Default: rc})
	h := &HostsHandler{integrationStatus: status}

	if err := status.Set(ctx, "patchmon_x", "reboot", map[string]interface{}{"status": "refused", "message": "old"}); err != nil {
		t.Fatal(err)
	}
	h.markRebootRequested(ctx, "patchmon_x")

	got, err := status.Get(ctx, "patchmon_x", "reboot")
	if err != nil || got == nil {
		t.Fatalf("Get = %v, %v", got, err)
	}
	if got["status"] != "requested" || got["message"] != "" {
		t.Fatalf("status = %v, want requested with empty message", got)
	}
}

func TestMarkRebootRequestedWithoutStore(t *testing.T) {
	(&HostsHandler{}).markRebootRequested(context.Background(), "patchmon_x") // must not panic
}

func TestIsValidIntegrationName(t *testing.T) {
	for name, want := range map[string]bool{
		"compliance": true, "docker": true, "reboot": true,
		"ssh-proxy-enabled": false, "": false, "../x": false,
	} {
		if got := isValidIntegrationName(name); got != want {
			t.Errorf("isValidIntegrationName(%q) = %v, want %v", name, got, want)
		}
	}
}
