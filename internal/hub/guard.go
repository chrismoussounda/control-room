package hub

import (
	"net"
	"net/http"
	"strings"
)

func (h *Hub) Handler() http.Handler {
	private := http.NewServeMux()
	h.machineRoutes(private)
	if h.notifier != nil {
		h.pushRoutes(private)
	}
	private.HandleFunc("GET /api/channel", h.channel)

	// Agents show their token and the login routes are how a person gets in: both stay open.
	mux := http.NewServeMux()
	h.agentRoutes(mux)
	h.auth.Routes(mux)
	mux.Handle("/api/", h.auth.Require(private))
	if h.web != nil {
		mux.Handle("/", h.web)
	}

	crossOrigin := http.NewCrossOriginProtection()
	// A proxy in front of the hub may rewrite Host; the page's origin is then still the hub's own.
	_ = crossOrigin.AddTrustedOrigin(h.url.Scheme + "://" + h.url.Host)
	return h.knownHostOnly(crossOrigin.Handler(mux))
}

// A page on another site can reach the hub through DNS rebinding; its requests carry that site's Host.
func (h *Hub) knownHostOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if name, _, err := net.SplitHostPort(r.Host); err == nil {
			host = name
		}
		host = strings.Trim(host, "[]")
		if !strings.EqualFold(host, h.url.Hostname()) && !isLoopbackHost(host) {
			writeError(w, http.StatusForbidden, "host not allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
