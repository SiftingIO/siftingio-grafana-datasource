package plugin

import (
	"context"
	"net/url"
	"strconv"

	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// barsParams collects the query string for a historical-bars request.
type barsParams struct {
	Start    string
	End      string
	Interval string
	Limit    int
	Cursor   string
}

func (p barsParams) values() url.Values {
	q := url.Values{}
	if p.Start != "" {
		q.Set("start", p.Start)
	}
	if p.End != "" {
		q.Set("end", p.End)
	}
	if p.Interval != "" {
		q.Set("interval", p.Interval)
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	return q
}

// GetBars fetches one page of OHLCV bars for an asset class and symbol.
func (c *Client) GetBars(ctx context.Context, assetClass, symbol string, p barsParams) (*models.BarsResponse, error) {
	var out models.BarsResponse
	path := "/v1/hist" + pathSegments(assetClass, symbol) + "/bars"
	if err := c.doJSON(ctx, path, p.values(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLastTrade returns the most recent trade for a venue/symbol.
func (c *Client) GetLastTrade(ctx context.Context, venue, symbol string) (*models.LastTrade, error) {
	var out models.LastTrade
	if err := c.doJSON(ctx, "/v1/last/trade"+pathSegments(venue, symbol), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLastQuote returns the current top of book for a venue/symbol.
func (c *Client) GetLastQuote(ctx context.Context, venue, symbol string) (*models.LastQuote, error) {
	var out models.LastQuote
	if err := c.doJSON(ctx, "/v1/last/quote"+pathSegments(venue, symbol), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLastTVL returns the aggregated TVL for a DEX pool.
func (c *Client) GetLastTVL(ctx context.Context, chain, pair string) (*models.LastTVL, error) {
	var out models.LastTVL
	if err := c.doJSON(ctx, "/v1/last/tvl"+pathSegments(chain, pair), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSnapshot returns the latest tick for every symbol in a venue, or the
// comma-separated subset given in symbols.
func (c *Client) GetSnapshot(ctx context.Context, venue, symbols string) (*models.SnapshotResponse, error) {
	q := url.Values{}
	if symbols != "" {
		q.Set("symbols", symbols)
	}
	var out models.SnapshotResponse
	if err := c.doJSON(ctx, "/v1/snapshot"+pathSegments(venue), q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetFinancialConcept returns the full time series for one XBRL concept.
func (c *Client) GetFinancialConcept(ctx context.Context, ticker, concept, taxonomy string) (*models.FinancialConcept, error) {
	q := url.Values{}
	if taxonomy != "" {
		q.Set("taxonomy", taxonomy)
	}
	var out models.FinancialConcept
	path := "/v1/fnd/stocks" + pathSegments(ticker) + "/financials" + pathSegments(concept)
	if err := c.doJSON(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRatios returns the latest fundamental ratios plus their history.
func (c *Client) GetRatios(ctx context.Context, ticker string) (*models.Ratios, error) {
	var out models.Ratios
	if err := c.doJSON(ctx, "/v1/fnd/stocks"+pathSegments(ticker)+"/ratios", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetEconomicCalendar returns macro events for the given filters.
func (c *Client) GetEconomicCalendar(ctx context.Context, q url.Values) (*models.EconomicCalendarResponse, error) {
	var out models.EconomicCalendarResponse
	if err := c.doJSON(ctx, "/v1/fnd/economic-calendar", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMarketsStatus returns the open/closed state of every market.
func (c *Client) GetMarketsStatus(ctx context.Context, region string) (*models.MarketsStatusResponse, error) {
	q := url.Values{}
	if region != "" {
		q.Set("region", region)
	}
	var out models.MarketsStatusResponse
	if err := c.doJSON(ctx, "/v1/fnd/markets/status", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSymbols lists the instrument catalog. It backs both the query editor's
// symbol picker and the health check (called with limit=1).
func (c *Client) GetSymbols(ctx context.Context, q url.Values) (*models.SymbolsResponse, error) {
	var out models.SymbolsResponse
	if err := c.doJSON(ctx, "/v1/symbols", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
