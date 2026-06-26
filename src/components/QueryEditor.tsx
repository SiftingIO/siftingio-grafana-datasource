import React, { ChangeEvent } from 'react';

import { QueryEditorProps } from '@grafana/data';
import { Combobox, InlineField, InlineFieldRow, Input, MultiCombobox, Stack } from '@grafana/ui';

import {
  ASSET_CLASSES,
  CALENDAR_MODES,
  CONCEPTS,
  IMPACTS,
  INTERVALS,
  LAST_KINDS,
  QUERY_TYPES,
  RATIO_OPTIONS,
  VENUES,
} from '../constants';
import { DataSource } from '../datasource';
import { DEFAULT_QUERY, SiftingDataSourceOptions, SiftingQuery } from '../types';

import { SymbolPicker } from './SymbolPicker';

type Props = QueryEditorProps<DataSource, SiftingQuery, SiftingDataSourceOptions>;

const LABEL_WIDTH = 16;

interface SubEditorProps {
  query: SiftingQuery;
  datasource: DataSource;
  update: (patch: Partial<SiftingQuery>) => void;
  run: () => void;
}

export function QueryEditor({ query, onChange, onRunQuery, datasource }: Props) {
  const q: SiftingQuery = { ...DEFAULT_QUERY, ...query };

  const update = (patch: Partial<SiftingQuery>) => onChange({ ...q, ...patch });
  const run = () => onRunQuery();
  const updateAndRun = (patch: Partial<SiftingQuery>) => {
    onChange({ ...q, ...patch });
    onRunQuery();
  };

  const subProps: SubEditorProps = { query: q, datasource, update, run };

  return (
    <Stack direction="column" gap={1}>
      <InlineFieldRow>
        <InlineField label="Query type" labelWidth={LABEL_WIDTH}>
          <Combobox
            width={36}
            options={QUERY_TYPES}
            value={q.queryType}
            onChange={(option) => updateAndRun({ queryType: option.value })}
          />
        </InlineField>
      </InlineFieldRow>

      {q.queryType === 'bars' && <BarsEditor {...subProps} />}
      {q.queryType === 'last' && <LastEditor {...subProps} />}
      {q.queryType === 'snapshot' && <SnapshotEditor {...subProps} />}
      {q.queryType === 'financials' && <FinancialsEditor {...subProps} />}
      {q.queryType === 'ratios' && <RatiosEditor {...subProps} />}
      {q.queryType === 'economicCalendar' && <CalendarEditor {...subProps} />}
      {q.queryType === 'marketStatus' && <MarketStatusEditor {...subProps} />}
    </Stack>
  );
}

function BarsEditor({ query, datasource, update, run }: SubEditorProps) {
  const onLimitChange = (event: ChangeEvent<HTMLInputElement>) => {
    const parsed = parseInt(event.target.value, 10);
    update({ limit: Number.isNaN(parsed) ? undefined : parsed });
  };

  return (
    <InlineFieldRow>
      <InlineField label="Asset class" labelWidth={LABEL_WIDTH}>
        <Combobox
          width={20}
          options={ASSET_CLASSES}
          value={query.assetClass}
          onChange={(option) => {
            update({ assetClass: option.value });
            run();
          }}
        />
      </InlineField>
      <InlineField label="Symbol" labelWidth={LABEL_WIDTH} grow>
        <SymbolPicker
          datasource={datasource}
          assetClass={query.assetClass}
          value={query.symbol}
          width={30}
          onChange={(symbol) => {
            update({ symbol });
            run();
          }}
        />
      </InlineField>
      <InlineField label="Interval" labelWidth={12}>
        <Combobox
          width={16}
          options={INTERVALS}
          value={query.interval ?? 'auto'}
          onChange={(option) => {
            update({ interval: option.value });
            run();
          }}
        />
      </InlineField>
      <InlineField label="Limit" labelWidth={10} tooltip="Page size per request (optional)">
        <Input
          width={12}
          type="number"
          value={query.limit ?? ''}
          placeholder="auto"
          onChange={onLimitChange}
          onBlur={run}
        />
      </InlineField>
    </InlineFieldRow>
  );
}

function LastEditor({ query, datasource, update, run }: SubEditorProps) {
  const isTVL = query.lastKind === 'tvl';

  return (
    <InlineFieldRow>
      <InlineField label="Kind" labelWidth={LABEL_WIDTH}>
        <Combobox
          width={20}
          options={LAST_KINDS}
          value={query.lastKind ?? 'trade'}
          onChange={(option) => {
            update({ lastKind: option.value });
            run();
          }}
        />
      </InlineField>

      {isTVL ? (
        <>
          <InlineField label="Chain" labelWidth={12}>
            <Input
              width={16}
              value={query.chain ?? ''}
              placeholder="eth"
              onChange={(e: ChangeEvent<HTMLInputElement>) => update({ chain: e.target.value })}
              onBlur={run}
            />
          </InlineField>
          <InlineField label="Pair" labelWidth={12}>
            <Input
              width={20}
              value={query.pair ?? ''}
              placeholder="WETH-USDC"
              onChange={(e: ChangeEvent<HTMLInputElement>) => update({ pair: e.target.value })}
              onBlur={run}
            />
          </InlineField>
        </>
      ) : (
        <>
          <InlineField label="Venue" labelWidth={12}>
            <Combobox
              width={18}
              options={VENUES}
              value={query.venue}
              onChange={(option) => {
                update({ venue: option.value });
                run();
              }}
            />
          </InlineField>
          <InlineField label="Symbol" labelWidth={12} grow>
            <SymbolPicker
              datasource={datasource}
              venue={query.venue}
              value={query.symbol}
              width={28}
              onChange={(symbol) => {
                update({ symbol });
                run();
              }}
            />
          </InlineField>
        </>
      )}
    </InlineFieldRow>
  );
}

function SnapshotEditor({ query, update, run }: SubEditorProps) {
  return (
    <InlineFieldRow>
      <InlineField label="Venue" labelWidth={LABEL_WIDTH}>
        <Combobox
          width={20}
          options={VENUES}
          value={query.venue}
          onChange={(option) => {
            update({ venue: option.value });
            run();
          }}
        />
      </InlineField>
      <InlineField
        label="Symbols"
        labelWidth={12}
        grow
        tooltip="Comma-separated list, or leave blank for the whole venue"
      >
        <Input
          value={query.symbols ?? ''}
          placeholder="BTCUSD, ETHUSD"
          onChange={(e: ChangeEvent<HTMLInputElement>) => update({ symbols: e.target.value })}
          onBlur={run}
        />
      </InlineField>
    </InlineFieldRow>
  );
}

function FinancialsEditor({ query, update, run }: SubEditorProps) {
  return (
    <InlineFieldRow>
      <InlineField label="Ticker" labelWidth={LABEL_WIDTH}>
        <Input
          width={16}
          value={query.ticker ?? ''}
          placeholder="AAPL"
          onChange={(e: ChangeEvent<HTMLInputElement>) => update({ ticker: e.target.value })}
          onBlur={run}
        />
      </InlineField>
      <InlineField label="Concept" labelWidth={12} grow>
        <Combobox
          width={36}
          options={CONCEPTS}
          value={query.concept}
          createCustomValue
          placeholder="Revenues"
          onChange={(option) => {
            update({ concept: option.value });
            run();
          }}
        />
      </InlineField>
      <InlineField label="Taxonomy" labelWidth={12}>
        <Input
          width={16}
          value={query.taxonomy ?? ''}
          placeholder="us-gaap"
          onChange={(e: ChangeEvent<HTMLInputElement>) => update({ taxonomy: e.target.value })}
          onBlur={run}
        />
      </InlineField>
    </InlineFieldRow>
  );
}

function RatiosEditor({ query, update, run }: SubEditorProps) {
  return (
    <InlineFieldRow>
      <InlineField label="Ticker" labelWidth={LABEL_WIDTH}>
        <Input
          width={16}
          value={query.ticker ?? ''}
          placeholder="AAPL"
          onChange={(e: ChangeEvent<HTMLInputElement>) => update({ ticker: e.target.value })}
          onBlur={run}
        />
      </InlineField>
      <InlineField label="Ratios" labelWidth={12} grow tooltip="Leave empty for a sensible default set">
        <MultiCombobox
          width={48}
          options={RATIO_OPTIONS}
          value={query.ratios ?? []}
          onChange={(options) => {
            update({ ratios: options.map((o) => o.value) });
            run();
          }}
        />
      </InlineField>
    </InlineFieldRow>
  );
}

function CalendarEditor({ query, update, run }: SubEditorProps) {
  return (
    <InlineFieldRow>
      <InlineField label="Country" labelWidth={LABEL_WIDTH}>
        <Input
          width={12}
          value={query.country ?? ''}
          placeholder="US"
          onChange={(e: ChangeEvent<HTMLInputElement>) => update({ country: e.target.value })}
          onBlur={run}
        />
      </InlineField>
      <InlineField label="Impact" labelWidth={12}>
        <Combobox
          width={16}
          options={IMPACTS}
          value={query.impact ?? ''}
          onChange={(option) => {
            update({ impact: option.value });
            run();
          }}
        />
      </InlineField>
      <InlineField label="Agency" labelWidth={12}>
        <Input
          width={14}
          value={query.agency ?? ''}
          placeholder="BLS"
          onChange={(e: ChangeEvent<HTMLInputElement>) => update({ agency: e.target.value })}
          onBlur={run}
        />
      </InlineField>
      <InlineField label="Display" labelWidth={12}>
        <Combobox
          width={18}
          options={CALENDAR_MODES}
          value={query.calendarMode ?? 'table'}
          onChange={(option) => {
            update({ calendarMode: option.value });
            run();
          }}
        />
      </InlineField>
    </InlineFieldRow>
  );
}

function MarketStatusEditor({ query, update, run }: SubEditorProps) {
  return (
    <InlineFieldRow>
      <InlineField label="Region" labelWidth={LABEL_WIDTH} tooltip="Optional region filter">
        <Input
          width={20}
          value={query.region ?? ''}
          placeholder="north_america"
          onChange={(e: ChangeEvent<HTMLInputElement>) => update({ region: e.target.value })}
          onBlur={run}
        />
      </InlineField>
    </InlineFieldRow>
  );
}
