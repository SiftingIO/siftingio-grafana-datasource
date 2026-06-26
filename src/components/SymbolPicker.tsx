import React, { useMemo } from 'react';

import { Combobox, ComboboxOption } from '@grafana/ui';

import { DataSource } from '../datasource';
import { AssetClass, Venue } from '../types';

interface Props {
  datasource: DataSource;
  value?: string;
  assetClass?: AssetClass;
  venue?: Venue;
  width?: number;
  onChange: (symbol?: string) => void;
}

// debounce wraps an async loader so a fast typist doesn't fire a request per
// keystroke (and trip the API rate limit).
function debounce<T>(fn: (query: string) => Promise<T>, waitMs: number): (query: string) => Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  return (query: string) =>
    new Promise<T>((resolve, reject) => {
      if (timer) {
        clearTimeout(timer);
      }
      timer = setTimeout(() => {
        fn(query).then(resolve, reject);
      }, waitMs);
    });
}

// SymbolPicker is an async, type-ahead search over the instrument catalog. It
// allows custom values so dashboard variables (e.g. $symbol) work too.
export function SymbolPicker({ datasource, value, assetClass, venue, width, onChange }: Props) {
  const loadOptions = useMemo(
    () =>
      debounce(async (query: string): Promise<Array<ComboboxOption<string>>> => {
        const params: Record<string, string> = { limit: '50' };
        if (query) {
          params.q = query;
        }
        if (assetClass) {
          params.asset_class = assetClass;
        }
        if (venue) {
          params.venue = venue;
        }
        return (await datasource.getResource('symbols', params)) as Array<ComboboxOption<string>>;
      }, 300),
    [datasource, assetClass, venue]
  );

  return (
    <Combobox
      // Re-key on the filter so the option list refreshes when the asset class
      // or venue changes. Combobox calls loadOptions on open and on keypress.
      key={`${assetClass ?? ''}-${venue ?? ''}`}
      width={width}
      options={loadOptions}
      value={value ? { value, label: value } : null}
      placeholder="Search symbols"
      isClearable
      createCustomValue
      onChange={(selected) => onChange(selected?.value)}
    />
  );
}
