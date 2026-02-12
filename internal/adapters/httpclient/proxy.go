package httpclient

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/MomoPi-Dark/boilerplate/pkg/configs"
	"golang.org/x/net/proxy"
)

var proxyBypassDomains = []string{}

var (
	proxyMu             sync.RWMutex
	currentProxyRotator *proxyRotator
)

type proxyRotator struct {
	proxies []*url.URL
	idx     uint32
}

type proxyAwareTransport struct {
	base    http.RoundTripper
	cacheMu sync.RWMutex
	cached  map[string]*http.Transport
}

func ReloadProxies(cfg *configs.AppConfig) {
	proxyMu.Lock()
	defer proxyMu.Unlock()
	currentProxyRotator = loadProxyRotatorFromEnv(cfg)
}

func loadProxyRotatorFromEnv(cfg *configs.AppConfig) *proxyRotator {
	listEnv := cfg.ProxyUrls
	single := cfg.ProxyURL

	var list []string
	if listEnv != "" {
		parts := strings.FieldsFunc(listEnv, func(r rune) bool { return r == '\n' || r == ',' || r == ';' })
		list = append(list, parts...)
	}
	if single != "" {
		list = append(list, single)
	}
	if len(list) == 0 {
		return nil
	}

	return newProxyRotator(list)
}

func newProxyRotator(rawList []string) *proxyRotator {
	rot := &proxyRotator{}
	for _, raw := range rawList {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") && !strings.HasPrefix(raw, "socks5://") {
			raw = "http://" + raw
		}
		if u, err := url.Parse(raw); err == nil {
			rot.proxies = append(rot.proxies, u)
		}
	}
	return rot
}

func (r *proxyRotator) next() *url.URL {
	if r == nil || len(r.proxies) == 0 {
		return nil
	}
	i := atomic.AddUint32(&r.idx, 1)
	return r.proxies[(int(i)-1)%len(r.proxies)]
}

func (pat *proxyAwareTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if shouldBypassProxy(req.URL.Hostname()) {
		return pat.base.RoundTrip(req)
	}
	proxyMu.RLock()
	rot := currentProxyRotator
	proxyMu.RUnlock()
	if rot == nil {
		return pat.base.RoundTrip(req)
	}
	proxyURL := rot.next()
	if proxyURL == nil {
		return pat.base.RoundTrip(req)
	}

	key := proxyURL.String()
	pat.cacheMu.RLock()
	ct := pat.cached[key]
	pat.cacheMu.RUnlock()
	if ct == nil {
		if bt, ok := pat.base.(*http.Transport); ok {
			nt := bt.Clone()
			scheme := proxyURL.Scheme
			if scheme == "socks5" || scheme == "socks5h" {
				dialer, err := proxy.SOCKS5("tcp", proxyURL.Host, nil, proxy.Direct)
				if err != nil {
					log.Warnf("[proxy] failed build socks5 dialer %s: %v", proxyURL.Host, err)
				} else {
					nt.Proxy = nil
					nt.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
						ch := make(chan struct {
							c net.Conn
							e error
						}, 1)
						go func() {
							c, e := dialer.Dial(network, address)
							ch <- struct {
								c net.Conn
								e error
							}{c, e}
						}()
						select {
						case <-ctx.Done():
							return nil, ctx.Err()
						case r := <-ch:
							return r.c, r.e
						}
					}
				}
			} else {
				nt.Proxy = http.ProxyURL(proxyURL)
			}
			pat.cacheMu.Lock()
			if pat.cached == nil {
				pat.cached = make(map[string]*http.Transport)
			}
			pat.cached[key] = nt
			pat.cacheMu.Unlock()
			ct = nt
		}
	}
	if ct == nil {
		return pat.base.RoundTrip(req)
	}

	resp, err := ct.RoundTrip(req)
	if err != nil {
		if shouldFallbackProxy(err) && !isProxyStrict() {
			log.Infof("[proxy] fallback direct due to error: %v", err)
			return pat.base.RoundTrip(req)
		}
		if !isProxyStrict() && strings.Contains(err.Error(), "malformed HTTP response") {
			log.Infof("[proxy] fallback direct due to malformed HTTP response from proxy")
			return pat.base.RoundTrip(req)
		}
	} else if resp != nil && shouldFallbackStatus(resp.StatusCode) {
		if !isProxyStrict() {
			log.Infof("[proxy] fallback direct due to status %d from proxy", resp.StatusCode)
			_ = drainAndClose(resp)
			return pat.base.RoundTrip(req)
		}
	}
	return resp, err
}

func shouldBypassProxy(host string) bool {
	host = strings.ToLower(host)
	for _, d := range proxyBypassDomains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func shouldFallbackProxy(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if strings.Contains(err.Error(), "connection refused") || netErr.Timeout() {
			return true
		}
	}
	if strings.Contains(err.Error(), "proxyconnect") || strings.Contains(err.Error(), "dial tcp") || strings.Contains(err.Error(), "connect: connection refused") {
		if strings.Contains(err.Error(), "refused") || strings.Contains(err.Error(), "i/o timeout") {
			return true
		}
	}
	return false
}

func shouldFallbackStatus(code int) bool {
	switch code {
	case http.StatusBadRequest, http.StatusForbidden, http.StatusProxyAuthRequired, http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func isProxyStrict() bool {
	return configs.Load().ProxyStrict
}
