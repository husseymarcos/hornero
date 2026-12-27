import { readFile } from 'node:fs/promises';

import { expect, test } from '@playwright/test';

import { signInWithInvite } from './helpers';

test.describe('Ajustes a 390 px', () => {
    test.use({ viewport: { width: 390, height: 844 } });

    test('editar un porcentaje y crear una tarjeta', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/ajustes');
        await expect(page.getByRole('heading', { name: 'Ajustes', level: 1 })).toBeVisible();

        const iva = page.getByLabel('IVA');
        await iva.fill('21,5');
        await page.getByRole('button', { name: 'Guardar impuestos' }).click();
        await expect(page.getByText('Impuestos guardados.')).toBeVisible();

        await page.reload();
        await expect(page.getByLabel('IVA')).toHaveValue('21,5');

        await page.getByLabel('IVA').fill('101');
        await page.getByRole('button', { name: 'Guardar impuestos' }).click();
        await expect(page.getByText('Ingresá un porcentaje entre 0 y 100, con hasta dos decimales.')).toBeVisible();
        await expect(page.getByLabel('IVA')).toHaveAttribute('aria-invalid', 'true');

        await page.getByLabel('IVA').fill('21');
        await page.getByRole('button', { name: 'Guardar impuestos' }).click();
        await expect(page.getByText('Impuestos guardados.')).toBeVisible();

        const methods = page.locator('section[aria-labelledby="ajustes-medios"]');
        const cardName = `Visa ${Date.now().toString(36)}`;

        await methods.getByLabel('Apodo').fill('4111 1111 1111 1111');
        await methods.getByRole('button', { name: 'Agregar medio de pago' }).click();
        await expect(methods.getByText('El apodo no puede tener un número de tarjeta.')).toBeVisible();
        await expect(methods.getByRole('listitem').filter({ hasText: cardName })).toHaveCount(0);

        await methods.getByLabel('Apodo').fill(cardName);
        await methods.getByLabel('Tipo').selectOption('local');
        await methods.getByLabel('¿Cómo pagás el saldo en dólares?').selectOption('ars');
        await methods.getByLabel('Día de cierre').fill('25');
        await methods.getByLabel('Día de vencimiento').fill('5');
        await methods.getByRole('button', { name: 'Agregar medio de pago' }).click();

        await expect(page.getByText('Medio de pago agregado.')).toBeVisible();
        const item = methods.getByRole('listitem').filter({ hasText: cardName });
        await expect(item).toHaveCount(1);
        await expect(item).toContainText('Tarjeta local');
        await expect(item).toContainText('Saldo en dólares: en pesos');
        await expect(item).toContainText('Cierre día 25');
        await expect(item).toContainText('Vencimiento día 5');

        const overflow = await page.evaluate(() => ({
            documentWidth: document.documentElement.scrollWidth,
            viewportWidth: document.documentElement.clientWidth,
        }));
        expect(overflow.documentWidth).toBeLessThanOrEqual(overflow.viewportWidth);

        await page.getByRole('button', { name: `Archivar ${cardName}` }).click();
        await expect(page.getByText('Medio de pago archivado.')).toBeVisible();
        await expect(item).toContainText('Archivado');

        await page.goto('/agregar');
        await expect(page.getByRole('heading', { name: 'Agregar pago', level: 1 })).toBeVisible();
        await expect(page.getByLabel('Medio de pago').locator('option', { hasText: cardName })).toHaveCount(0);

        await page.goto('/ajustes');
        await expect(methods.getByRole('listitem').filter({ hasText: cardName })).toContainText('Archivado');
    });

    test('una percepción confirmada suma en el año y deshacer la saca', async ({ page }) => {
        await signInWithInvite(page);
        const name = `Percepción ${Date.now().toString(36)}`;
        await page.goto('/agregar');
        const today = await page.getByLabel(/Próxima fecha/).inputValue();
        await page.getByLabel(/Nombre/).fill(name);
        await page.locator('input[name="monto"]').fill('10.000');
        await page.getByLabel(/Moneda/).selectOption('ARS');
        await page.getByLabel(/Próxima fecha/).fill(today);
        await page.getByText('Más opciones').click();
        await page.getByLabel(/Tipo de impuesto/).selectOption('personalizado');
        await page.getByRole('button', { name: 'Guardar pago' }).click();
        await page.waitForURL('**/pagos');

        await page.getByRole('link', { name }).click();
        await page.waitForURL(/\/pagos\/\d+$/);
        await page.getByRole('button', { name: 'Pagado' }).click();
        await expect(page.getByText('Cobro confirmado.')).toBeVisible();

        await page.goto('/ajustes');
        const section = page.getByRole('region', { name: 'Percepciones de Ganancias' });
        await expect(section).toContainText('Posible devolución');
        await expect(section).toContainText('ARCA');
        await expect(section).toContainText(name);
        await expect(section).toContainText('$3.000,00');
        await expect(section).toContainText(today.slice(0, 4));

        await page.goto('/pagos');
        await page.getByRole('link', { name }).click();
        await page.getByRole('button', { name: 'Deshacer' }).click();
        await page.getByRole('button', { name: 'Sí, deshacer' }).click();
        await expect(page.getByText('Cobro vuelto a pendiente.')).toBeVisible();

        await page.goto('/ajustes');
        await expect(section).not.toContainText(name);
    });

    test('descarga mis datos como JSON desde Ajustes', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/ajustes');

        const downloadEvent = page.waitForEvent('download');
        await page.getByRole('link', { name: 'Descargar mis datos' }).click();
        const download = await downloadEvent;
        expect(download.suggestedFilename()).toMatch(/\.json$/);

        const path = await download.path();
        expect(path).not.toBeNull();
        const data = JSON.parse(await readFile(path!, 'utf8'));
        expect(data.format_version).toBe(1);
        expect(typeof data.exported_at).toBe('string');
        expect(Number.isInteger(data.settings.iva_bps)).toBe(true);
        expect(Number.isInteger(data.settings.iibb_bps)).toBe(true);
        expect(Number.isInteger(data.settings.ganancias_bps)).toBe(true);
        expect(Array.isArray(data.payment_methods)).toBe(true);
        expect(Array.isArray(data.payments)).toBe(true);
        expect(Array.isArray(data.charges)).toBe(true);
        expect(Array.isArray(data.rates)).toBe(true);
    });
});

test.describe('Avisos a 390 px', () => {
    test.use({ viewport: { width: 390, height: 844 } });

    test('muestra dispositivos y guarda días y hora', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/ajustes');

        const section = page.locator('section[aria-labelledby="ajustes-avisos"]');
        await expect(section.getByRole('heading', { name: 'Avisos', level: 2 })).toBeVisible();
        await expect(section.getByRole('button', { name: 'Activar avisos' })).toBeVisible();
        await expect(section.getByRole('button', { name: 'Enviar prueba' })).toBeVisible();
        await expect(section.getByText('Todavía no hay dispositivos con avisos.')).toBeVisible();

        await section.getByLabel('Días de anticipación').fill('5');
        await section.getByLabel('Hora').fill('08:30');
        await section.getByRole('button', { name: 'Guardar avisos' }).click();
        await expect(page.getByText('Avisos guardados.')).toBeVisible();

        await page.reload();
        await expect(section.getByLabel('Días de anticipación')).toHaveValue('5');
        await expect(section.getByLabel('Hora')).toHaveValue('08:30');

        const overflow = await page.evaluate(() => ({
            documentWidth: document.documentElement.scrollWidth,
            viewportWidth: document.documentElement.clientWidth,
        }));
        expect(overflow.documentWidth).toBeLessThanOrEqual(overflow.viewportWidth);

        await section.getByLabel('Días de anticipación').fill('3');
        await section.getByLabel('Hora').fill('09:00');
        await section.getByRole('button', { name: 'Guardar avisos' }).click();
        await expect(page.getByText('Avisos guardados.')).toBeVisible();
    });
});
