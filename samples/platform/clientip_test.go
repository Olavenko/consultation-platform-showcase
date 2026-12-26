package platform

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		xff        []string // each item is one X-Forwarded-For header
		trustProxy bool
		want       string
	}{
		{"prod uses rightmost XFF", "127.0.0.1:40000", []string{"1.1.1.1, 2.2.2.2,  203.0.113.7 "}, true, "203.0.113.7"},
		{"prod uses last of several XFF headers", "127.0.0.1:40000", []string{"1.1.1.1", "203.0.113.7"}, true, "203.0.113.7"},
		{"prod single XFF value", "127.0.0.1:40000", []string{"198.51.100.9"}, true, "198.51.100.9"},
		{"prod IPv6 XFF", "127.0.0.1:40000", []string{"2001:db8::1"}, true, "2001:db8::1"},
		{"prod missing XFF falls back to RemoteAddr", "127.0.0.1:40000", nil, true, "127.0.0.1"},
		{"prod garbage XFF falls back to RemoteAddr", "127.0.0.1:40000", []string{"not-an-ip"}, true, "127.0.0.1"},
		{"dev ignores XFF", "192.0.2.5:5555", []string{"203.0.113.7"}, false, "192.0.2.5"},
		{"dev missing XFF uses RemoteAddr", "192.0.2.5:5555", nil, false, "192.0.2.5"},
		{"dev IPv6 RemoteAddr", "[2001:db8::2]:5555", nil, false, "2001:db8::2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for _, v := range tt.xff {
				req.Header.Add("X-Forwarded-For", v)
			}

			if got := ClientIP(req, tt.trustProxy); got != tt.want {
				t.Errorf("ClientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}
