package plugin

import (
	"context"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// handleMarketStatus serves the open/closed state of every market as a table,
// with the next open and close times alongside.
func (d *Datasource) handleMarketStatus(ctx context.Context, m models.QueryModel) backend.DataResponse {
	res, err := d.client.GetMarketsStatus(ctx, m.Region)
	if err != nil {
		return errorResponse(err)
	}

	n := len(res.Data)
	market := make([]string, n)
	kind := make([]string, n)
	state := make([]string, n)
	isOpen := make([]bool, n)
	nextOpen := make([]*time.Time, n)
	nextClose := make([]*time.Time, n)
	timezone := make([]string, n)

	for i, s := range res.Data {
		market[i] = s.Market
		kind[i] = s.Type
		state[i] = s.State
		isOpen[i] = s.IsOpen
		nextOpen[i] = parseAPITimePtr(s.NextOpen)
		nextClose[i] = parseAPITimePtr(s.NextClose)
		timezone[i] = s.Timezone
	}

	frame := data.NewFrame("market-status",
		data.NewField("market", nil, market),
		data.NewField("type", nil, kind),
		data.NewField("state", nil, state),
		data.NewField("is_open", nil, isOpen),
		data.NewField("next_open", nil, nextOpen),
		data.NewField("next_close", nil, nextClose),
		data.NewField("timezone", nil, timezone),
	)
	frame.Meta = &data.FrameMeta{
		Type:                   data.FrameTypeTable,
		PreferredVisualization: data.VisTypeTable,
	}
	return singleFrame(frame)
}
