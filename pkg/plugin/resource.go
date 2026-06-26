package plugin

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// selectOption is the {value, label} shape the frontend Select components want.
type selectOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// resourceRoutes wires up the small set of helper endpoints the query editor
// calls. They are reachable from the frontend via datasource.getResource(path).
func (d *Datasource) resourceRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/symbols", d.handleSymbolsResource)
	mux.HandleFunc("/market-status", d.handleMarketStatusResource)
	mux.HandleFunc("/asset-classes", staticOptions(assetClassOptions))
	mux.HandleFunc("/venues", staticOptions(venueOptions))
	mux.HandleFunc("/intervals", staticOptions(intervalOptions))
	mux.HandleFunc("/ratios", staticOptions(ratioOptions()))
	mux.HandleFunc("/concepts", staticOptions(conceptOptions))
	return mux
}

// handleSymbolsResource proxies the instrument catalog so the symbol picker can
// search it without exposing the API key to the browser.
func (d *Datasource) handleSymbolsResource(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query()
	q := url.Values{}
	for _, key := range []string{"q", "asset_class", "venue"} {
		if v := src.Get(key); v != "" {
			q.Set(key, v)
		}
	}
	limit := src.Get("limit")
	if limit == "" {
		limit = "50"
	}
	q.Set("limit", limit)

	res, err := d.client.GetSymbols(r.Context(), q)
	if err != nil {
		writeResourceError(w, err)
		return
	}

	options := make([]selectOption, 0, len(res.Data))
	for _, s := range res.Data {
		label := s.Symbol
		if s.Name != "" {
			label = s.Symbol + " — " + s.Name
		}
		options = append(options, selectOption{Value: s.Symbol, Label: label})
	}
	writeJSON(w, http.StatusOK, options)
}

// handleMarketStatusResource exposes the live market status to the editor (used
// for the region filter preview and dashboard variables).
func (d *Datasource) handleMarketStatusResource(w http.ResponseWriter, r *http.Request) {
	res, err := d.client.GetMarketsStatus(r.Context(), r.URL.Query().Get("region"))
	if err != nil {
		writeResourceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res.Data)
}

func staticOptions(options []selectOption) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, options)
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.DefaultLogger.Error("failed to encode resource response", "error", err)
	}
}

func writeResourceError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	message := err.Error()
	if ae, ok := err.(*apiError); ok {
		status = ae.status
		message = ae.message
	}
	writeJSON(w, status, map[string]string{"error": message})
}

// --- static picklists -------------------------------------------------------

// assetClassOptions are the asset classes that support historical bars.
var assetClassOptions = []selectOption{
	{Value: "stocks", Label: "US stocks"},
	{Value: "forex", Label: "Forex"},
	{Value: "crypto", Label: "Crypto"},
	{Value: "dex", Label: "DEX"},
}

// venueOptions are the venues the live endpoints accept.
var venueOptions = []selectOption{
	{Value: "stocks", Label: "US stocks"},
	{Value: "crypto", Label: "Crypto"},
	{Value: "forex", Label: "Forex"},
	{Value: "commodities", Label: "Commodities"},
	{Value: "dex", Label: "DEX"},
}

var intervalOptions = []selectOption{
	{Value: "auto", Label: "Auto"},
	{Value: "1m", Label: "1 minute"},
	{Value: "5m", Label: "5 minutes"},
	{Value: "15m", Label: "15 minutes"},
	{Value: "30m", Label: "30 minutes"},
	{Value: "1h", Label: "1 hour"},
}

// conceptOptions is a curated shortlist of common XBRL concepts. The editor
// also lets users type any other concept tag.
var conceptOptions = []selectOption{
	{Value: "Revenues", Label: "Revenues"},
	{Value: "NetIncomeLoss", Label: "Net income / loss"},
	{Value: "OperatingIncomeLoss", Label: "Operating income / loss"},
	{Value: "GrossProfit", Label: "Gross profit"},
	{Value: "Assets", Label: "Total assets"},
	{Value: "Liabilities", Label: "Total liabilities"},
	{Value: "StockholdersEquity", Label: "Stockholders' equity"},
	{Value: "CashAndCashEquivalentsAtCarryingValue", Label: "Cash and equivalents"},
	{Value: "ResearchAndDevelopmentExpense", Label: "R&D expense"},
	{Value: "EarningsPerShareDiluted", Label: "Diluted EPS"},
}

// ratioOptions is derived from the ratio fields the ratios handler knows how to
// chart, so the two never drift apart.
func ratioOptions() []selectOption {
	options := make([]selectOption, 0, len(ratioFields))
	for _, rf := range ratioFields {
		options = append(options, selectOption{Value: rf.key, Label: rf.label})
	}
	return options
}
