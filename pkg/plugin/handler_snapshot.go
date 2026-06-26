package plugin

import (
	"context"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// handleSnapshot serves the latest tick for every symbol in a venue (or a
// requested subset) as a table — one row per symbol, handy for a market-wide
// board.
func (d *Datasource) handleSnapshot(ctx context.Context, m models.QueryModel) backend.DataResponse {
	if m.Venue == "" {
		return badRequest("choose a venue")
	}

	res, err := d.client.GetSnapshot(ctx, m.Venue, m.Symbols)
	if err != nil {
		return errorResponse(err)
	}

	n := len(res.Data)
	symbols := make([]string, n)
	price := make([]float64, n)
	bid := make([]float64, n)
	bidSize := make([]float64, n)
	ask := make([]float64, n)
	askSize := make([]float64, n)
	times := make([]time.Time, n)

	for i, e := range res.Data {
		symbols[i] = e.Symbol
		price[i] = parsePrice(e.Price)
		bid[i] = parsePrice(e.Bid)
		bidSize[i] = parsePrice(e.BidSize)
		ask[i] = parsePrice(e.Ask)
		askSize[i] = parsePrice(e.AskSize)
		times[i] = msToTime(e.Time)
	}

	unit := priceUnitForVenue(m.Venue)
	frame := data.NewFrame("snapshot",
		data.NewField("symbol", nil, symbols),
		numberField("price", "Price", unit, price),
		numberField("bid", "Bid", unit, bid),
		numberField("bidSize", "Bid size", "short", bidSize),
		numberField("ask", "Ask", unit, ask),
		numberField("askSize", "Ask size", "short", askSize),
		data.NewField("time", nil, times),
	)
	frame.Meta = &data.FrameMeta{
		Type:                   data.FrameTypeTable,
		PreferredVisualization: data.VisTypeTable,
	}
	return singleFrame(frame)
}
