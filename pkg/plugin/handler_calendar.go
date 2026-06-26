package plugin

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// handleEconomicCalendar serves macro releases for the dashboard time range.
// In "annotations" mode it shapes the data for the dashboard annotation editor
// (time / text / tags); otherwise it returns a plain table.
func (d *Datasource) handleEconomicCalendar(ctx context.Context, q backend.DataQuery, m models.QueryModel) backend.DataResponse {
	params := url.Values{}
	params.Set("from", formatBound(q.TimeRange.From))
	params.Set("to", formatBound(q.TimeRange.To))
	if m.Country != "" {
		params.Set("country", m.Country)
	}
	if m.Impact != "" {
		params.Set("impact", m.Impact)
	}
	if m.Agency != "" {
		params.Set("agency", m.Agency)
	}
	if m.EventID != "" {
		params.Set("event_id", m.EventID)
	}

	res, err := d.client.GetEconomicCalendar(ctx, params)
	if err != nil {
		return errorResponse(err)
	}

	if m.CalendarMode == "annotations" {
		return singleFrame(calendarAnnotationFrame(res.Events))
	}
	return singleFrame(calendarTableFrame(res.Events))
}

func calendarTableFrame(events []models.EconomicEvent) *data.Frame {
	n := len(events)
	scheduled := make([]*time.Time, n)
	name := make([]string, n)
	country := make([]string, n)
	currency := make([]string, n)
	agency := make([]string, n)
	impact := make([]string, n)
	actual := make([]*float64, n)
	previous := make([]*float64, n)
	consensus := make([]*float64, n)
	released := make([]*time.Time, n)

	for i, e := range events {
		scheduled[i] = parseAPITimePtr(e.ScheduledAt)
		name[i] = e.Name
		country[i] = e.Country
		currency[i] = e.Currency
		agency[i] = e.Agency
		impact[i] = e.Impact
		actual[i] = e.Actual
		previous[i] = e.Previous
		consensus[i] = e.Consensus
		if e.ReleasedAt != nil {
			released[i] = parseAPITimePtr(*e.ReleasedAt)
		}
	}

	frame := data.NewFrame("economic-calendar",
		data.NewField("scheduled_at", nil, scheduled),
		data.NewField("event", nil, name),
		data.NewField("country", nil, country),
		data.NewField("currency", nil, currency),
		data.NewField("agency", nil, agency),
		data.NewField("impact", nil, impact),
		data.NewField("actual", nil, actual),
		data.NewField("previous", nil, previous),
		data.NewField("consensus", nil, consensus),
		data.NewField("released_at", nil, released),
	)
	frame.Meta = &data.FrameMeta{
		Type:                   data.FrameTypeTable,
		PreferredVisualization: data.VisTypeTable,
	}
	return frame
}

func calendarAnnotationFrame(events []models.EconomicEvent) *data.Frame {
	var times []time.Time
	var text []string
	var tags []string

	for _, e := range events {
		t, ok := parseAPIDate(e.ScheduledAt)
		if !ok {
			continue
		}
		times = append(times, t)
		text = append(text, annotationText(e))
		tags = append(tags, strings.Join(nonEmpty(e.Country, e.Impact, e.Agency), ","))
	}

	return data.NewFrame("economic-calendar-annotations",
		data.NewField("time", nil, times),
		data.NewField("text", nil, text),
		data.NewField("tags", nil, tags),
	)
}

func annotationText(e models.EconomicEvent) string {
	parts := []string{e.Name}
	if e.Actual != nil {
		parts = append(parts, fmt.Sprintf("actual %g", *e.Actual))
	}
	if e.Consensus != nil {
		parts = append(parts, fmt.Sprintf("consensus %g", *e.Consensus))
	}
	if e.Previous != nil {
		parts = append(parts, fmt.Sprintf("previous %g", *e.Previous))
	}
	return strings.Join(parts, " · ")
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
