import { DataSource } from './datasource';
import { SiftingQuery } from './types';

// applyTemplateVariables reaches for the template service, so stub it to a
// predictable replacer while leaving the rest of @grafana/runtime intact.
jest.mock('@grafana/runtime', () => ({
  ...jest.requireActual('@grafana/runtime'),
  getTemplateSrv: () => ({
    replace: (value: string) => (value === '$symbol' ? 'BTCUSD' : value),
  }),
}));

// Both methods only read their arguments, so we can exercise them off the
// prototype without standing up a real data source instance.
const filterQuery = (query: Partial<SiftingQuery>) =>
  DataSource.prototype.filterQuery.call({} as DataSource, query as SiftingQuery);

const applyTemplateVariables = (query: Partial<SiftingQuery>) =>
  DataSource.prototype.applyTemplateVariables.call({} as DataSource, query as SiftingQuery, {});

describe('filterQuery', () => {
  it('needs an asset class and symbol for bars', () => {
    expect(filterQuery({ queryType: 'bars' })).toBe(false);
    expect(filterQuery({ queryType: 'bars', assetClass: 'crypto', symbol: 'BTCUSD' })).toBe(true);
  });

  it('needs a chain and pair for a TVL last value', () => {
    expect(filterQuery({ queryType: 'last', lastKind: 'tvl' })).toBe(false);
    expect(filterQuery({ queryType: 'last', lastKind: 'tvl', chain: 'eth', pair: 'WETH-USDC' })).toBe(true);
  });

  it('skips hidden queries', () => {
    expect(filterQuery({ queryType: 'snapshot', venue: 'crypto', hide: true })).toBe(false);
  });

  it('lets market status through with no extra fields', () => {
    expect(filterQuery({ queryType: 'marketStatus' })).toBe(true);
  });
});

describe('applyTemplateVariables', () => {
  it('interpolates the symbol variable', () => {
    const result = applyTemplateVariables({ queryType: 'bars', assetClass: 'crypto', symbol: '$symbol' });
    expect(result.symbol).toBe('BTCUSD');
  });

  it('leaves a literal symbol untouched', () => {
    const result = applyTemplateVariables({ queryType: 'bars', assetClass: 'crypto', symbol: 'ETHUSD' });
    expect(result.symbol).toBe('ETHUSD');
  });
});
