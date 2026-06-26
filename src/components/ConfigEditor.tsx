import React, { ChangeEvent } from 'react';

import { DataSourcePluginOptionsEditorProps } from '@grafana/data';
import { InlineField, Input, SecretInput } from '@grafana/ui';

import { DEFAULT_BASE_URL } from '../constants';
import { SiftingDataSourceOptions, SiftingSecureJsonData } from '../types';

interface Props extends DataSourcePluginOptionsEditorProps<SiftingDataSourceOptions, SiftingSecureJsonData> {}

export function ConfigEditor(props: Props) {
  const { onOptionsChange, options } = props;
  const { jsonData, secureJsonFields, secureJsonData } = options;

  const onBaseUrlChange = (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({
      ...options,
      jsonData: {
        ...jsonData,
        baseUrl: event.target.value,
      },
    });
  };

  const onApiKeyChange = (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({
      ...options,
      secureJsonData: {
        ...options.secureJsonData,
        apiKey: event.target.value,
      },
    });
  };

  const onResetApiKey = () => {
    onOptionsChange({
      ...options,
      secureJsonFields: {
        ...options.secureJsonFields,
        apiKey: false,
      },
      secureJsonData: {
        ...options.secureJsonData,
        apiKey: '',
      },
    });
  };

  return (
    <>
      <InlineField
        label="API URL"
        labelWidth={14}
        interactive
        tooltip="Base URL of the Sifting IO API. Leave blank to use the public endpoint."
      >
        <Input
          id="config-editor-base-url"
          onChange={onBaseUrlChange}
          value={jsonData.baseUrl ?? ''}
          placeholder={DEFAULT_BASE_URL}
          width={40}
        />
      </InlineField>
      <InlineField
        label="API key"
        labelWidth={14}
        interactive
        tooltip="Create a key in your Sifting IO dashboard. It is stored encrypted and only used by the backend."
      >
        <SecretInput
          required
          id="config-editor-api-key"
          isConfigured={Boolean(secureJsonFields?.apiKey)}
          value={secureJsonData?.apiKey ?? ''}
          placeholder="Paste your API key"
          width={40}
          onReset={onResetApiKey}
          onChange={onApiKeyChange}
        />
      </InlineField>
    </>
  );
}
