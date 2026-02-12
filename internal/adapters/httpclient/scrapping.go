package httpclient

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/andybalholm/brotli"
)

type ScrapingResult struct {
	URL        *url.URL          `json:"url"`
	StatusCode int               `json:"status_code"`
	Header     *http.Header      `json:"headers"`
	HeaderMap  map[string]string `json:"header_map"`
	Body       []byte            `json:"body"`
	Document   *goquery.Document `json:"-"`
	Error      string            `json:"error,omitempty"`
}

type ScrapingDecompressResult struct {
	*ScrapingResult
	// Body string
	BodyString string `json:"body_string"`
}

type ScrapingOptions struct {
	// Custom headers untuk request
	Headers map[string]string

	// Timeout untuk single request
	Timeout time.Duration

	// Retry attempts
	MaxRetries int

	// Delay antara retries
	RetryDelay time.Duration

	// User agent custom
	UserAgent string

	// Allowed status codes (default: 200)
	AllowedStatusCodes []int

	// Maximum body size (default: 10MB)
	MaxBodySize int64
}

// Scrape melakukan HTTP request dan return raw HTML
func (c *Client) Scrape(ctx context.Context, method string, url string, body io.Reader, opts *ScrapingOptions) (*ScrapingResult, error) {
	if opts == nil {
		opts = &ScrapingOptions{}
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return &ScrapingResult{
			URL:   req.URL,
			Error: fmt.Sprintf("failed to create request: %v", err),
		}, err
	}

	if opts.Headers != nil {
		for key, value := range opts.Headers {
			req.Header.Set(key, value)
		}
	}

	if opts.UserAgent != "" {
		req.Header.Set("User-Agent", opts.UserAgent)
	}

	var resp *http.Response
	attempts := 1
	if opts.MaxRetries > 0 {
		attempts = opts.MaxRetries
	}

	retryDelay := 1 * time.Second
	if opts.RetryDelay > 0 {
		retryDelay = opts.RetryDelay
	}

	var lastErr error
	for i := 0; i < attempts; i++ {
		if opts.Timeout > 0 {
			ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
			resp, err = c.Do(ctx, req)
			cancel()
		} else {
			resp, err = c.Do(ctx, req)
		}

		if err == nil {
			break
		}

		lastErr = err
		if i < attempts-1 {
			select {
			case <-time.After(retryDelay):
			case <-ctx.Done():
				return &ScrapingResult{
					URL:   req.URL,
					Error: fmt.Sprintf("context cancelled: %v", ctx.Err()),
				}, ctx.Err()
			}
		}
	}

	if lastErr != nil {
		return &ScrapingResult{
			URL:   req.URL,
			Error: fmt.Sprintf("all retries failed: %v", lastErr),
		}, lastErr
	}

	defer resp.Body.Close()

	allowedCodes := []int{200}
	if len(opts.AllowedStatusCodes) > 0 {
		allowedCodes = opts.AllowedStatusCodes
	}

	isAllowed := slices.Contains(allowedCodes, resp.StatusCode)

	if !isAllowed {
		return &ScrapingResult{
			URL:        req.URL,
			StatusCode: resp.StatusCode,
			Error:      fmt.Sprintf("unexpected status code: %d", resp.StatusCode),
		}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	maxSize := int64(10 * 1024 * 1024)
	if opts.MaxBodySize > 0 {
		maxSize = opts.MaxBodySize
	}

	limitedReader := io.LimitReader(resp.Body, maxSize)
	readBody, err := io.ReadAll(limitedReader)
	if err != nil {
		return &ScrapingResult{
			URL:        req.URL,
			StatusCode: resp.StatusCode,
			Error:      fmt.Sprintf("failed to read body: %v", err),
		}, err
	}

	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	return &ScrapingResult{
		URL:        req.URL,
		StatusCode: resp.StatusCode,
		Header:     &resp.Header,
		HeaderMap:  headers,
		Body:       readBody,
	}, nil
}

// ScrapeAndParseDocument melakukan scraping dan parse HTML sekaligus dengan goquery
func (c *Client) ScrapeAndParseDocument(ctx context.Context, method string, url string, body io.Reader, opts *ScrapingOptions) (*ScrapingResult, error) {
	result, err := c.Scrape(ctx, method, url, body, opts)
	if err != nil {
		return result, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(result.Body)))
	if err != nil {
		result.Error = fmt.Sprintf("failed to parse HTML: %v", err)
		return result, err
	}

	result.Document = doc

	return result, nil
}

// ScrapeAndDecompres melakukan scraping dan dekompresi body jika diperlukan
func (c *Client) ScrapeAndDecompres(ctx context.Context, method string, url string, body io.Reader, opts *ScrapingOptions) (*ScrapingDecompressResult, error) {
	result, err := c.Scrape(ctx, method, url, body, opts)
	if err != nil {
		return &ScrapingDecompressResult{
			ScrapingResult: result,
			BodyString:     "",
		}, err
	}

	if decompressed, err := decompressBody(result.Body, result.Header.Get("Content-Encoding")); err == nil {
		result.Body = decompressed
	}

	bodyStr := string(result.Body)

	return &ScrapingDecompressResult{
		ScrapingResult: result,
		BodyString:     bodyStr,
	}, nil
}

// BatchScrape melakukan scraping untuk multiple URLs
func (c *Client) BatchScrape(ctx context.Context, urls []string, opts *ScrapingOptions) []*ScrapingResult {
	results := make([]*ScrapingResult, len(urls))

	for i, url := range urls {
		result, _ := c.Scrape(ctx, http.MethodGet, url, nil, opts)
		results[i] = result

		if i < len(urls)-1 {
			select {
			case <-time.After(500 * time.Millisecond):
			case <-ctx.Done():
				return results
			}
		}
	}

	return results
}

// BatchScrapeAndParse melakukan batch scraping dan parse sekaligus
func (c *Client) BatchScrapeAndParse(ctx context.Context, urls []string, opts *ScrapingOptions) []*ScrapingResult {
	results := make([]*ScrapingResult, len(urls))

	for i, url := range urls {
		result, _ := c.ScrapeAndParseDocument(ctx, http.MethodGet, url, nil, opts)
		results[i] = result

		// Rate limiting - delay between requests
		if i < len(urls)-1 {
			select {
			case <-time.After(500 * time.Millisecond):
			case <-ctx.Done():
				return results
			}
		}
	}

	return results
}

// decompressBody handles both gzip and brotli decompression
func decompressBody(body []byte, encoding string) ([]byte, error) {
	if strings.Contains(strings.ToLower(encoding), "br") {
		// Brotli compression
		reader := brotli.NewReader(bytes.NewReader(body))
		decompressed := make([]byte, 0, len(body)*3)
		buf := make([]byte, 32768)
		for {
			n, err := reader.Read(buf)
			if n > 0 {
				decompressed = append(decompressed, buf[:n]...)
			}
			if err != nil {
				if err == io.EOF {
					break
				}
				return nil, fmt.Errorf("brotli decompression failed: %w", err)
			}
		}
		return decompressed, nil
	} else if strings.Contains(strings.ToLower(encoding), "gzip") {
		// Gzip compression
		reader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("gzip reader creation failed: %w", err)
		}
		defer reader.Close()
		return io.ReadAll(reader)
	} else if len(body) > 2 && body[0] == 0x03 {
		// Likely brotli by magic bytes
		reader := brotli.NewReader(bytes.NewReader(body))
		decompressed := make([]byte, 0, len(body)*3)
		buf := make([]byte, 32768)
		for {
			n, err := reader.Read(buf)
			if n > 0 {
				decompressed = append(decompressed, buf[:n]...)
			}
			if err != nil {
				if err == io.EOF {
					break
				}
				return nil, fmt.Errorf("brotli (magic bytes) decompression failed: %w", err)
			}
		}
		return decompressed, nil
	}
	return body, nil
}
