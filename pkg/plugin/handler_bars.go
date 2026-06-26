package plugin

import (
	"context"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// maxBarPages caps how many cursor pages we will follow for one query. It keeps
// a pathological range (say, one-minute bars over a decade) from looping
// forever or burning through the rate limit.
const maxBarPages = 20

// handleBars serves historical OHLCV bars as a wide time-series frame. The
// field names (open/high/low/close/volume) are exactly what the Candlestick
// panel looks for, so a bars query drops straight onto one with no field
// mapping.
func (d *Datasource) handleBars(ctx context.Context, q backend.DataQuery, m models.QueryModel) backend.DataResponse {
	if m.AssetClass == "" || m.Symbol == "" {
		return badRequest("choose an asset class and a symbol")
	}

	params := barsParams{
		Start:    formatBound(q.TimeRange.From),
		End:      formatBound(q.TimeRange.To),
		Interval: resolveInterval(m.Interval, q),
		Limit:    clampBarsLimit(m.Limit, m.AssetClass),
	}

	var bars []models.Bar
	for page := 0; page < maxBarPages; page++ {
		res, err := d.client.GetBars(ctx, m.AssetClass, m.Symbol, params)
		if err != nil {
			return errorResponse(err)
		}
		bars = append(bars, res.Data...)
		if res.Meta.NextCursor == "" {
			break
		}
		params.Cursor = res.Meta.NextCursor
	}

	return singleFrame(barsFrame(m.Symbol, m.AssetClass, bars))
}

func barsFrame(symbol, assetClass string, bars []models.Bar) *data.Frame {
	n := len(bars)
	times := make([]time.Time, n)
	open := make([]float64, n)
	high := make([]float64, n)
	low := make([]float64, n)
	closes := make([]float64, n)
	volume := make([]float64, n)

	for i, b := range bars {
		times[i] = msToTime(b.T)
		open[i] = b.O
		high[i] = b.H
		low[i] = b.L
		closes[i] = b.C
		volume[i] = b.V
	}

	priceUnit := priceUnitForVenue(assetClass)
	frame := data.NewFrame(symbol,
		data.NewField("time", nil, times),
		numberField("open", symbol+" open", priceUnit, open),
		numberField("high", symbol+" high", priceUnit, high),
		numberField("low", symbol+" low", priceUnit, low),
		numberField("close", symbol+" close", priceUnit, closes),
		numberField("volume", symbol+" volume", "short", volume),
	)
	frame.Meta = &data.FrameMeta{
		Type:                   data.FrameTypeTimeSeriesWide,
		PreferredVisualization: data.VisTypeGraph,
	}
	return frame
}
