package models

// QueryType enumerates the kinds of queries the editor can build. The frontend
// writes one of these into every query's `queryType` field and the backend
// dispatches on it.
type QueryType string

const (
	QueryTypeBars             QueryType = "bars"
	QueryTypeLast             QueryType = "last"
	QueryTypeSnapshot         QueryType = "snapshot"
	QueryTypeFinancials       QueryType = "financials"
	QueryTypeRatios           QueryType = "ratios"
	QueryTypeEconomicCalendar QueryType = "economicCalendar"
	QueryTypeMarketStatus     QueryType = "marketStatus"
)

// QueryModel is the union of every field the query editor can send. Each query
// type only fills in the handful of fields it cares about; the rest stay at
// their zero value. Keeping this as one flat struct mirrors how Grafana ships
// the query JSON and keeps the unmarshal step trivial.
type QueryModel struct {
	QueryType QueryType `json:"queryType"`

	// bars
	AssetClass string `json:"assetClass"`
	Symbol     string `json:"symbol"`
	Interval   string `json:"interval"`
	Limit      int    `json:"limit"`

	// last (trade / quote / tvl)
	LastKind string `json:"lastKind"`
	Venue    string `json:"venue"`
	Chain    string `json:"chain"`
	Pair     string `json:"pair"`

	// snapshot
	Symbols string `json:"symbols"`

	// financials / ratios
	Ticker   string   `json:"ticker"`
	Concept  string   `json:"concept"`
	Taxonomy string   `json:"taxonomy"`
	Ratios   []string `json:"ratios"`

	// economic calendar
	Country      string `json:"country"`
	Impact       string `json:"impact"`
	Agency       string `json:"agency"`
	EventID      string `json:"eventId"`
	CalendarMode string `json:"calendarMode"`

	// market status
	Region string `json:"region"`
}
