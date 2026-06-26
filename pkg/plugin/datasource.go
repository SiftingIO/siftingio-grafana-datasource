package plugin

import (
	"context"
	"net/url"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/resource/httpadapter"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// The Datasource implements the handlers Grafana needs from a backend data
// source: it answers queries, reports health, serves the resource endpoints the
// query editor calls, and cleans up after itself.
var (
	_ backend.QueryDataHandler      = (*Datasource)(nil)
	_ backend.CheckHealthHandler    = (*Datasource)(nil)
	_ backend.CallResourceHandler   = (*Datasource)(nil)
	_ instancemgmt.InstanceDisposer = (*Datasource)(nil)
)

// Datasource is one configured Sifting IO connection. It holds the parsed
// settings and a ready-to-use API client, plus the resource router for the
// query editor.
type Datasource struct {
	settings *models.PluginSettings
	client   *Client
	resource backend.CallResourceHandler
}

// NewDatasource builds a Datasource from the instance settings Grafana provides.
// It is the factory passed to datasource.Manage, called once per data source and
// again whenever the settings change.
func NewDatasource(ctx context.Context, instance backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	settings, err := models.LoadPluginSettings(instance)
	if err != nil {
		return nil, err
	}

	client, err := NewClient(ctx, settings, instance)
	if err != nil {
		return nil, err
	}

	ds := &Datasource{settings: settings, client: client}
	ds.resource = httpadapter.New(ds.resourceRoutes())
	return ds, nil
}

// Dispose is called when the instance is replaced. There is nothing to release
// here — the HTTP client uses pooled connections that idle out on their own —
// but the hook is kept so the contract is explicit.
func (d *Datasource) Dispose() {}

// QueryData runs each query in the request and collects the responses by RefID.
func (d *Datasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	response := backend.NewQueryDataResponse()
	for _, q := range req.Queries {
		response.Responses[q.RefID] = d.query(ctx, q)
	}
	return response, nil
}

// CheckHealth backs the "Save & test" button. It makes the cheapest authenticated
// call available — listing a single symbol — so a bad or missing key surfaces as
// a clear message instead of failing later inside a panel.
func (d *Datasource) CheckHealth(ctx context.Context, _ *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	if d.settings.Secrets.APIKey == "" {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: "Add your Sifting IO API key to finish setting up the data source.",
		}, nil
	}

	probe := url.Values{}
	probe.Set("limit", "1")
	if _, err := d.client.GetSymbols(ctx, probe); err != nil {
		message := err.Error()
		if ae, ok := err.(*apiError); ok {
			message = ae.message
		}
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: message}, nil
	}

	return &backend.CheckHealthResult{
		Status:  backend.HealthStatusOk,
		Message: "Connected to Sifting IO.",
	}, nil
}

// CallResource serves the query-editor helper endpoints (symbol search, picklists).
func (d *Datasource) CallResource(ctx context.Context, req *backend.CallResourceRequest, sender backend.CallResourceResponseSender) error {
	return d.resource.CallResource(ctx, req, sender)
}
