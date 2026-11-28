package httpapi

import (
	"crypto/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ValidBrowserOrigin reports whether raw is a supported serialized HTTP origin.
func ValidBrowserOrigin(raw string) bool {
	return canonicalOrigin(raw) != ""
}

func canonicalOrigin(raw string) string {
	// Origin is a single serialized origin, without credentials, path, query, or fragment.
	if strings.ContainsAny(raw, "?#%") {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Hostname() == "" || u.Path != "" || strings.HasSuffix(u.Host, ":") {
		return ""
	}
	if strings.Count(u.Host, ":") > 1 && !strings.HasPrefix(u.Host, "[") {
		return ""
	}
	scheme := strings.ToLower(u.Scheme)
	port := u.Port()
	switch scheme {
	case "http":
		if port == "" {
			port = "80"
		}
	case "https":
		if port == "" {
			port = "443"
		}
	default:
		return ""
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return ""
	}
	return scheme + "://" + net.JoinHostPort(strings.ToLower(u.Hostname()), strconv.FormatUint(number, 10))
}

func (s *Server) matchesOrigin(raw string) bool {
	return s.browserOrigin != "" && canonicalOrigin(raw) == s.browserOrigin
}

func (s *Server) logOriginRejection(w http.ResponseWriter, r *http.Request, origin, fetchSite, reason string, sameOrigin bool) {
	requestID := rand.Text()
	w.Header().Set("X-Request-ID", requestID)
	if s.log != nil {
		s.log.WarnContext(r.Context(), "browser origin rejected",
			"request_id", requestID, "instance", s.instance, "method", r.Method,
			"reason", reason, "origin", limitHeader(origin),
			"configured_origin", s.origin, "origin_matches", sameOrigin,
			"sec_fetch_site", limitHeader(fetchSite))
	}
}

func limitHeader(value string) string {
	const maxLoggedHeader = 512
	if len(value) > maxLoggedHeader {
		return value[:maxLoggedHeader] + "..."
	}
	return value
}
