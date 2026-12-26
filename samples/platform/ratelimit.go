package platform

import (
	"context"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	// rateCleanupEvery is how often idle clients are removed from memory.
	rateCleanupEvery = 5 * time.Minute
	// rateIdleAfter: a client not seen for this long is forgotten, or later if its bucket
	// needs longer to fill up (see idleAfter).
	rateIdleAfter = 15 * time.Minute
	// rateMaxKeys bounds the memory. When it is full, the client not seen for longest is
	// forgotten: refusing new ones would lock everybody out.
	rateMaxKeys = 10_000
)

// rateEntry is one client's token bucket and the last time we saw it.
type rateEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter limits events per key, in Middleware requests per client (IPv4 address or IPv6 /64, see rateKey)
// with a token bucket: each client may send `burst` requests at once, then one more every `every`.
// State is in memory only (one server process), so a restart resets it.
type RateLimiter struct {
	mu         sync.Mutex
	clients    map[string]*rateEntry
	limit      rate.Limit
	burst      int
	maxKeys    int
	trustProxy bool
	every      time.Duration // one new token; also the Retry-After of a rejected request
}

// NewRateLimiter creates a limiter and starts a cleanup goroutine
// that stops when ctx is done (pass the server's run() context).
func NewRateLimiter(ctx context.Context, every time.Duration, burst int, trustProxy bool) *RateLimiter {
	rl := &RateLimiter{
		clients:    make(map[string]*rateEntry),
		limit:      rate.Every(every),
		burst:      burst,
		maxKeys:    rateMaxKeys,
		trustProxy: trustProxy,
		every:      every,
	}
	go rl.cleanupLoop(ctx)
	return rl
}

// Middleware rejects a request with 429 when its client (rateKey) is over the limit.
// It runs before the next handler, so the body (e.g. a 5 MB multipart upload)
// is never read for a rejected request.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.Allow(rateKey(ClientIP(r, rl.trustProxy))) {
			w.Header().Set("Retry-After", retryAfterSeconds(rl.every))
			WriteError(w, http.StatusTooManyRequests, "too_many_requests", "too many requests, try again later")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// retryAfterSeconds turns `every` into whole seconds for Retry-After
// (rounded up, at least 1).
func retryAfterSeconds(every time.Duration) string {
	secs := int64((every + time.Second - 1) / time.Second)
	if secs < 1 {
		secs = 1
	}
	return strconv.FormatInt(secs, 10)
}

// rateKey is the bucket key for an IP.
//   - IPv4 (and IPv4-mapped IPv6 like ::ffff:1.2.3.4): the address itself.
//   - IPv6: its /64 prefix, because one home or phone usually gets a whole /64
//     and can pick a new address in it for every request.
//   - Anything that is not an IP: returned unchanged.
func rateKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return addr.String()
	}
	return prefix.String()
}

// Allow takes one token from key's bucket (creating the bucket on first use). false = over
// the limit, and nothing is taken.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	e, ok := rl.clients[key]
	if !ok {
		if len(rl.clients) >= rl.maxKeys {
			rl.removeOldest()
		}
		e = &rateEntry{limiter: rate.NewLimiter(rl.limit, rl.burst)}
		rl.clients[key] = e
	}
	e.lastSeen = time.Now()
	return e.limiter.Allow()
}

// Forget gives key a full bucket again.
func (rl *RateLimiter) Forget(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.clients, key)
}

// removeOldest deletes the client not seen for longest. The caller holds mu.
func (rl *RateLimiter) removeOldest() {
	var oldest string
	var seen time.Time
	for key, e := range rl.clients {
		if seen.IsZero() || e.lastSeen.Before(seen) {
			oldest, seen = key, e.lastSeen
		}
	}
	delete(rl.clients, oldest)
}

// idleAfter is when an unseen client may be forgotten: never before its bucket is full
// again, or waiting would give back more than the limit allows.
func (rl *RateLimiter) idleAfter() time.Duration {
	return max(rateIdleAfter, time.Duration(rl.burst)*rl.every)
}

// cleanupLoop removes idle clients every rateCleanupEvery until ctx is done.
func (rl *RateLimiter) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(rateCleanupEvery)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rl.removeIdle(time.Now().Add(-rl.idleAfter()))
		}
	}
}

// removeIdle deletes every client last seen before cutoff.
func (rl *RateLimiter) removeIdle(cutoff time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	for key, e := range rl.clients {
		if e.lastSeen.Before(cutoff) {
			delete(rl.clients, key)
		}
	}
}
