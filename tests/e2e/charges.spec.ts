import { expect, test } from '@playwright/test';

import { signInWithInvite } from './helpers';

async function expectNoHorizontalOverflow(page: import('@playwright/test').Page) {
    const overflow = await page.evaluate(() => ({
        documentWidth: document.documentElement.scrollWidth,
        bodyWidth: document.body.scrollWidth,
        viewportWidth: document.documentElement.clientWidth,
    }));
    expect(overflow.documentWidth).toBeLessThanOrEqual(overflow.viewportWidth);
    expect(overflow.bodyWidth).toBeLessThanOrEqual(overflow.viewportWidth);
}

test.describe('Cobros en el detalle', () => {
    test.use({ viewport: { width: 390, height: 844 } });

    test('confirma lo pagado, muestra historial y deshace', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/agregar');

        const name = `Cobro ${Date.now().toString(36)}`;
        const today = await page.getByLabel(/Próxima fecha/).inputValue();
        await page.getByLabel(/Nombre/).fill(name);
        await page.locator('input[name="monto"]').fill('10.000');
        await page.getByLabel(/Moneda/).selectOption('ARS');
        await page.getByLabel(/Próxima fecha/).fill(today);
        await page.getByRole('button', { name: 'Guardar pago' }).click();
        await page.waitForURL('**/pagos');

        await page.getByRole('link', { name }).click();
        await page.waitForURL(/\/pagos\/\d+$/);
        await expect(page.getByRole('heading', { name, level: 1 })).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Por confirmar' })).toBeVisible();
        await expect(page.getByText('Vence hoy').first()).toBeVisible();
        await expectNoHorizontalOverflow(page);

        await page.getByRole('button', { name: 'Pagado' }).click();
        await expect(page.getByText('Cobro confirmado.')).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Historial' })).toBeVisible();
        await expect(page.getByText('Diferencia')).toBeVisible();
        await expectNoHorizontalOverflow(page);

        await page.getByRole('button', { name: 'Deshacer' }).click();
        await page.getByRole('button', { name: 'Sí, deshacer' }).click();
        await expect(page.getByText('Cobro vuelto a pendiente.')).toBeVisible();
        await expect(page.getByRole('button', { name: 'Pagado' })).toBeVisible();
    });
});
