package httpclient

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/MomoPi-Dark/boilerplate/pkg/configs"
)

type UserAgentConfig struct {
	UpdateInterval time.Duration
}

type HttpConfigs struct {
	*UserAgentConfig
}

type Client struct {
	*http.Client
}

func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	return c.Client.Do(req.WithContext(ctx))
}

var (
	defaultClient     *Client
	defaultClientOnce sync.Once
)

func DefaultClient() *Client {
	defaultClientOnce.Do(func() {
		defaultClient = New(HttpConfigs{UserAgentConfig: &UserAgentConfig{UpdateInterval: 10 * time.Second}})
	})
	return defaultClient
}

func New(c ...HttpConfigs) *Client {
	config := resolveConfig(c)

	baseDialer := &net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}

	dialContextPreferIPv4 := func(ctx context.Context, network, address string) (net.Conn, error) {
		if strings.HasPrefix(network, "tcp") {
			if c, err := (&net.Dialer{Timeout: baseDialer.Timeout, KeepAlive: baseDialer.KeepAlive}).DialContext(ctx, "tcp4", address); err == nil {
				return c, nil
			}
			return (&net.Dialer{Timeout: baseDialer.Timeout, KeepAlive: baseDialer.KeepAlive}).DialContext(ctx, "tcp6", address)
		}
		return baseDialer.DialContext(ctx, network, address)
	}

	httpTransport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialContextPreferIPv4,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		DisableKeepAlives:     false,
	}

	appConfig := configs.Load()
	ReloadProxies(&appConfig)

	pat := &proxyAwareTransport{base: httpTransport, cached: make(map[string]*http.Transport)}
	uaTransport := newUserAgentTransport(pat)

	httpClient := &http.Client{Timeout: clientTimeout, Transport: uaTransport}

	httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		uaTransport.UpdateUserAgent()
		return nil
	}

	go uaTransport.StartUpdatingUserAgent(config.UserAgentConfig.UpdateInterval)

	return &Client{httpClient}
}

func resolveConfig(c []HttpConfigs) HttpConfigs {
	if len(c) == 0 {
		return HttpConfigs{UserAgentConfig: &UserAgentConfig{UpdateInterval: 5 * time.Second}}
	}

	config := c[0]
	if config.UserAgentConfig == nil {
		config.UserAgentConfig = &UserAgentConfig{UpdateInterval: 5 * time.Second}
	}

	return config
}
