package models

// These types mirror the JSON the Sifting IO data plane returns. They are
// intentionally a close match to the published OpenAPI schema so the mapping
// from API response to Grafana data frame stays obvious. Only the fields the
// plugin actually reads are modelled; anything else is ignored on decode.

// APIError is the shared error envelope every endpoint uses on a non-2xx
// response. `Earliest` only shows up on a 422 "data_unavailable" for the
// historical bars endpoints and tells the caller how far back coverage goes.
type APIError struct {
	Error      string  `json:"error"`
	Message    string  `json:"message"`
	RetryAfter float64 `json:"retry_after"`
	Earliest   string  `json:"earliest"`
}

// ListMeta is the pagination/freshness block attached to list responses.
type ListMeta struct {
	NextCursor string `json:"next_cursor"`
	AsOf       string `json:"as_of"`
	Total      int    `json:"total"`
}

// Bar is a single OHLCV candle. `T` is the bar open time in Unix epoch
// milliseconds.
type Bar struct {
	T int64   `json:"t"`
	O float64 `json:"o"`
	H float64 `json:"h"`
	L float64 `json:"l"`
	C float64 `json:"c"`
	V float64 `json:"v"`
}

// BarsMeta carries the cursor used to page through long histories.
type BarsMeta struct {
	AsOf       string `json:"as_of"`
	NextCursor string `json:"next_cursor"`
	Symbol     string `json:"symbol"`
	Interval   string `json:"interval"`
}

// BarsResponse is the envelope shared by every /v1/hist/.../bars endpoint.
type BarsResponse struct {
	Data []Bar    `json:"data"`
	Meta BarsMeta `json:"meta"`
}

// LastTrade is the latest print for a symbol. Prices come back as strings to
// keep full decimal precision on the wire.
type LastTrade struct {
	Symbol string `json:"s"`
	Price  string `json:"p"`
	Size   string `json:"P"`
	Time   int64  `json:"t"`
}

// LastQuote is the current top of book.
type LastQuote struct {
	Symbol  string `json:"s"`
	Bid     string `json:"b"`
	BidSize string `json:"B"`
	Ask     string `json:"a"`
	AskSize string `json:"A"`
	Time    int64  `json:"t"`
}

// LastTVL is the aggregated total value locked for a DEX pool.
type LastTVL struct {
	Chain string `json:"chain"`
	Pair  string `json:"pair"`
	USD   string `json:"usd"`
	R0    string `json:"r0"`
	R1    string `json:"r1"`
	N     int    `json:"n"`
	Time  int64  `json:"t"`
}

// SnapshotEntry is one symbol's latest tick inside a venue snapshot.
type SnapshotEntry struct {
	Symbol  string `json:"s"`
	Price   string `json:"p"`
	Size    string `json:"P"`
	Bid     string `json:"b"`
	BidSize string `json:"B"`
	Ask     string `json:"a"`
	AskSize string `json:"A"`
	Time    int64  `json:"t"`
}

// SnapshotResponse is the full-venue (or filtered) snapshot envelope.
type SnapshotResponse struct {
	Data []SnapshotEntry `json:"data"`
	Meta struct {
		AsOf  string `json:"as_of"`
		Venue string `json:"venue"`
		Count int    `json:"count"`
	} `json:"meta"`
}

// MetricValue is one observation of an XBRL financial concept.
type MetricValue struct {
	Value        float64 `json:"value"`
	Unit         string  `json:"unit"`
	PeriodStart  string  `json:"period_start"`
	PeriodEnd    string  `json:"period_end"`
	FiscalYear   int     `json:"fiscal_year"`
	FiscalPeriod string  `json:"fiscal_period"`
	Form         string  `json:"form"`
	Accession    string  `json:"accession"`
	FiledAt      string  `json:"filed_at"`
}

// FinancialConcept is the time series for a single concept (e.g. Revenues).
type FinancialConcept struct {
	Ticker   string        `json:"ticker"`
	CIK      string        `json:"cik"`
	Taxonomy string        `json:"taxonomy"`
	Concept  string        `json:"concept"`
	Label    string        `json:"label"`
	Series   []MetricValue `json:"series"`
}

// FinancialRatio is one period's worth of derived ratios. The numeric fields
// are pointers so a missing ratio stays null instead of charting as zero.
type FinancialRatio struct {
	FiscalYear      int      `json:"fiscal_year"`
	FiscalPeriod    string   `json:"fiscal_period"`
	PeriodEnd       string   `json:"period_end"`
	Form            string   `json:"form"`
	Accession       string   `json:"accession"`
	GrossMargin     *float64 `json:"gross_margin"`
	OperatingMargin *float64 `json:"operating_margin"`
	NetMargin       *float64 `json:"net_margin"`
	ReturnOnEquity  *float64 `json:"return_on_equity"`
	ReturnOnAssets  *float64 `json:"return_on_assets"`
	DebtToEquity    *float64 `json:"debt_to_equity"`
	CurrentRatio    *float64 `json:"current_ratio"`
	QuickRatio      *float64 `json:"quick_ratio"`
	AssetTurnover   *float64 `json:"asset_turnover"`
	FreeCashFlow    *float64 `json:"free_cash_flow"`
	FCFMargin       *float64 `json:"fcf_margin"`
}

// Ratios is the envelope returned by /v1/fnd/stocks/{ticker}/ratios.
type Ratios struct {
	Ticker  string           `json:"ticker"`
	CIK     string           `json:"cik"`
	Latest  *FinancialRatio  `json:"latest"`
	History []FinancialRatio `json:"history"`
}

// EconomicEvent is a single macro release. The actual/previous/consensus values
// can be null before an event is published, hence the pointers.
type EconomicEvent struct {
	EventID     string   `json:"event_id"`
	Name        string   `json:"name"`
	Country     string   `json:"country"`
	Currency    string   `json:"currency"`
	Agency      string   `json:"agency"`
	Impact      string   `json:"impact"`
	ScheduledAt string   `json:"scheduled_at"`
	Actual      *float64 `json:"actual"`
	Previous    *float64 `json:"previous"`
	Consensus   *float64 `json:"consensus"`
	ReleasedAt  *string  `json:"released_at"`
}

// EconomicCalendarResponse wraps the list of events for a window.
type EconomicCalendarResponse struct {
	Events []EconomicEvent `json:"events"`
	Count  int             `json:"count"`
}

// MarketStatus describes whether a market is currently trading.
type MarketStatus struct {
	Market    string `json:"market"`
	Type      string `json:"type"`
	IsOpen    bool   `json:"is_open"`
	State     string `json:"state"`
	Session   string `json:"session"`
	NextOpen  string `json:"next_open"`
	NextClose string `json:"next_close"`
	Timezone  string `json:"timezone"`
}

// MarketsStatusResponse is the all-markets status envelope.
type MarketsStatusResponse struct {
	Data []MarketStatus `json:"data"`
}

// SymbolRow is one entry in the instrument catalog. It powers the query
// editor's symbol picker and dashboard "symbols(...)" variables.
type SymbolRow struct {
	Slug       string `json:"slug"`
	AssetClass string `json:"asset_class"`
	Venue      string `json:"venue"`
	Symbol     string `json:"symbol"`
	Name       string `json:"name"`
	Status     string `json:"status"`
}

// SymbolsResponse is the catalog list envelope.
type SymbolsResponse struct {
	Data []SymbolRow `json:"data"`
	Meta ListMeta    `json:"meta"`
}
