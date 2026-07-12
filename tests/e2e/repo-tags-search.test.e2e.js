// @ts-check
import {test, expect} from '@playwright/test';

test('Search repository tags', async ({page}) => {
  const response = await page.goto('/user2/repo1/tags');
  expect(response?.status()).toBe(200);

  const form = page.locator('.repository.tags form');
  const searchInput = form.getByPlaceholder('Search tags...');
  const tagLinks = page.locator('.tag-list-row-link');

  await expect(searchInput).toBeVisible();
  await searchInput.fill('delete');
  await form.getByRole('button', {name: 'Search'}).click();
  await expect(page).toHaveURL(/\?q=delete$/);
  await expect(tagLinks).toHaveText(['delete-tag']);

  await searchInput.fill('missing');
  await searchInput.press('Enter');
  await expect(page).toHaveURL(/\?q=missing$/);
  await expect(searchInput).toHaveValue('missing');
  await expect(tagLinks).toHaveCount(0);

  await searchInput.fill('v1');
  await searchInput.press('Enter');
  await expect(page).toHaveURL(/\?q=v1$/);
  await expect(tagLinks).toHaveText(['v1.0', 'v1.1']);
  expect(await page.locator('html').evaluate((html) => html.scrollWidth <= html.clientWidth)).toBe(true);
});
