package controller

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	ws "github.com/gorilla/websocket"

	"github.com/mhsanaei/3x-ui/v3/internal/web/service/panel"
	"github.com/mhsanaei/3x-ui/v3/internal/web/session"
	"github.com/mhsanaei/3x-ui/v3/internal/web/websocket"
)

// Cookies do not separate ports or schemes, so another service on the panel's host name
// must not be able to open the admin's live-update socket from the admin's browser.
func TestCheckSameOriginComparesSchemeAndPort(t *testing.T) {
	for _, tc := range []struct {
		name, host, origin string
		tls                bool
		want               bool
	}{
		{"no origin header", "panel.example.com:2053", "", false, true},
		{"same host and port", "panel.example.com:2053", "http://panel.example.com:2053", false, true},
		{"default port omitted by the browser", "panel.example.com:443", "https://panel.example.com", true, true},
		{"behind a proxy without a port", "panel.example.com", "https://panel.example.com", false, true},
		{"bare IPv6 host", "[::1]", "http://[::1]", false, true},
		{"another port on the same host", "panel.example.com:2053", "http://panel.example.com:8080", false, false},
		{"plain http origin on a TLS panel", "panel.example.com:2053", "http://panel.example.com:2053", true, false},
		{"non-web scheme", "panel.example.com:2053", "chrome-extension://panel.example.com:2053", false, false},
		{"another host", "panel.example.com:2053", "http://evil.example.com:2053", false, false},
	} {
		req := httptest.NewRequest(http.MethodGet, "/ws", nil)
		req.Host = tc.host
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if tc.tls {
			req.TLS = &tls.ConnectionState{}
		} else {
			req.TLS = nil
		}
		if got := checkSameOrigin(req); got != tc.want {
			t.Errorf("%s: checkSameOrigin(Host %q, Origin %q) = %v, want %v", tc.name, tc.host, tc.origin, got, tc.want)
		}
	}
}

func TestWebSocketStopsSendingAfterLogout(t *testing.T) {
	engine, _ := newAPIAuthTestEngine(t)
	hub := websocket.NewHub()
	go hub.Run()
	defer hub.Stop()
	engine.GET("/ws", NewWebSocketController(panel.NewWebSocketService(hub)).HandleWebSocket)
	engine.POST("/test-logout", func(c *gin.Context) {
		if err := session.ClearSession(c); err != nil {
			c.Status(http.StatusInternalServerError)
		}
	})
	server := httptest.NewServer(engine)
	defer server.Close()

	login := httptest.NewRecorder()
	engine.ServeHTTP(login, httptest.NewRequest(http.MethodGet, "/test-login", nil))
	req := httptest.NewRequest(http.MethodPost, "/test-logout", nil)
	for _, cookie := range login.Result().Cookies() {
		req.AddCookie(cookie)
	}
	conn, _, err := ws.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws", req.Header)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	deadline := time.Now().Add(5 * time.Second)
	for hub.GetClientCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if err := conn.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	hub.Broadcast(websocket.MessageTypeStatus, "before logout")
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	logout := httptest.NewRecorder()
	engine.ServeHTTP(logout, req)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout status %d", logout.Code)
	}
	hub.Broadcast(websocket.MessageTypeStatus, "after logout")
	if _, _, err := conn.ReadMessage(); !ws.IsCloseError(err, ws.CloseNoStatusReceived) {
		t.Fatalf("expected socket to close before sending the next status, got %v", err)
	}
}
