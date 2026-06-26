package plugin

import (
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// allowedIntervals are the bar sizes the API accepts, smallest first. The order
// matters: auto-selection walks from finest to coarsest.
var allowedIntervals = []struct {
	name     string
	duration time.Duration
}{
	{"1m", time.Minute},
	{"5m", 5 * time.Minute},
	{"15m", 15 * time.Minute},
	{"30m", 30 * time.Minute},
	{"1h", time.Hour},
}

// resolveInterval picks the bar interval for a query. An explicit choice is
// respected; "auto" (or empty) picks the finest interval that still keeps the
// number of bars under the panel's max data points. That keeps wide ranges from
// pulling millions of one-minute bars (and hammering the rate limit).
func resolveInterval(requested string, q backend.DataQuery) string {
	if requested != "" && requested != "auto" {
		return requested
	}

	span := q.TimeRange.To.Sub(q.TimeRange.From)
	budget := q.MaxDataPoints
	if budget <= 0 {
		budget = 1000
	}

	for _, iv := range allowedIntervals {
		if int64(span/iv.duration) <= budget {
			return iv.name
		}
	}
	return allowedIntervals[len(allowedIntervals)-1].name
}

// formatBound renders a time range bound the way the API expects it (RFC3339,
// UTC). The API also accepts plain dates, but RFC3339 is unambiguous.
func formatBound(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// clampBarsLimit keeps the page size within the per-asset-class maximum the API
// enforces (2000 for stocks/forex, 5000 for crypto/dex).
func clampBarsLimit(limit int, assetClass string) int {
	max := 2000
	if assetClass == "crypto" || assetClass == "dex" {
		max = 5000
	}
	if limit <= 0 {
		return 1000
	}
	if limit > max {
		return max
	}
	return limit
}
