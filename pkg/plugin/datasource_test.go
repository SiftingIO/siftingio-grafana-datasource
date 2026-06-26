package plugin

import (
	"context"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func TestQueryDataRoutesByType(t *testing.T) {
	ds := &Datasource{}

	resp, err := ds.QueryData(context.Background(), &backend.QueryDataRequest{
		Queries: []backend.DataQuery{
			{RefID: "A", JSON: []byte(`{"queryType":"bogus"}`)},
			{RefID: "B", JSON: []byte(`{"queryType":""}`)},
			{RefID: "C", JSON: []byte(`not json`)},
		},
	})
	if err != nil {
		t.Fatalf("QueryData returned a transport error: %v", err)
	}
	if len(resp.Responses) != 3 {
		t.Fatalf("got %d responses, want 3", len(resp.Responses))
	}

	for _, refID := range []string{"A", "B", "C"} {
		if resp.Responses[refID].Error == nil {
			t.Errorf("response %s should carry an error", refID)
		}
	}
}
