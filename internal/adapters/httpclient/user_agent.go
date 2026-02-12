package httpclient

import (
	"net/http"
	"sync/atomic"
	"time"

	"github.com/MomoPi-Dark/boilerplate/internal/adapters/middleware"
)

type userAgentTransport struct {
	Transport http.RoundTripper
	ua        atomic.Value
}

func newUserAgentTransport(base http.RoundTripper) *userAgentTransport {
	t := &userAgentTransport{Transport: base}
	t.UpdateUserAgent()
	return t
}

func (uat *userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if ua, ok := uat.ua.Load().(string); ok {
		req.Header.Set("User-Agent", ua)
	} else {
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Nakama/1.0; +http.Client)")
	}

	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Cache-Control", "max-age=0")

	return uat.Transport.RoundTrip(req)
}

func (uat *userAgentTransport) UpdateUserAgent() {
	uat.ua.Store(middleware.GetUserAgent())
}

func (uat *userAgentTransport) StartUpdatingUserAgent(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		uat.UpdateUserAgent()
	}
}
