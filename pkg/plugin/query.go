package plugin

import (
	"context"
	"encoding/json"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// query parses a single Grafana query and routes it to the handler for its
// type. Each handler is responsible for talking to the API and returning a
// fully-formed DataResponse.
func (d *Datasource) query(ctx context.Context, q backend.DataQuery) backend.DataResponse {
	var m models.QueryModel
	if err := json.Unmarshal(q.JSON, &m); err != nil {
		return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, "could not parse the query: "+err.Error())
	}

	switch m.QueryType {
	case models.QueryTypeBars:
		return d.handleBars(ctx, q, m)
	case models.QueryTypeLast:
		return d.handleLast(ctx, m)
	case models.QueryTypeSnapshot:
		return d.handleSnapshot(ctx, m)
	case models.QueryTypeFinancials:
		return d.handleFinancials(ctx, m)
	case models.QueryTypeRatios:
		return d.handleRatios(ctx, m)
	case models.QueryTypeEconomicCalendar:
		return d.handleEconomicCalendar(ctx, q, m)
	case models.QueryTypeMarketStatus:
		return d.handleMarketStatus(ctx, m)
	case "":
		return badRequest("pick a query type to get started")
	default:
		return badRequest("unsupported query type: " + string(m.QueryType))
	}
}
