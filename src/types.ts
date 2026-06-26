import { DataSourceJsonData } from '@grafana/data';
import { DataQuery } from '@grafana/schema';

export type SiftingQueryType =
  | 'bars'
  | 'last'
  | 'snapshot'
  | 'financials'
  | 'ratios'
  | 'economicCalendar'
  | 'marketStatus';

export type AssetClass = 'stocks' | 'forex' | 'crypto' | 'dex';
export type Venue = 'stocks' | 'crypto' | 'forex' | 'commodities' | 'dex';
export type Interval = 'auto' | '1m' | '5m' | '15m' | '30m' | '1h';
export type LastKind = 'trade' | 'quote' | 'tvl';
export type CalendarMode = 'table' | 'annotations';

// SiftingQuery is the union of everything the query editor can produce. A given
// query type only uses the handful of fields relevant to it; the rest stay
// undefined. This mirrors the flat shape the backend unmarshals.
export interface SiftingQuery extends DataQuery {
  queryType: SiftingQueryType;

  // bars
  assetClass?: AssetClass;
  symbol?: string;
  interval?: Interval;
  limit?: number;

  // last (trade / quote / tvl)
  lastKind?: LastKind;
  venue?: Venue;
  chain?: string;
  pair?: string;

  // snapshot
  symbols?: string;

  // financials / ratios
  ticker?: string;
  concept?: string;
  taxonomy?: string;
  ratios?: string[];

  // economic calendar
  country?: string;
  impact?: string;
  agency?: string;
  eventId?: string;
  calendarMode?: CalendarMode;

  // market status
  region?: string;
}

export const DEFAULT_QUERY: Partial<SiftingQuery> = {
  queryType: 'bars',
  assetClass: 'stocks',
  interval: 'auto',
};

// Non-secret settings saved per data source instance.
export interface SiftingDataSourceOptions extends DataSourceJsonData {
  baseUrl?: string;
}

// Held encrypted by Grafana and only ever sent to the backend.
export interface SiftingSecureJsonData {
  apiKey?: string;
}
