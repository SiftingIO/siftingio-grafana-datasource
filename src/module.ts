import { DataSourcePlugin } from '@grafana/data';

import { ConfigEditor } from './components/ConfigEditor';
import { QueryEditor } from './components/QueryEditor';
import { DataSource } from './datasource';
import { SiftingDataSourceOptions, SiftingQuery } from './types';

export const plugin = new DataSourcePlugin<DataSource, SiftingQuery, SiftingDataSourceOptions>(DataSource)
  .setConfigEditor(ConfigEditor)
  .setQueryEditor(QueryEditor);
