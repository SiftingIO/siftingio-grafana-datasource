package plugin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func TestClientSendsAPIKeyAndAcceptsGzip(t *testing.T) {
	var gotKey, gotAccept string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-API-Key")
		gotAccept = r.Header.Get("Accept-Encoding")
		writeGzip(t, w, `{"data":[{"t":1700000000000,"o":1,"h":2,"l":0.5,"c":1.5,"v":10}],"meta":{}}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, "secret-key")
	res, err := client.GetBars(context.Background(), "crypto", "BTCUSD", barsParams{Interval: "1m"})
	if err != nil {
		t.Fatalf("GetBars: %v", err)
	}

	if gotKey != "secret-key" {
		t.Errorf("X-API-Key = %q, want secret-key", gotKey)
	}
	if !strings.Contains(gotAccept, "gzip") {
		t.Errorf("Accept-Encoding = %q, want it to include gzip", gotAccept)
	}
	if len(res.Data) != 1 {
		t.Fatalf("decoded %d bars, want 1", len(res.Data))
	}
	if res.Data[0].C != 1.5 {
		t.Errorf("close = %v, want 1.5", res.Data[0].C)
	}
}

func TestClientRetriesOn429(t *testing.T) {
	var hits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			writePlainJSON(t, w, `{"error":"rate_limited"}`)
			return
		}
		writePlainJSON(t, w, `{"data":[],"meta":{}}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, "k")
	if _, err := client.GetSymbols(context.Background(), url.Values{}); err != nil {
		t.Fatalf("expected success after one retry, got %v", err)
	}
	if hits != 2 {
		t.Errorf("server hit %d times, want 2 (one 429, one success)", hits)
	}
}

func TestClientErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		wantStatus int
		wantSource backend.ErrorSource
		contains   string
	}{
		{"unauthorized", http.StatusUnauthorized, `{"error":"unauthorized"}`, 401, backend.ErrorSourceDownstream, "API key"},
		{"forbidden", http.StatusForbidden, `{"error":"forbidden"}`, 403, backend.ErrorSourceDownstream, "subscription"},
		{"gzip required", http.StatusNotAcceptable, `{"error":"gzip_required"}`, 406, backend.ErrorSourcePlugin, "gzip"},
		{"data unavailable", http.StatusUnprocessableEntity, `{"error":"data_unavailable","earliest":"2021-01-01"}`, 422, backend.ErrorSourceDownstream, "2021-01-01"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				writePlainJSON(t, w, tc.body)
			}))
			defer server.Close()

			client := newTestClient(t, server.URL, "k")
			_, err := client.GetRatios(context.Background(), "AAPL")

			var ae *apiError
			if !asAPIError(err, &ae) {
				t.Fatalf("error = %v, want *apiError", err)
			}
			if ae.status != tc.wantStatus {
				t.Errorf("status = %d, want %d", ae.status, tc.wantStatus)
			}
			if ae.source != tc.wantSource {
				t.Errorf("source = %v, want %v", ae.source, tc.wantSource)
			}
			if !strings.Contains(ae.message, tc.contains) {
				t.Errorf("message = %q, want it to contain %q", ae.message, tc.contains)
			}
		})
	}
}

// asAPIError is a tiny helper so the test reads cleanly.
func asAPIError(err error, target **apiError) bool {
	ae, ok := err.(*apiError)
	if ok {
		*target = ae
	}
	return ok
}
