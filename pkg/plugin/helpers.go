package plugin

import (
	"math"
	"strconv"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

// parsePrice turns one of the API's string-encoded prices into a float64. The
// API sends prices as strings to keep full precision; we accept the small loss
// that comes with float64 for charting. An unparseable value becomes NaN so a
// single bad tick shows as a gap rather than failing the whole query.
func parsePrice(s string) float64 {
	if s == "" {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return f
}

// msToTime converts the API's Unix-millisecond timestamps to a UTC time.
func msToTime(ms int64) time.Time {
	return time.UnixMilli(ms).UTC()
}

// parseAPIDate accepts the date and date-time shapes the fundamentals and
// calendar endpoints use.
func parseAPIDate(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// parseAPITimePtr is the nullable variant used for optional timestamp columns.
func parseAPITimePtr(s string) *time.Time {
	if t, ok := parseAPIDate(s); ok {
		return &t
	}
	return nil
}

// numberField builds a float64 field with a unit and a friendly display name.
func numberField(name, displayName, unit string, values []float64) *data.Field {
	field := data.NewField(name, nil, values)
	field.Config = &data.FieldConfig{Unit: unit, DisplayNameFromDS: displayName}
	return field
}

// priceUnitForVenue returns the Grafana unit to use for a price on a venue. FX
// rates are not dollar amounts, so they stay unitless.
func priceUnitForVenue(venue string) string {
	if venue == "forex" {
		return ""
	}
	return "currencyUSD"
}

// singleFrame wraps one frame in a DataResponse.
func singleFrame(frame *data.Frame) backend.DataResponse {
	return backend.DataResponse{Frames: data.Frames{frame}}
}

// badRequest is a small helper for the "you didn't fill in a required field"
// case. The frontend's filterQuery should prevent most of these, so it is a
// safety net rather than the primary validation.
func badRequest(message string) backend.DataResponse {
	return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, message)
}
