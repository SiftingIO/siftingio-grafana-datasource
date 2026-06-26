package plugin

import (
	"context"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// handleLast serves a single latest value — a trade, a quote, or a DEX pool's
// TVL. The result is a one-row time-series frame, which a Stat or Gauge panel
// reads as "the current number".
func (d *Datasource) handleLast(ctx context.Context, m models.QueryModel) backend.DataResponse {
	kind := m.LastKind
	if kind == "" {
		kind = "trade"
	}

	switch kind {
	case "trade":
		if m.Venue == "" || m.Symbol == "" {
			return badRequest("choose a venue and a symbol")
		}
		trade, err := d.client.GetLastTrade(ctx, m.Venue, m.Symbol)
		if err != nil {
			return errorResponse(err)
		}
		unit := priceUnitForVenue(m.Venue)
		frame := data.NewFrame(m.Symbol,
			data.NewField("time", nil, []time.Time{msToTime(trade.Time)}),
			numberField("price", m.Symbol+" price", unit, []float64{parsePrice(trade.Price)}),
			numberField("size", m.Symbol+" size", "short", []float64{parsePrice(trade.Size)}),
		)
		frame.Meta = &data.FrameMeta{Type: data.FrameTypeTimeSeriesWide}
		return singleFrame(frame)

	case "quote":
		if m.Venue == "" || m.Symbol == "" {
			return badRequest("choose a venue and a symbol")
		}
		quote, err := d.client.GetLastQuote(ctx, m.Venue, m.Symbol)
		if err != nil {
			return errorResponse(err)
		}
		unit := priceUnitForVenue(m.Venue)
		frame := data.NewFrame(m.Symbol,
			data.NewField("time", nil, []time.Time{msToTime(quote.Time)}),
			numberField("bid", m.Symbol+" bid", unit, []float64{parsePrice(quote.Bid)}),
			numberField("bidSize", m.Symbol+" bid size", "short", []float64{parsePrice(quote.BidSize)}),
			numberField("ask", m.Symbol+" ask", unit, []float64{parsePrice(quote.Ask)}),
			numberField("askSize", m.Symbol+" ask size", "short", []float64{parsePrice(quote.AskSize)}),
		)
		frame.Meta = &data.FrameMeta{Type: data.FrameTypeTimeSeriesWide}
		return singleFrame(frame)

	case "tvl":
		if m.Chain == "" || m.Pair == "" {
			return badRequest("choose a chain and a pair")
		}
		tvl, err := d.client.GetLastTVL(ctx, m.Chain, m.Pair)
		if err != nil {
			return errorResponse(err)
		}
		label := tvl.Chain + " " + tvl.Pair + " TVL"
		frame := data.NewFrame(m.Pair,
			data.NewField("time", nil, []time.Time{msToTime(tvl.Time)}),
			numberField("tvl", label, "currencyUSD", []float64{parsePrice(tvl.USD)}),
		)
		frame.Meta = &data.FrameMeta{Type: data.FrameTypeTimeSeriesWide}
		return singleFrame(frame)

	default:
		return badRequest("unsupported last value: " + kind)
	}
}
