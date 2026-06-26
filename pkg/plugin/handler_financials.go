package plugin

import (
	"context"
	"sort"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// handleFinancials serves the time series for one XBRL concept (e.g. Revenues)
// as reported across a company's filings. Each point is anchored to the period
// it covers, so it lines up naturally on a time axis.
func (d *Datasource) handleFinancials(ctx context.Context, m models.QueryModel) backend.DataResponse {
	if m.Ticker == "" || m.Concept == "" {
		return badRequest("enter a ticker and an XBRL concept")
	}

	taxonomy := m.Taxonomy
	if taxonomy == "" {
		taxonomy = "us-gaap"
	}

	res, err := d.client.GetFinancialConcept(ctx, m.Ticker, m.Concept, taxonomy)
	if err != nil {
		return errorResponse(err)
	}

	type point struct {
		t time.Time
		v float64
	}
	points := make([]point, 0, len(res.Series))
	unit := ""
	for _, mv := range res.Series {
		t, ok := parseAPIDate(mv.PeriodEnd)
		if !ok {
			continue
		}
		points = append(points, point{t: t, v: mv.Value})
		if unit == "" {
			unit = mv.Unit
		}
	}
	sort.Slice(points, func(i, j int) bool { return points[i].t.Before(points[j].t) })

	times := make([]time.Time, len(points))
	values := make([]float64, len(points))
	for i, p := range points {
		times[i] = p.t
		values[i] = p.v
	}

	label := res.Label
	if label == "" {
		label = res.Concept
	}

	frame := data.NewFrame(label,
		data.NewField("time", nil, times),
		numberField("value", res.Ticker+" "+label, financialUnit(unit), values),
	)
	frame.Meta = &data.FrameMeta{Type: data.FrameTypeTimeSeriesWide}
	return singleFrame(frame)
}

// financialUnit maps the XBRL unit string onto a Grafana display unit.
func financialUnit(unit string) string {
	switch unit {
	case "USD":
		return "currencyUSD"
	case "USD/shares":
		return "currencyUSD"
	case "shares":
		return "short"
	default:
		return ""
	}
}
