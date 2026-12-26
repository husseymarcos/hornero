import { expect, test } from '@playwright/test';

test('muestra la página inicial con el nombre', async ({ page }) => {
    await page.goto('/');

    await expect(page.locator('html')).toHaveAttribute('lang', 'es-AR');
    await expect(page).toHaveTitle('Hornero');
    await expect(page.getByRole('heading', { name: 'Hornero' })).toBeVisible();
});
