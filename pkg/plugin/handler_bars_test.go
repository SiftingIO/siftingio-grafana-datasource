package plugin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

func TestHandleBarsFollowsCursor(t *testing.T) {
	var firstPage, secondPage int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("cursor") {
		case "":
			firstPage++
			writeGzip(t, w, `{"data":[
				{"t":1700000000000,"o":1,"h":2,"l":0.5,"c":1.5,"v":10},
				{"t":1700000060000,"o":1.5,"h":2.5,"l":1,"c":2,"v":12}
			],"meta":{"next_cursor":"page2"}}`)
		case "page2":
			secondPage++
			writeGzip(t, w, `{"data":[
				{"t":1700000120000,"o":2,"h":3,"l":1.5,"c":2.5,"v":8}
			],"meta":{}}`)
		default:
			t.Errorf("unexpected cursor %q", r.URL.Query().Get("cursor"))
		}
	}))
	defer server.Close()

	ds := newTestDatasource(t, server)
	query := backend.DataQuery{
		TimeRange:     backend.TimeRange{From: time.Unix(1700000000, 0), To: time.Unix(1700000200, 0)},
		MaxDataPoints: 1000,
	}
	model := models.QueryModel{QueryType: models.QueryTypeBars, AssetClass: "crypto", Symbol: "BTCUSD", Interval: "1m"}

	resp := ds.handleBars(context.Background(), query, model)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	if len(resp.Frames) != 1 {
		t.Fatalf("got %d frames, want 1", len(resp.Frames))
	}

	frame := resp.Frames[0]
	wantFields := []string{"time", "open", "high", "low", "close", "volume"}
	if len(frame.Fields) != len(wantFields) {
		t.Fatalf("got %d fields, want %d", len(frame.Fields), len(wantFields))
	}
	for i, name := range wantFields {
		if frame.Fields[i].Name != name {
			t.Errorf("field %d = %q, want %q", i, frame.Fields[i].Name, name)
		}
	}
	if frame.Fields[0].Len() != 3 {
		t.Errorf("got %d rows, want 3 (both pages concatenated)", frame.Fields[0].Len())
	}
	if got := frame.Fields[0].At(0).(time.Time); !got.Equal(time.UnixMilli(1700000000000).UTC()) {
		t.Errorf("first timestamp = %v, want %v", got, time.UnixMilli(1700000000000).UTC())
	}
	if firstPage != 1 || secondPage != 1 {
		t.Errorf("page fetches: first=%d second=%d, want 1 and 1", firstPage, secondPage)
	}
}
