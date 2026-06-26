import { CoreApp, DataSourceInstanceSettings, MetricFindValue, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';

import { DEFAULT_QUERY, SiftingDataSourceOptions, SiftingQuery } from './types';

export class DataSource extends DataSourceWithBackend<SiftingQuery, SiftingDataSourceOptions> {
  constructor(instanceSettings: DataSourceInstanceSettings<SiftingDataSourceOptions>) {
    super(instanceSettings);
  }

  getDefaultQuery(_: CoreApp): Partial<SiftingQuery> {
    return DEFAULT_QUERY;
  }

  // Interpolate dashboard variables into the user-supplied fields before the
  // query reaches the backend. Multi-value symbol lists are joined as CSV so
  // they map onto the snapshot endpoint's `symbols` parameter.
  applyTemplateVariables(query: SiftingQuery, scopedVars: ScopedVars): SiftingQuery {
    const templateSrv = getTemplateSrv();
    return {
      ...query,
      symbol: query.symbol ? templateSrv.replace(query.symbol, scopedVars) : query.symbol,
      symbols: query.symbols ? templateSrv.replace(query.symbols, scopedVars, 'csv') : query.symbols,
      ticker: query.ticker ? templateSrv.replace(query.ticker, scopedVars) : query.ticker,
      concept: query.concept ? templateSrv.replace(query.concept, scopedVars) : query.concept,
      country: query.country ? templateSrv.replace(query.country, scopedVars) : query.country,
    };
  }

  // Backs dashboard "Query" variables. Accepts either a bare prefix or a
  // "symbols(assetClass, prefix)" form, e.g. symbols(crypto) or symbols(stocks, AAP).
  async metricFindQuery(query: string, _options?: unknown): Promise<MetricFindValue[]> {
    const params: Record<string, string> = {};
    const trimmed = (query ?? '').trim();

    const match = trimmed.match(/^symbols\(([^)]*)\)$/i);
    if (match) {
      const args = match[1]
        .split(',')
        .map((part) => part.trim())
        .filter(Boolean);
      if (args[0]) {
        params.asset_class = args[0];
      }
      if (args[1]) {
        params.q = args[1];
      }
    } else if (trimmed) {
      params.q = trimmed;
    }

    const options = (await this.getResource('symbols', params)) as Array<{ value: string; label: string }>;
    return options.map((option) => ({ text: option.label, value: option.value }));
  }

  // Keep half-finished queries from firing a request. The query editor's
  // conditional fields mean an in-progress query is common.
  filterQuery(query: SiftingQuery): boolean {
    if (query.hide) {
      return false;
    }
    switch (query.queryType) {
      case 'bars':
        return Boolean(query.assetClass && query.symbol);
      case 'last':
        return query.lastKind === 'tvl' ? Boolean(query.chain && query.pair) : Boolean(query.venue && query.symbol);
      case 'snapshot':
        return Boolean(query.venue);
      case 'financials':
        return Boolean(query.ticker && query.concept);
      case 'ratios':
        return Boolean(query.ticker);
      default:
        return true;
    }
  }
}
