import { test, expect } from '@grafana/plugin-e2e';

const PLUGIN_ID = 'siftingio-marketdata-datasource';

test('renders the config editor', async ({ createDataSourceConfigPage, page }) => {
  await createDataSourceConfigPage({ type: PLUGIN_ID });
  await expect(page.getByPlaceholder('https://api.sifting.io')).toBeVisible();
  await expect(page.getByPlaceholder('Paste your API key')).toBeVisible();
});

test('"Save & test" fails without an API key', async ({ createDataSourceConfigPage }) => {
  const configPage = await createDataSourceConfigPage({ type: PLUGIN_ID });
  await expect(configPage.saveAndTest()).not.toBeOK();
});

test('"Save & test" succeeds with a valid key', async ({ createDataSourceConfigPage, page }) => {
  test.skip(!process.env.SIFTING_API_KEY, 'set SIFTING_API_KEY to run the live health check');

  const configPage = await createDataSourceConfigPage({ type: PLUGIN_ID });
  await page.getByPlaceholder('Paste your API key').fill(process.env.SIFTING_API_KEY!);
  await expect(configPage.saveAndTest()).toBeOK();
});
