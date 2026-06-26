package plugin

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// writeGzip responds with a gzip-compressed JSON body, mimicking the endpoints
// that always compress (historical bars, snapshot, financials).
func writeGzip(t *testing.T, w http.ResponseWriter, payload string) {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(payload)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Encoding", "gzip")
	_, _ = w.Write(buf.Bytes())
}

// writePlainJSON responds with an uncompressed JSON body.
func writePlainJSON(t *testing.T, w http.ResponseWriter, payload string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, payload)
}

func newTestClient(t *testing.T, baseURL, apiKey string) *Client {
	t.Helper()
	settings := &models.PluginSettings{
		BaseURL: baseURL,
		Secrets: &models.SecretPluginSettings{APIKey: apiKey},
	}
	client, err := NewClient(context.Background(), settings, backend.DataSourceInstanceSettings{})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	return client
}

func newTestDatasource(t *testing.T, server *httptest.Server) *Datasource {
	t.Helper()
	return &Datasource{
		settings: &models.PluginSettings{
			BaseURL: server.URL,
			Secrets: &models.SecretPluginSettings{APIKey: "test-key"},
		},
		client: newTestClient(t, server.URL, "test-key"),
	}
}
