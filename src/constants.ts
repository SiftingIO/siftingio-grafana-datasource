import { ComboboxOption } from '@grafana/ui';

import { AssetClass, CalendarMode, Interval, LastKind, SiftingQueryType, Venue } from './types';

// Where the public data plane lives. The config editor lets users override it
// (mostly useful when pointing at a staging host during development).
export const DEFAULT_BASE_URL = 'https://api.sifting.io';

export const QUERY_TYPES: Array<ComboboxOption<SiftingQueryType>> = [
  { value: 'bars', label: 'Historical bars (OHLCV)', description: 'Candlestick / time-series price history' },
  { value: 'last', label: 'Last value', description: 'Latest trade, quote, or DEX pool TVL' },
  { value: 'snapshot', label: 'Venue snapshot', description: 'Latest tick for every symbol in a venue' },
  {
    value: 'financials',
    label: 'Financials (XBRL concept)',
    description: 'A reported concept over time, e.g. Revenues',
  },
  { value: 'ratios', label: 'Financial ratios', description: 'Margins, returns, and leverage over time' },
  { value: 'economicCalendar', label: 'Economic calendar', description: 'US macro releases as a table or annotations' },
  { value: 'marketStatus', label: 'Market status', description: 'Which markets are open right now' },
];

export const ASSET_CLASSES: Array<ComboboxOption<AssetClass>> = [
  { value: 'stocks', label: 'US stocks' },
  { value: 'forex', label: 'Forex' },
  { value: 'crypto', label: 'Crypto' },
  { value: 'dex', label: 'DEX' },
];

export const VENUES: Array<ComboboxOption<Venue>> = [
  { value: 'stocks', label: 'US stocks' },
  { value: 'crypto', label: 'Crypto' },
  { value: 'forex', label: 'Forex' },
  { value: 'commodities', label: 'Commodities' },
  { value: 'dex', label: 'DEX' },
];

export const INTERVALS: Array<ComboboxOption<Interval>> = [
  { value: 'auto', label: 'Auto' },
  { value: '1m', label: '1 minute' },
  { value: '5m', label: '5 minutes' },
  { value: '15m', label: '15 minutes' },
  { value: '30m', label: '30 minutes' },
  { value: '1h', label: '1 hour' },
];

export const LAST_KINDS: Array<ComboboxOption<LastKind>> = [
  { value: 'trade', label: 'Last trade' },
  { value: 'quote', label: 'Top-of-book quote' },
  { value: 'tvl', label: 'DEX pool TVL' },
];

export const CALENDAR_MODES: Array<ComboboxOption<CalendarMode>> = [
  { value: 'table', label: 'Table' },
  { value: 'annotations', label: 'Annotations' },
];

export const IMPACTS: Array<ComboboxOption<string>> = [
  { value: '', label: 'Any' },
  { value: 'low', label: 'Low' },
  { value: 'medium', label: 'Medium' },
  { value: 'high', label: 'High' },
];

// A shortlist of common XBRL concepts. The concept field allows custom values,
// so anything not listed here can still be typed in.
export const CONCEPTS: Array<ComboboxOption<string>> = [
  { value: 'Revenues', label: 'Revenues' },
  { value: 'NetIncomeLoss', label: 'Net income / loss' },
  { value: 'OperatingIncomeLoss', label: 'Operating income / loss' },
  { value: 'GrossProfit', label: 'Gross profit' },
  { value: 'Assets', label: 'Total assets' },
  { value: 'Liabilities', label: 'Total liabilities' },
  { value: 'StockholdersEquity', label: "Stockholders' equity" },
  { value: 'CashAndCashEquivalentsAtCarryingValue', label: 'Cash and equivalents' },
  { value: 'ResearchAndDevelopmentExpense', label: 'R&D expense' },
  { value: 'EarningsPerShareDiluted', label: 'Diluted EPS' },
];

// Ratio keys must match the ratioFields defined in the Go backend.
export const RATIO_OPTIONS: Array<ComboboxOption<string>> = [
  { value: 'gross_margin', label: 'Gross margin' },
  { value: 'operating_margin', label: 'Operating margin' },
  { value: 'net_margin', label: 'Net margin' },
  { value: 'return_on_equity', label: 'Return on equity' },
  { value: 'return_on_assets', label: 'Return on assets' },
  { value: 'debt_to_equity', label: 'Debt to equity' },
  { value: 'current_ratio', label: 'Current ratio' },
  { value: 'quick_ratio', label: 'Quick ratio' },
  { value: 'asset_turnover', label: 'Asset turnover' },
  { value: 'free_cash_flow', label: 'Free cash flow' },
  { value: 'fcf_margin', label: 'FCF margin' },
];
