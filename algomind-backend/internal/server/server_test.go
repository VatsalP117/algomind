package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/VatsalP117/algomind/algomind-backend/internal/config"
	"github.com/labstack/echo/v4"
)

func TestNewServer_ClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		xff        string
		want       string
	}{
		{"client behind private proxy", "10.0.0.5:1234", "203.0.113.7", "203.0.113.7"},
		{"spoofed entry before proxy value", "10.0.0.5:1234", "198.51.100.1, 203.0.113.7", "203.0.113.7"},
		{"direct public client cannot spoof", "203.0.113.9:1234", "198.51.100.1", "203.0.113.9"},
		{"no forwarded header", "203.0.113.9:1234", "", "203.0.113.9"},
	}

	e := NewServer(&config.Config{}).Echo
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			if tt.xff != "" {
				req.Header.Set(echo.HeaderXForwardedFor, tt.xff)
			}
			got := e.NewContext(req, httptest.NewRecorder()).RealIP()
			if got != tt.want {
				t.Errorf("RealIP() = %q, want %q", got, tt.want)
			}
		})
	}
}
