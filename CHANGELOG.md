# Changelog

## 1.0.0 (unreleased)

First release. The plugin connects Grafana to the Sifting IO data plane and
ships seven query types:

- **Historical bars (OHLCV)** for stocks, forex, crypto, and DEX tokens, mapped
  to a candlestick-ready time series with automatic interval selection and
  cursor pagination handled on the backend.
- **Last value** — latest trade, top-of-book quote, or DEX pool TVL — for stat
  and gauge panels.
- **Venue snapshot** as a table, covering a whole venue or a chosen subset.
- **Financials** — any reported XBRL concept (Revenues, Net income, …) plotted
  over time.
- **Financial ratios** — margins, returns, and leverage as a multi-series chart.
- **Economic calendar** — US macro releases as a table or as dashboard
  annotations.
- **Market status** — which markets are open right now.

Authentication is a single API key, kept in Grafana's encrypted store and used
only by the Go backend. The backend negotiates gzip, honours rate-limit
back-off, and turns API errors into messages that make sense inside a panel.

Live WebSocket streaming is not included in this release; the `last` and
`snapshot` query types cover current-value needs by polling on the dashboard
refresh interval.
