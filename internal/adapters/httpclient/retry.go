package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	requestDelayMu  sync.Mutex
	lastRequestTime time.Time
	minRequestDelay = 100 * time.Millisecond
)

func Do(req *http.Request) (*http.Response, error) {
	c := DefaultClient()
	return DoWithRetry(c, req)
}

func HeadWithRetry(url string) (*http.Response, error) {
	c := DefaultClient()
	req, err := http.NewRequest(http.MethodHead, url, nil)
	if err != nil {
		return nil, err
	}
	return DoWithRetry(c, req)
}

func DoWithRetry(client *Client, req *http.Request) (*http.Response, error) {
	method := strings.ToUpper(req.Method)
	safe := method == http.MethodGet || method == http.MethodHead
	if !safe {
		ctx := req.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		return client.Do(ctx, req)
	}

	enforceRateLimit()

	attempts := 4
	baseDelay := 200 * time.Millisecond
	var lastErr error

	ctx := req.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	for i := range attempts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		attemptReq := req.Clone(ctx)

		resp, err := client.Do(ctx, attemptReq)
		if err == nil {
			if shouldRetryStatus(resp.StatusCode) {
				_ = drainAndClose(resp)

				if resp.StatusCode == http.StatusTooManyRequests {
					retryAfter := getRetryAfterDelay(resp)
					d := retryAfter + time.Duration(rand.Intn(1000)+500)*time.Millisecond
					log.Infof("[ratelimit] 429 received, waiting %v before retry", d)
					select {
					case <-time.After(d):
					case <-ctx.Done():
						return nil, ctx.Err()
					}
				}
			} else {
				return resp, nil
			}
		} else {
			if !isRetryableTransportErr(err) {
				return nil, err
			}
			lastErr = err
		}

		if i < attempts-1 {
			d := backoffWithJitter(baseDelay, i)
			select {
			case <-time.After(d):
			case <-ctx.Done():
				if lastErr == nil {
					lastErr = ctx.Err()
				}
				return nil, lastErr
			}
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("request failed after %d attempts", attempts)
}

func enforceRateLimit() {
	requestDelayMu.Lock()
	defer requestDelayMu.Unlock()

	elapsed := time.Since(lastRequestTime)
	if elapsed < minRequestDelay {
		jitter := time.Duration(rand.Intn(30)+20) * time.Millisecond
		waitTime := minRequestDelay - elapsed + jitter
		time.Sleep(waitTime)
	}
	lastRequestTime = time.Now()
}

func shouldRetryStatus(code int) bool {
	if code == http.StatusTooManyRequests {
		return true
	}
	if code >= 500 && code <= 599 {
		return true
	}
	return false
}

func getRetryAfterDelay(resp *http.Response) time.Duration {
	if resp == nil {
		return 5 * time.Second
	}

	retryAfter := resp.Header.Get("Retry-After")
	if retryAfter == "" {
		return 5 * time.Second
	}

	var seconds int
	if n, err := fmt.Sscanf(retryAfter, "%d", &seconds); err == nil && n == 1 && seconds > 0 {
		if seconds > 60 {
			seconds = 60
		}
		return time.Duration(seconds) * time.Second
	}

	return 5 * time.Second
}

func isRetryableTransportErr(err error) bool {
	if err == nil {
		return false
	}

	var nerr net.Error
	if errors.As(err, &nerr) {
		if nerr.Timeout() {
			return true
		}
	}
	s := strings.ToLower(err.Error())
	if strings.Contains(s, "connection reset by peer") {
		return true
	}
	if strings.Contains(s, "no such host") {
		return true
	}
	if strings.Contains(s, "server sent goaway") || strings.Contains(s, "goaway") {
		return true
	}
	if strings.Contains(s, "http2: stream error") || strings.Contains(s, "http2: client connection lost") {
		return true
	}
	if strings.Contains(s, "unexpected eof") || strings.Contains(s, "read: connection reset") || strings.Contains(s, "eof") {
		return true
	}
	if strings.Contains(s, "tls: handshake failure") || strings.Contains(s, "remote error: tls") {
		return true
	}
	if strings.Contains(s, "i/o timeout") {
		return true
	}
	return false
}

func backoffWithJitter(base time.Duration, attempt int) time.Duration {
	d := base << attempt
	jitter := time.Duration(int64(time.Millisecond) * int64((attempt+1)*50))
	return d + jitter
}

func drainAndClose(resp *http.Response) error {
	if resp == nil || resp.Body == nil {
		return nil
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.Body.Close()
}
