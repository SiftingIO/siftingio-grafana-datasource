package plugin

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/httpclient"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

const (
	maxRetries     = 3
	maxRetryWait   = 8 * time.Second
	requestTimeout = 30 * time.Second
)

// Client is a thin, typed wrapper around the Sifting IO data plane. It owns an
// HTTP client preconfigured with the API key, gzip negotiation, and retry
// behaviour, plus the base URL for the configured instance.
type Client struct {
	http    *http.Client
	baseURL string
}

// NewClient builds a Client from the data source instance settings. It starts
// from Grafana's own HTTP options (so proxy and TLS settings are respected) and
// layers the Sifting-specific middlewares closest to the wire.
func NewClient(ctx context.Context, settings *models.PluginSettings, instance backend.DataSourceInstanceSettings) (*Client, error) {
	opts, err := instance.HTTPClientOptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("http client options: %w", err)
	}

	if opts.Timeouts == nil {
		timeouts := httpclient.DefaultTimeoutOptions
		opts.Timeouts = &timeouts
	}
	opts.Timeouts.Timeout = requestTimeout

	// Keep Grafana's default middlewares (tracing, metrics, error source, ...)
	// and append ours so they run innermost — apiKey and gzip touch the raw
	// request/response, and retry re-runs the inner chain on a 429.
	if opts.Middlewares == nil {
		opts.Middlewares = httpclient.DefaultMiddlewares()
	}
	opts.Middlewares = append(opts.Middlewares,
		retryMiddleware(maxRetries),
		gzipMiddleware(),
		apiKeyMiddleware(settings.Secrets.APIKey),
	)

	httpClient, err := httpclient.New(opts)
	if err != nil {
		return nil, fmt.Errorf("new http client: %w", err)
	}

	return &Client{http: httpClient, baseURL: settings.BaseURL}, nil
}

// apiKeyMiddleware attaches the API key as the X-API-Key header. We deliberately
// avoid the ?api_key= query form so the key never lands in a URL or access log.
func apiKeyMiddleware(key string) httpclient.Middleware {
	return httpclient.NamedMiddlewareFunc("sifting-apikey", func(_ httpclient.Options, next http.RoundTripper) http.RoundTripper {
		return httpclient.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			if key != "" {
				req.Header.Set("X-API-Key", key)
			}
			return next.RoundTrip(req)
		})
	})
}

// gzipMiddleware asks for gzip on every request — several endpoints return 406
// without it — and decompresses the response ourselves. Because we set
// Accept-Encoding by hand, Go's transport leaves the body compressed for us to
// handle here.
func gzipMiddleware() httpclient.Middleware {
	return httpclient.NamedMiddlewareFunc("sifting-gzip", func(_ httpclient.Options, next http.RoundTripper) http.RoundTripper {
		return httpclient.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			req.Header.Set("Accept-Encoding", "gzip")
			res, err := next.RoundTrip(req)
			if err != nil || res == nil {
				return res, err
			}
			if strings.EqualFold(res.Header.Get("Content-Encoding"), "gzip") {
				zr, zerr := gzip.NewReader(res.Body)
				if zerr != nil {
					_ = res.Body.Close()
					return nil, fmt.Errorf("gzip reader: %w", zerr)
				}
				res.Body = gzipReadCloser{reader: zr, underlying: res.Body}
				res.Header.Del("Content-Encoding")
				res.Header.Del("Content-Length")
				res.ContentLength = -1
				res.Uncompressed = true
			}
			return res, nil
		})
	})
}

// retryMiddleware retries a handful of transient statuses. On a 429 it waits for
// the time the server asks for (Retry-After), otherwise it backs off
// exponentially. GET requests carry no body, so replaying them is safe.
func retryMiddleware(retries int) httpclient.Middleware {
	return httpclient.NamedMiddlewareFunc("sifting-retry", func(_ httpclient.Options, next http.RoundTripper) http.RoundTripper {
		return httpclient.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			for attempt := 0; ; attempt++ {
				res, err := next.RoundTrip(req)
				if err != nil {
					return res, err
				}
				if attempt >= retries || !shouldRetry(res.StatusCode) {
					return res, nil
				}

				wait := retryDelay(res, attempt)
				// Drain a little of the body so the connection can be reused,
				// then close it before the next attempt.
				_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 2048))
				_ = res.Body.Close()

				select {
				case <-req.Context().Done():
					return nil, req.Context().Err()
				case <-time.After(wait):
				}
			}
		})
	})
}

func shouldRetry(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func retryDelay(res *http.Response, attempt int) time.Duration {
	if seconds := res.Header.Get("Retry-After"); seconds != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(seconds)); err == nil && n >= 0 {
			if wait := time.Duration(n) * time.Second; wait <= maxRetryWait {
				return wait
			}
			return maxRetryWait
		}
	}
	// Exponential backoff: 250ms, 500ms, 1s, ... capped.
	wait := 250 * time.Millisecond * (1 << attempt)
	if wait > maxRetryWait {
		return maxRetryWait
	}
	return wait
}

// gzipReadCloser closes both the gzip reader and the wire body underneath it.
type gzipReadCloser struct {
	reader     *gzip.Reader
	underlying io.ReadCloser
}

func (g gzipReadCloser) Read(p []byte) (int, error) { return g.reader.Read(p) }

func (g gzipReadCloser) Close() error {
	err := g.reader.Close()
	if cerr := g.underlying.Close(); cerr != nil && err == nil {
		err = cerr
	}
	return err
}

// doJSON performs a GET and decodes a successful JSON body into out. Non-2xx
// responses are turned into a friendly apiError.
func (c *Client) doJSON(ctx context.Context, path string, query url.Values, out any) error {
	requestURL := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		requestURL += "?" + encoded
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return backend.DownstreamError(err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return parseAPIError(res)
	}

	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func parseAPIError(res *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64*1024))
	var decoded models.APIError
	_ = json.Unmarshal(body, &decoded)
	return newAPIError(res.StatusCode, decoded)
}

// pathSegments escapes and joins dynamic path segments. Tickers, FX pairs and
// DEX symbols can contain characters that need escaping.
func pathSegments(segments ...string) string {
	var b strings.Builder
	for _, s := range segments {
		b.WriteByte('/')
		b.WriteString(url.PathEscape(s))
	}
	return b.String()
}
