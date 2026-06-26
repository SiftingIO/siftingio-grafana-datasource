package plugin

import (
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func TestResolveInterval(t *testing.T) {
	query := func(span time.Duration, maxPoints int64) backend.DataQuery {
		to := time.Unix(1700000000, 0)
		return backend.DataQuery{
			TimeRange:     backend.TimeRange{From: to.Add(-span), To: to},
			MaxDataPoints: maxPoints,
		}
	}

	cases := []struct {
		name      string
		requested string
		span      time.Duration
		maxPoints int64
		want      string
	}{
		{"explicit choice is respected", "5m", time.Hour, 1000, "5m"},
		{"short range stays fine-grained", "auto", 2 * time.Hour, 1000, "1m"},
		{"month-long range coarsens to hourly", "auto", 30 * 24 * time.Hour, 1000, "1h"},
		{"empty behaves like auto", "", 2 * time.Hour, 1000, "1m"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveInterval(tc.requested, query(tc.span, tc.maxPoints)); got != tc.want {
				t.Errorf("resolveInterval = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClampBarsLimit(t *testing.T) {
	if got := clampBarsLimit(0, "stocks"); got != 1000 {
		t.Errorf("default limit = %d, want 1000", got)
	}
	if got := clampBarsLimit(9999, "stocks"); got != 2000 {
		t.Errorf("stocks cap = %d, want 2000", got)
	}
	if got := clampBarsLimit(9999, "crypto"); got != 5000 {
		t.Errorf("crypto cap = %d, want 5000", got)
	}
}
