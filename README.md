# Sifting IO data source for Grafana

A Grafana data source plugin for the [Sifting IO](https://sifting.io) market data
API. It lets you pull historical and live market data into a Grafana panel:
stocks, forex, crypto, DEX tokens, SEC fundamentals, and the US economic
calendar. Dashboards, template variables, and alerting all work as you'd expect.

There are two parts to it. A TypeScript frontend handles the config and query
editors; a Go backend does the actual API calls. Routing queries through the
backend instead of the browser keeps your API key on the server, avoids the
API's CORS restrictions, and gives one place to deal with gzip, pagination, and
rate-limit back-off.

## Query types

| Type | What it returns |
| --- | --- |
| Historical bars (OHLCV) | Candlestick-ready price history for stocks/forex/crypto/DEX |
| Last value | Latest trade, quote, or DEX pool TVL |
| Venue snapshot | Latest tick for every symbol in a venue, as a table |
| Financials | A reported XBRL concept (e.g. Revenues) over time |
| Financial ratios | Margins, returns, and leverage over time |
| Economic calendar | US macro releases as a table or annotations |
| Market status | Open/closed state of each market |

## Requirements

- Grafana **11.6+**
- Go **1.26+** and Node **22+** if you're building from source
- A Sifting IO API key (you can create one in your [dashboard](https://sifting.io))

## Configuration

Add the data source in Grafana, paste in your API key, and hit **Save & test**.
The base URL defaults to `https://api.sifting.io`. Your key goes into Grafana's
encrypted secret store and is only ever read by the backend.

## Development

Install the dependencies and build both halves of the plugin:

```bash
npm install            # frontend dependencies
npm run dev            # build the frontend and watch for changes
mage -v                # build the Go backend into dist/
```

To run a local Grafana with the plugin loaded (the provisioned data source picks
up the key from `SIFTING_API_KEY`):

```bash
SIFTING_API_KEY=your_key npm run server
```

Then open <http://localhost:3000>.

### Tests

```bash
go test ./pkg/...      # backend unit tests
npm run test:ci        # frontend unit tests
npm run e2e            # Playwright end-to-end tests (needs a running Grafana)
```

The "valid key" health check in the e2e suite is skipped unless
`SIFTING_API_KEY` is set, so you can run everything without credentials.

## Project layout

```text
src/                  TypeScript frontend
  components/         config + query editors, symbol picker
  datasource.ts       DataSourceWithBackend: interpolation, variables, filtering
  types.ts            query and settings types
pkg/
  plugin/             Go backend: client, handlers, resources, errors
  models/             settings and API response types
provisioning/         local-dev data source
tests/                Playwright end-to-end tests
```

## How it works

- **Auth** — one API key, sent as the `X-API-Key` header.
- **gzip** — a few endpoints need `Accept-Encoding: gzip`, so the backend always
  asks for it and decompresses the response itself.
- **Pagination** — historical bars come back one page at a time via the API's
  opaque cursor, up to a reasonable limit.
- **Errors** — when the API returns a failure (bad key, missing entitlement,
  rate limit, no data), the backend turns it into a message that actually makes
  sense in a panel.

Live WebSocket streaming didn't make this release. For now, **Last value** and
**Venue snapshot** cover current-value needs by polling.

## License

[MIT](./LICENSE)
