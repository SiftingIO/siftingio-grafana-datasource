import { test, expect } from '@grafana/plugin-e2e';

test('renders the query editor', async ({ panelEditPage, readProvisionedDataSource }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);
  await expect(panelEditPage.getQueryEditorRow('A').getByText('Query type')).toBeVisible();
});

test('switching query type reveals its fields', async ({ panelEditPage, readProvisionedDataSource, page }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);

  // The default query type is "bars", so the asset class field should be there.
  await expect(panelEditPage.getQueryEditorRow('A').getByText('Asset class')).toBeVisible();
});
