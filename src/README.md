# Sifting IO data source for Grafana

Bring [Sifting IO](https://sifting.io) market data into Grafana. This data source
queries the Sifting IO REST API and turns it into Grafana frames you can chart,
table, and alert on — across stocks, forex, crypto, DEX tokens, SEC
fundamentals, and the US economic calendar.

## What you can query

- **Historical bars (OHLCV)** — price history for a symbol, ready to drop onto a
  Candlestick or Time series panel. The backend picks a sensible bar interval for
  the dashboard time range and pages through long histories for you.
- **Last value** — the latest trade, top-of-book quote, or DEX pool TVL, for a
  Stat or Gauge panel.
- **Venue snapshot** — the latest tick for every symbol in a venue (or a subset)
  as a table.
- **Financials** — any reported XBRL concept (Revenues, Net income, Assets, …)
  plotted over time.
- **Financial ratios** — margins, returns, and leverage, charted from a
  company's filing history.
- **Economic calendar** — US macro releases as a table or as dashboard
  annotations.
- **Market status** — which markets are open right now.

## Requirements

- Grafana 11.6 or newer.
- A Sifting IO API key. Create one in your
  [Sifting IO dashboard](https://sifting.io) under API keys.

## Getting started

1. Add the data source: **Connections → Data sources → Add data source → Sifting IO**.
2. Paste your API key. The base URL defaults to `https://api.sifting.io`, so you
   normally don't need to touch it.
3. Click **Save & test**. The plugin makes a lightweight authenticated call to
   confirm the key works.
4. Add a panel, pick the **Sifting IO** data source, and choose a query type.

Your API key is stored in Grafana's encrypted secrets store and is only ever
used by the plugin's backend, so it never reaches the browser.

## Dashboard variables

Use a **Query** variable to populate dropdowns from the instrument catalog:

- `symbols(crypto)` — symbols in the crypto asset class
- `symbols(stocks, AAP)` — stock symbols matching the prefix "AAP"

Reference the variable in a query with `$symbol` (or `$symbols` for the
comma-separated snapshot list).

## Notes

- Live WebSocket streaming isn't part of this release. The **Last value** and
  **Venue snapshot** query types cover current-value needs by refreshing on the
  panel's interval.
- A single API key's entitlements apply to every panel using that data source.
  If you work across several subscription tiers, add one data source per key.
