package engine

import (
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIdleSessionHeartbeat(t *testing.T) {
	for _, pong := range []bool{true, false} {
		name := "unresponsive"
		if pong {
			name = "quiet-but-alive"
		}
		t.Run(name, func(t *testing.T) {
			var upgrade websocket.Upgrader
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ws, err := upgrade.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer ws.Close()
				if !pong {
					ws.SetPingHandler(func(string) error { return nil })
				}
				for {
					if _, _, err := ws.ReadMessage(); err != nil {
						return
					}
				}
			}))
			defer srv.Close()
			conn, err := wsConnect("ws"+strings.TrimPrefix(srv.URL, "http"), nil, nil, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			result := make(chan string, 1)
			go func() { result <- new(Client).runSession(conn, nil, nil, 30*time.Millisecond, 240*time.Millisecond) }()
			select {
			case reason := <-result:
				if pong || reason != "heartbeat_timeout" {
					t.Fatalf("unexpected exit: %s", reason)
				}
			case <-time.After(650 * time.Millisecond):
				conn.Close()
				if !pong {
					t.Fatal("silent peer did not time out")
				}
				select {
				case <-result:
				case <-time.After(time.Second):
					t.Fatal("session did not close")
				}
			}
		})
	}
}
