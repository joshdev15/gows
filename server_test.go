package gows

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpgrade(t *testing.T) {
	u := &Upgrader{}

	t.Run("MethodNotGet", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		w := httptest.NewRecorder()
		_, err := u.Upgrade(w, req)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})

	t.Run("MissingConnectionHeader", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		_, err := u.Upgrade(w, req)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})

	t.Run("MissingUpgradeHeader", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Connection", "upgrade")
		w := httptest.NewRecorder()
		_, err := u.Upgrade(w, req)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})

	t.Run("UnsupportedVersion", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Connection", "upgrade")
		req.Header.Set("Upgrade", "websocket")
		req.Header.Set("Sec-WebSocket-Version", "10")
		w := httptest.NewRecorder()
		_, err := u.Upgrade(w, req)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})

	t.Run("MissingKey", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Connection", "upgrade")
		req.Header.Set("Upgrade", "websocket")
		req.Header.Set("Sec-WebSocket-Version", "13")
		w := httptest.NewRecorder()
		_, err := u.Upgrade(w, req)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})

	t.Run("Success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := u.Upgrade(w, r)
			if err != nil {
				t.Errorf("Upgrade failed: %v", err)
				return
			}
			defer conn.Close()
		}))
		defer server.Close()

		// Connect to the server
		conn, err := net.Dial("tcp", server.Listener.Addr().String())
		if err != nil {
			t.Fatalf("Failed to connect to server: %v", err)
		}
		defer conn.Close()

		// Create a client request
		req, err := http.NewRequest(http.MethodGet, "http://"+server.Listener.Addr().String(), nil)
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}
		req.Header.Set("Connection", "upgrade")
		req.Header.Set("Upgrade", "websocket")
		req.Header.Set("Sec-WebSocket-Version", "13")
		req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")

		if err := req.Write(conn); err != nil {
			t.Fatalf("Failed to write request: %v", err)
		}

		// Read response
		resp, err := http.ReadResponse(bufio.NewReader(conn), req)
		if err != nil {
			t.Fatalf("Failed to read response: %v", err)
		}

		if resp.StatusCode != http.StatusSwitchingProtocols {
			t.Errorf("Expected status code 101, got %d", resp.StatusCode)
		}

		if strings.ToLower(resp.Header.Get("Upgrade")) != "websocket" {
			t.Errorf("Expected Upgrade header 'websocket', got '%s'", resp.Header.Get("Upgrade"))
		}

		if strings.ToLower(resp.Header.Get("Connection")) != "upgrade" {
			t.Errorf("Expected Connection header 'upgrade', got '%s'", resp.Header.Get("Connection"))
		}

		expectedAccept := "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
		if resp.Header.Get("Sec-WebSocket-Accept") != expectedAccept {
			t.Errorf("Expected Sec-WebSocket-Accept '%s', got '%s'", expectedAccept, resp.Header.Get("Sec-WebSocket-Accept"))
		}
	})
}
