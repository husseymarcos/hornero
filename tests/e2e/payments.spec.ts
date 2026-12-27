import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';

import { signInWithInvite } from './helpers';

function dateAfter(days: number) {
    const date = new Date();
    date.setDate(date.getDate() + days);
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
}

async function expectNoHorizontalOverflow(page: Page) {
    const overflow = await page.evaluate(() => ({
        documentWidth: document.documentElement.scrollWidth,
        bodyWidth: document.body.scrollWidth,
        viewportWidth: document.documentElement.clientWidth,
    }));
    expect(overflow.documentWidth).toBeLessThanOrEqual(overflow.viewportWidth);
    expect(overflow.bodyWidth).toBeLessThanOrEqual(overflow.viewportWidth);
}

test.describe('Pagos a 390 px', () => {
    test.use({ viewport: { width: 390, height: 844 } });

    test('crear, editar, pausar, reanudar y terminar un pago', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/ajustes');
        await page.getByRole('link', { name: 'Ver pagos' }).click();
        await page.waitForURL('**/pagos');
        await expect(page.getByRole('heading', { name: 'Pagos', level: 1 })).toBeVisible();

        await page.getByRole('link', { name: 'Agregar pago' }).first().click();
        await page.waitForURL('**/agregar');
        await expect(page.getByRole('heading', { name: 'Agregar pago', level: 1 })).toBeVisible();

        const suffix = Date.now().toString(36);
        const name = `Alquiler ${suffix}`;
        await page.getByLabel(/Nombre/).fill(name);
        await page.locator('input[name="monto"]').fill('600.000');
        await page.getByLabel(/Moneda/).selectOption('ARS');
        await page.getByLabel(/Próxima fecha/).fill(dateAfter(10));
        await expect(page.getByText('$600.000,00')).toBeVisible({ timeout: 10_000 });
        await page.getByRole('button', { name: 'Guardar pago' }).click();

        await page.waitForURL('**/pagos');
        await expect(page.getByText('Pago agregado.')).toBeVisible();
        const item = page.getByRole('listitem').filter({ hasText: name });
        await expect(item).toBeVisible();
        await expect(item).toContainText('Activo');
        await expectNoHorizontalOverflow(page);

        await item.getByRole('link', { name: 'Editar' }).click();
        await page.waitForURL('**/pagos/*/editar');
        await expect(page.getByRole('heading', { name: 'Editar pago', level: 1 })).toBeVisible();
        await expect(page.getByLabel(/Nombre/)).toHaveValue(name);
        await expect(page.locator('input[name="monto"]')).toHaveValue('600.000');
        await expect(page.getByText('$600.000,00')).toBeVisible();

        const editedName = `${name} editado`;
        await page.getByLabel(/Nombre/).fill(editedName);
        await page.locator('input[name="monto"]').fill('650.000');
        await page.getByRole('button', { name: 'Guardar pago' }).click();
        await page.waitForURL('**/pagos');
        await expect(page.getByText('Pago actualizado.')).toBeVisible();

        const editedItem = page.getByRole('listitem').filter({ hasText: editedName });
        await expect(editedItem).toBeVisible();
        await expect(editedItem).toContainText('$650.000,00');

        await page.getByRole('button', { name: `Pausar ${editedName}` }).click();
        await expect(page.getByText('Pago pausado.')).toBeVisible();
        const pausedItem = page.getByRole('listitem').filter({ hasText: editedName });
        await expect(pausedItem).toContainText('Pausado');
        await expect(page.getByRole('button', { name: `Reanudar ${editedName}` })).toBeVisible();

        await page.getByRole('button', { name: `Reanudar ${editedName}` }).click();
        await expect(page.getByText('Pago reanudado.')).toBeVisible();
        const resumedItem = page.getByRole('listitem').filter({ hasText: editedName });
        await expect(resumedItem).toContainText('Activo');
        await expect(page.getByRole('button', { name: `Pausar ${editedName}` })).toBeVisible();

        await page.getByRole('button', { name: `Terminar ${editedName}` }).click();
        await expect(page.getByText('Pago terminado.')).toBeVisible();
        const endedItem = page.getByRole('listitem').filter({ hasText: editedName });
        await expect(endedItem).toContainText('Terminado');
        await expect(page.getByRole('button', { name: `Pausar ${editedName}` })).toHaveCount(0);
        await expectNoHorizontalOverflow(page);
    });

    test('la vista previa muestra Sin cotización y el pago se puede guardar igual', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/agregar');

        const name = `Servicio USD ${Date.now().toString(36)}`;
        await page.getByLabel(/Nombre/).fill(name);
        await page.locator('input[name="monto"]').fill('10');
        await page.getByLabel(/Moneda/).selectOption('USD');
        await expect(page.getByText('Sin cotización')).toBeVisible({ timeout: 10_000 });
        await expect(page.getByText('$0')).toHaveCount(0);

        await page.locator('summary', { hasText: 'Más opciones' }).click();
        await expect(page.getByLabel('Tipo de impuesto')).toHaveValue('exterior');
        await expect(page.getByText('Acepta tarjeta global')).toBeVisible();
        await expect(page.getByText('Cobra IVA con tarjeta global')).toBeVisible();

        await page.getByLabel(/Próxima fecha/).fill(dateAfter(5));
        await page.getByRole('button', { name: 'Guardar pago' }).click();

        await page.waitForURL('**/pagos');
        await expect(page.getByText('Pago agregado.')).toBeVisible();
        await expect(page.getByRole('listitem').filter({ hasText: name })).toBeVisible();
        await expectNoHorizontalOverflow(page);
    });

    test('ante un error el formulario conserva todo lo escrito', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/agregar');

        const nextDate = dateAfter(12);
        await page.getByLabel(/Nombre/).fill('Conserva datos');
        await page.locator('input[name="monto"]').fill('abc');
        await page.getByLabel(/Moneda/).selectOption('USD');
        await page.getByLabel(/Próxima fecha/).fill(nextDate);
        await page.locator('summary', { hasText: 'Más opciones' }).click();
        await page.getByLabel('Frecuencia').selectOption('12');
        await page.getByLabel('Tipo de impuesto').selectOption('personalizado');
        await page.getByLabel('Monto variable').check();
        await page.getByLabel('Fin de prueba').fill(dateAfter(7));
        await page.getByLabel('Fecha de fin').fill(dateAfter(200));
        await page.getByLabel('Dividido entre N').fill('3');
        await page.getByLabel('Cuántas partes son propias').fill('2');
        await page.getByRole('button', { name: 'Guardar pago' }).click();

        await expect(page.getByText(/Ingresá un monto válido/)).toBeVisible();
        await expect(page.getByLabel(/Nombre/)).toHaveValue('Conserva datos');
        await expect(page.locator('input[name="monto"]')).toHaveValue('abc');
        await expect(page.getByLabel(/Moneda/)).toHaveValue('USD');
        await expect(page.getByLabel(/Próxima fecha/)).toHaveValue(nextDate);
        await expect(page.getByLabel('Frecuencia')).toHaveValue('12');
        await expect(page.getByLabel('Tipo de impuesto')).toHaveValue('personalizado');
        await expect(page.getByLabel('Monto variable')).toBeChecked();
        await expect(page.getByLabel('Fin de prueba')).toHaveValue(dateAfter(7));
        await expect(page.getByLabel('Fecha de fin')).toHaveValue(dateAfter(200));
        await expect(page.getByLabel('Dividido entre N')).toHaveValue('3');
        await expect(page.getByLabel('Cuántas partes son propias')).toHaveValue('2');
        await expectNoHorizontalOverflow(page);
    });

    test('un nombre de 80 caracteres y un monto de $999.999.999 no rompen la pantalla', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/agregar');

        const name = `Pago ${Date.now().toString(36)} `.padEnd(80, 'x').slice(0, 80);
        expect(name).toHaveLength(80);
        await page.getByLabel(/Nombre/).fill(name);
        await page.locator('input[name="monto"]').fill('999.999.999');
        await page.getByLabel(/Moneda/).selectOption('ARS');
        await page.getByLabel(/Próxima fecha/).fill(dateAfter(15));
        await expect(page.getByText('$999.999.999,00')).toBeVisible({ timeout: 10_000 });
        await expectNoHorizontalOverflow(page);

        await page.getByRole('button', { name: 'Guardar pago' }).click();
        await page.waitForURL('**/pagos');
        await expect(page.getByText('Pago agregado.')).toBeVisible();
        const item = page.getByRole('listitem').filter({ hasText: name });
        await expect(item).toBeVisible();
        await expect(item).toContainText('$999.999.999,00');
        await expectNoHorizontalOverflow(page);

        await item.getByRole('link', { name: 'Editar' }).click();
        await page.waitForURL('**/pagos/*/editar');
        await expect(page.getByLabel(/Nombre/)).toHaveValue(name);
        await expect(page.locator('input[name="monto"]')).toHaveValue('999.999.999');
        await expectNoHorizontalOverflow(page);
    });
});
