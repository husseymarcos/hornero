import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';

import { signInWithInvite } from './helpers';

function addDays(day: string, n: number) {
    const date = new Date(`${day}T00:00:00Z`);
    date.setUTCDate(date.getUTCDate() + n);
    return date.toISOString().slice(0, 10);
}

function addMonths(month: string, n: number) {
    const [year, monthNumber] = month.split('-').map(Number);
    const date = new Date(Date.UTC(year, monthNumber - 1 + n, 1));
    return `${date.getUTCFullYear()}-${String(date.getUTCMonth() + 1).padStart(2, '0')}`;
}

function daysInMonth(month: string) {
    const [year, monthNumber] = month.split('-').map(Number);
    return new Date(Date.UTC(year, monthNumber, 0)).getUTCDate();
}

async function createPayment(page: Page, name: string, date: string, amount = '600.000') {
    await page.goto('/agregar');
    await page.getByLabel(/Nombre/).fill(name);
    await page.locator('input[name="monto"]').fill(amount);
    await page.getByLabel(/Moneda/).selectOption('ARS');
    await page.getByLabel(/Próxima fecha/).fill(date);
    await page.getByRole('button', { name: 'Guardar pago' }).click();
    await page.waitForURL('**/pagos');
    await expect(page.getByText('Pago agregado.')).toBeVisible();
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

test.describe('Inicio a 390 px', () => {
    test.use({ viewport: { width: 390, height: 844 } });

    test('muestra qué viene, cuánto falta y deja recorrer el calendario', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/agregar');
        const today = await page.getByLabel(/Próxima fecha/).inputValue();
        const month = today.slice(0, 7);
        const suffix = Date.now().toString(36);
        const name = `Alquiler ${suffix}`;
        await page.getByLabel(/Nombre/).fill(name);
        await page.locator('input[name="monto"]').fill('600.000');
        await page.getByLabel(/Moneda/).selectOption('ARS');
        await page.getByLabel(/Próxima fecha/).fill(today);
        await page.getByRole('button', { name: 'Guardar pago' }).click();
        await page.waitForURL('**/pagos');

        await page.goto('/');
        await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();
        await expectNoHorizontalOverflow(page);

        const nextSection = page.getByRole('region', { name: 'Próximo pago' });
        await expect(nextSection.getByRole('link')).toBeVisible();
        await expect(nextSection).toContainText(/Vence /);
        await expect(nextSection).toContainText('$');

        const summary = page.getByRole('region', { name: 'Falta este mes' });
        const totalBefore = await summary.locator('p').first().innerText();
        expect(totalBefore).toMatch(/^\$/);

        const calendar = page.getByRole('grid', { name: new RegExp('Calendario de cobros de') });
        const calendarSection = page.getByRole('region', { name: 'Calendario' });
        await expect(calendar).toBeVisible();
        await expect(page.getByRole('columnheader', { name: 'lunes' })).toBeVisible();
        await expect(page.getByRole('columnheader', { name: 'domingo' })).toBeVisible();

        const todayButton = page.locator(`button[data-day="${today}"]`);
        await expect(todayButton).toHaveAttribute('aria-current', 'date');
        await expect(todayButton).toHaveAttribute('aria-label', new RegExp(`${name}.*\\$600\\.000,00.*Vence hoy`));

        // Tocar el día filtra sus cobros y el cobro abre el detalle.
        await todayButton.click();
        await expect(calendarSection.getByText(new RegExp('^Cobros del ')).first()).toBeVisible();
        await expect(calendarSection.getByRole('link', { name: new RegExp(name) })).toBeVisible();
        await calendarSection.getByRole('link', { name: new RegExp(name) }).click();
        await page.waitForURL(/\/pagos\/\d+$/);
        await expect(page.getByRole('heading', { name, level: 1 })).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Por confirmar' })).toBeVisible();

        await page.goto('/');
        await expectNoHorizontalOverflow(page);

        // Botones de mes: cambia el calendario, no "Falta este mes".
        const monthLabel = await calendar.getAttribute('aria-label');
        await page.getByRole('button', { name: 'Mes siguiente', exact: true }).click();
        await expect(page).toHaveURL(new RegExp(`mes=${addMonths(month, 1)}`));
        await expect(calendar).not.toHaveAttribute('aria-label', monthLabel ?? '');
        await expect(summary.locator('p').first()).toHaveText(totalBefore);
        await expectNoHorizontalOverflow(page);

        await page.getByRole('button', { name: 'Mes anterior', exact: true }).click();
        await expect(calendar).toHaveAttribute('aria-label', monthLabel ?? '');

        // Teclado: flechas dentro de la grilla, Enter elige el día y Escape lo suelta.
        await todayButton.focus();
        await page.keyboard.press('ArrowRight');
        const tomorrow = page.locator(`button[data-day="${addDays(today, 1)}"]`);
        await expect(tomorrow).toBeFocused();
        await page.keyboard.press('ArrowLeft');
        await expect(todayButton).toBeFocused();
        await page.keyboard.press('Enter');
        await expect(calendarSection.getByRole('link', { name: new RegExp(name) })).toBeVisible();
        await page.keyboard.press('Escape');
        await expect(calendarSection.getByRole('link', { name: new RegExp(name) })).toBeVisible();

        // Con movimiento reducido el mes cambia sin animación.
        await page.emulateMedia({ reducedMotion: 'reduce' });
        await page.getByRole('button', { name: 'Mes siguiente', exact: true }).click();
        await expect(page).toHaveURL(new RegExp(`mes=${addMonths(month, 1)}`));
        await expect(page.locator('[data-moving]')).toHaveCount(0);
    });

    test('los meses de 28, 30 y 31 días con 6 cobros en un día no desbordan', async ({ page }) => {
        await signInWithInvite(page);
        const today = await (async () => {
            await page.goto('/agregar');
            return page.getByLabel(/Próxima fecha/).inputValue();
        })();
        const currentMonth = today.slice(0, 7);
        const startMonth = addMonths(currentMonth, 1);
        const suffix = Date.now().toString(36);
        for (let i = 1; i <= 6; i++) {
            await createPayment(page, `Pago ${i} ${suffix}`, `${startMonth}-10`, '10.000');
        }

        const targets: Record<number, string> = {};
        for (let offset = 1; offset <= 120 && Object.keys(targets).length < 3; offset++) {
            const month = addMonths(currentMonth, offset);
            const days = daysInMonth(month);
            if ((days === 28 || days === 30 || days === 31) && !targets[days]) {
                targets[days] = month;
            }
        }
        for (const days of [28, 30, 31]) {
            const target = targets[days];
            expect(target).toBeTruthy();
            await page.goto(`/?mes=${target}`);
            const grid = page.getByRole('grid', { name: new RegExp('Calendario de cobros de') });
            await expect(grid).toBeVisible();
            await expectNoHorizontalOverflow(page);
            const calendarSection = page.getByRole('region', { name: 'Calendario' });
            const dayButton = page.locator(`button[data-day="${target}-10"]`);
            await expect(dayButton).toBeVisible();
            await expect(dayButton).toHaveAttribute('aria-label', /\b([6-9]|\d{2,}) cobros\b/);
            await dayButton.click();
            await expect(calendarSection.getByRole('link', { name: new RegExp(`Pago 1 ${suffix}`) })).toBeVisible();
            await expectNoHorizontalOverflow(page);
        }
    });

    test('un cobro de hoy sin confirmar no aparece como pagado', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/agregar');
        const today = await page.getByLabel(/Próxima fecha/).inputValue();
        const name = `Pendiente ${Date.now().toString(36)}`;
        await page.getByLabel(/Nombre/).fill(name);
        await page.locator('input[name="monto"]').fill('50.000');
        await page.getByLabel(/Moneda/).selectOption('ARS');
        await page.getByLabel(/Próxima fecha/).fill(today);
        await page.getByRole('button', { name: 'Guardar pago' }).click();
        await page.waitForURL('**/pagos');

        await page.goto('/');
        const button = page.locator(`button[data-day="${today}"]`);
        await expect(button).toHaveAttribute('aria-label', new RegExp(`${name}.*Vence hoy`));
        await expect(button).not.toHaveAttribute('aria-label', new RegExp(`${name}.*Pagado`));
    });
});

test.describe('Inicio en escritorio', () => {
    test.use({ viewport: { width: 1280, height: 800 } });

    test('la página se ve sin desbordes horizontales', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/agregar');
        const today = await page.getByLabel(/Próxima fecha/).inputValue();
        await page.getByLabel(/Nombre/).fill(`Escritorio ${Date.now().toString(36)}`);
        await page.locator('input[name="monto"]').fill('600.000');
        await page.getByLabel(/Moneda/).selectOption('ARS');
        await page.getByLabel(/Próxima fecha/).fill(today);
        await page.getByRole('button', { name: 'Guardar pago' }).click();
        await page.waitForURL('**/pagos');
        await page.goto('/');
        await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();
        await expect(page.getByRole('grid', { name: new RegExp('Calendario de cobros de') })).toBeVisible();
        await expectNoHorizontalOverflow(page);
    });
});
