package platform

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ClientIP returns the visitor's IP address for logs and rate limiting.
//
// trustProxy must be true ONLY when the app listens on localhost and the reverse
// proxy is its only client. The proxy writes the real peer address as the RIGHTMOST
// X-Forwarded-For value; anything to its left was sent by the visitor and can be
// faked, so it is never used.
//
// With trustProxy=false, X-Forwarded-For is ignored (anyone could send it)
// and only the TCP peer address (RemoteAddr) is used.
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		// Several X-Forwarded-For headers are joined in order: the last one is rightmost.
		if values := r.Header.Values("X-Forwarded-For"); len(values) > 0 {
			parts := strings.Split(values[len(values)-1], ",")
			ip := strings.TrimSpace(parts[len(parts)-1])
			if addr, err := netip.ParseAddr(ip); err == nil {
				return addr.String()
			}
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr // no port (unusual): use it as is
	}
	return host
}
