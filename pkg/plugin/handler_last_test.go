package plugin

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

func TestHandleLastParsesStringPrice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writePlainJSON(t, w, `{"s":"BTCUSD","p":"123.45","P":"0.5","t":1700000000000}`)
	}))
	defer server.Close()

	ds := newTestDatasource(t, server)
	resp := ds.handleLast(context.Background(), models.QueryModel{LastKind: "trade", Venue: "crypto", Symbol: "BTCUSD"})
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	price := resp.Frames[0].Fields[1].At(0).(float64)
	if price != 123.45 {
		t.Errorf("price = %v, want 123.45", price)
	}
}

func TestHandleLastMalformedPriceBecomesNaN(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writePlainJSON(t, w, `{"s":"BTCUSD","p":"not-a-number","P":"","t":1700000000000}`)
	}))
	defer server.Close()

	ds := newTestDatasource(t, server)
	resp := ds.handleLast(context.Background(), models.QueryModel{LastKind: "trade", Venue: "crypto", Symbol: "BTCUSD"})
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	price := resp.Frames[0].Fields[1].At(0).(float64)
	if !math.IsNaN(price) {
		t.Errorf("price = %v, want NaN for an unparseable value", price)
	}
}
