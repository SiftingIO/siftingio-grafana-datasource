package plugin

import (
	"context"
	"sort"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// ratioField describes one selectable ratio: how to pull it out of a period's
// record, what to call it, and how to format it. Margins and returns come back
// as fractions (0.42 = 42%), so they use percentunit; leverage/turnover ratios
// are plain multiples.
type ratioField struct {
	key     string
	label   string
	unit    string
	extract func(models.FinancialRatio) *float64
}

var ratioFields = []ratioField{
	{"gross_margin", "Gross margin", "percentunit", func(r models.FinancialRatio) *float64 { return r.GrossMargin }},
	{"operating_margin", "Operating margin", "percentunit", func(r models.FinancialRatio) *float64 { return r.OperatingMargin }},
	{"net_margin", "Net margin", "percentunit", func(r models.FinancialRatio) *float64 { return r.NetMargin }},
	{"return_on_equity", "Return on equity", "percentunit", func(r models.FinancialRatio) *float64 { return r.ReturnOnEquity }},
	{"return_on_assets", "Return on assets", "percentunit", func(r models.FinancialRatio) *float64 { return r.ReturnOnAssets }},
	{"debt_to_equity", "Debt to equity", "none", func(r models.FinancialRatio) *float64 { return r.DebtToEquity }},
	{"current_ratio", "Current ratio", "none", func(r models.FinancialRatio) *float64 { return r.CurrentRatio }},
	{"quick_ratio", "Quick ratio", "none", func(r models.FinancialRatio) *float64 { return r.QuickRatio }},
	{"asset_turnover", "Asset turnover", "none", func(r models.FinancialRatio) *float64 { return r.AssetTurnover }},
	{"free_cash_flow", "Free cash flow", "currencyUSD", func(r models.FinancialRatio) *float64 { return r.FreeCashFlow }},
	{"fcf_margin", "FCF margin", "percentunit", func(r models.FinancialRatio) *float64 { return r.FCFMargin }},
}

// defaultRatios is what we chart when the user hasn't picked anything specific.
var defaultRatios = []string{"gross_margin", "net_margin", "return_on_equity"}

// handleRatios serves the history of a company's fundamental ratios as a wide
// time-series frame, one field per selected ratio.
func (d *Datasource) handleRatios(ctx context.Context, m models.QueryModel) backend.DataResponse {
	if m.Ticker == "" {
		return badRequest("enter a ticker")
	}

	res, err := d.client.GetRatios(ctx, m.Ticker)
	if err != nil {
		return errorResponse(err)
	}

	selected := m.Ratios
	if len(selected) == 0 {
		selected = defaultRatios
	}
	wanted := make(map[string]bool, len(selected))
	for _, key := range selected {
		wanted[key] = true
	}

	history := append([]models.FinancialRatio(nil), res.History...)
	sort.Slice(history, func(i, j int) bool {
		return history[i].PeriodEnd < history[j].PeriodEnd
	})

	times := make([]time.Time, 0, len(history))
	rows := make([]models.FinancialRatio, 0, len(history))
	for _, r := range history {
		t, ok := parseAPIDate(r.PeriodEnd)
		if !ok {
			continue
		}
		times = append(times, t)
		rows = append(rows, r)
	}

	fields := []*data.Field{data.NewField("time", nil, times)}
	for _, rf := range ratioFields {
		if !wanted[rf.key] {
			continue
		}
		values := make([]*float64, len(rows))
		for i, r := range rows {
			values[i] = rf.extract(r)
		}
		field := data.NewField(rf.key, nil, values)
		field.Config = &data.FieldConfig{Unit: rf.unit, DisplayNameFromDS: res.Ticker + " " + rf.label}
		fields = append(fields, field)
	}

	frame := data.NewFrame("ratios", fields...)
	frame.Meta = &data.FrameMeta{Type: data.FrameTypeTimeSeriesWide}
	return singleFrame(frame)
}
