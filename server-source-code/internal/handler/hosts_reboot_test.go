package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PatchMon/PatchMon/server-source-code/internal/agentregistry"
	"github.com/gorilla/websocket"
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
	status, msg := h.requestReboot("patchmon_offline")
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

	status, _ := h.requestReboot("patchmon_online")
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
