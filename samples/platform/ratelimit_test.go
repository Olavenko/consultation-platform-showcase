package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestRateLimiterMiddleware(t *testing.T) {
	// Burst 5, then 1 every 2 minutes.
	rl := NewRateLimiter(t.Context(), 2*time.Minute, 5, false)

	calls := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusCreated)
	})
	h := rl.Middleware(next)

	steps := []struct {
		name       string
		remoteAddr string
		wantStatus int
		wantCalls  int // total calls of next after this step
	}{
		{"ip1 request 1", "192.0.2.1:1000", http.StatusCreated, 1},
		{"ip1 request 2", "192.0.2.1:1001", http.StatusCreated, 2},
		{"ip1 request 3", "192.0.2.1:1002", http.StatusCreated, 3},
		{"ip1 request 4", "192.0.2.1:1003", http.StatusCreated, 4},
		{"ip1 request 5", "192.0.2.1:1004", http.StatusCreated, 5},
		{"ip1 request 6 is limited", "192.0.2.1:1005", http.StatusTooManyRequests, 5},
		{"second ip still passes", "192.0.2.2:2000", http.StatusCreated, 6},
	}

	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/bookings", nil)
			req.RemoteAddr = s.remoteAddr
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != s.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, s.wantStatus)
			}
			if calls != s.wantCalls {
				t.Fatalf("next called %d times, want %d", calls, s.wantCalls)
			}
			if s.wantStatus != http.StatusTooManyRequests {
				return
			}

			if got := rec.Header().Get("Retry-After"); got != "120" {
				t.Errorf("Retry-After = %q, want %q", got, "120")
			}
			var resp struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode body %q: %v", rec.Body, err)
			}
			if resp.Error.Code != "too_many_requests" {
				t.Errorf("code = %q, want too_many_requests", resp.Error.Code)
			}
			if resp.Error.Message == "" {
				t.Error("message is empty")
			}
		})
	}
}

func TestRateKey(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want string
	}{
		{"IPv4", "203.0.113.7", "203.0.113.7"},
		{"IPv4-mapped IPv6 equals plain IPv4", "::ffff:203.0.113.7", "203.0.113.7"},
		{"IPv6 uses /64", "2001:db8:1:2:aaaa:bbbb:cccc:dddd", "2001:db8:1:2::/64"},
		{"garbage unchanged", "not-an-ip", "not-an-ip"},
		{"empty unchanged", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rateKey(tt.ip); got != tt.want {
				t.Errorf("rateKey(%q) = %q, want %q", tt.ip, got, tt.want)
			}
		})
	}

	pairs := []struct {
		name     string
		a, b     string
		wantSame bool
	}{
		{"IPv4-mapped and plain IPv4", "::ffff:198.51.100.9", "198.51.100.9", true},
		{"two IPv6 in the same /64", "2001:db8:1:2::1", "2001:db8:1:2:ffff:ffff:ffff:ffff", true},
		{"IPv6 in different /64", "2001:db8:1:2::1", "2001:db8:1:3::1", false},
		{"two different IPv4", "192.0.2.1", "192.0.2.2", false},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			ka, kb := rateKey(p.a), rateKey(p.b)
			if (ka == kb) != p.wantSame {
				t.Errorf("rateKey(%q) = %q, rateKey(%q) = %q, same = %v, want %v", p.a, ka, p.b, kb, ka == kb, p.wantSame)
			}
		})
	}
}

func TestRateLimiterIPv6SamePrefix(t *testing.T) {
	rl := NewRateLimiter(t.Context(), 2*time.Minute, 5, false)
	calls := 0
	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusCreated)
	}))

	// 2001:db8::1 .. ::6 are all in 2001:db8::/64, so they share one bucket.
	for i := 1; i <= 6; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/bookings", nil)
		req.RemoteAddr = fmt.Sprintf("[2001:db8::%d]:4000", i)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		want := http.StatusCreated
		if i == 6 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("request %d from %s: status = %d, want %d", i, req.RemoteAddr, rec.Code, want)
		}
	}
	if calls != 5 {
		t.Errorf("next called %d times, want 5", calls)
	}
}

func TestRetryAfterSeconds(t *testing.T) {
	tests := []struct {
		every time.Duration
		want  string
	}{
		{2 * time.Minute, "120"},
		{1500 * time.Millisecond, "2"}, // rounded up
		{time.Second, "1"},
		{10 * time.Millisecond, "1"}, // at least 1
		{0, "1"},
	}
	for _, tt := range tests {
		if got := retryAfterSeconds(tt.every); got != tt.want {
			t.Errorf("retryAfterSeconds(%v) = %q, want %q", tt.every, got, tt.want)
		}
	}
}

func TestRateLimiterKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		rl := NewRateLimiter(ctx, 10*time.Minute, 2, false)
		rl.maxKeys = 3
		empty := func(key string) { // takes the whole bucket
			for rl.Allow(key) {
			}
			time.Sleep(time.Second)
		}

		empty("a")
		empty("b")
		rl.Forget("a")
		if !rl.Allow("a") || rl.Allow("b") {
			t.Fatal("Forget must fill the bucket of its key only")
		}
		time.Sleep(time.Second)
		empty("a")
		empty("c")
		empty("d")      // full: "b" was seen before the others
		synctest.Wait() // the cleanup isn't running
		if len(rl.clients) != 3 || rl.clients["b"] != nil {
			t.Fatalf("%d keys, b kept = %v; want 3 without b", len(rl.clients), rl.clients["b"] != nil)
		}

		// 2 tokens need 20 minutes: after 16 idle ones the key still counts.
		time.Sleep(16 * time.Minute)
		if !rl.Allow("d") || rl.Allow("d") {
			t.Fatal("after 16 minutes: want one token back, not a new bucket")
		}
		time.Sleep(26 * time.Minute)
		synctest.Wait()
		if len(rl.clients) != 0 {
			t.Fatalf("%d idle keys kept", len(rl.clients))
		}
	})
}
