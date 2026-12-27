import { expect, test } from '@playwright/test';

import { signInWithInvite } from './helpers';

const sizes = [
    { name: 'iPhone 390×844', width: 390, height: 844 },
    { name: 'escritorio 1280×800', width: 1280, height: 800 },
];

const pages = [
    { path: '/', heading: 'Inicio' },
    { path: '/agregar', heading: 'Agregar pago' },
    { path: '/pagos', heading: 'Pagos' },
    { path: '/ajustes', heading: 'Ajustes' },
];

for (const size of sizes) {
    test.describe(size.name, () => {
        test.use({ viewport: { width: size.width, height: size.height } });

        for (const current of pages) {
            test(`${current.path} no desborda ni tapa contenido`, async ({ page }) => {
                await signInWithInvite(page);
                await page.goto(current.path);

                await expect(page.locator('html')).toHaveAttribute('lang', 'es-AR');
                await expect(page).toHaveTitle(/Hornero/);
                await expect(page.getByRole('heading', { name: current.heading, level: 1 })).toBeVisible();

                const nav = page.getByRole('navigation', { name: 'Navegación principal' });
                await expect(nav).toBeVisible();
                for (const label of ['Inicio', 'Agregar', 'Ajustes']) {
                    await expect(nav.getByRole('link', { name: label })).toBeVisible();
                }

                const overflow = await page.evaluate(() => ({
                    documentWidth: document.documentElement.scrollWidth,
                    bodyWidth: document.body.scrollWidth,
                    viewportWidth: document.documentElement.clientWidth,
                }));
                expect(overflow.documentWidth).toBeLessThanOrEqual(overflow.viewportWidth);
                expect(overflow.bodyWidth).toBeLessThanOrEqual(overflow.viewportWidth);

                const images = await page.locator('img').evaluateAll((elements) =>
                    elements.map((element) => {
                        const image = element as HTMLImageElement;
                        return {
                            src: image.getAttribute('src'),
                            loaded: image.complete && image.naturalWidth > 0,
                        };
                    }),
                );
                expect(images.length).toBeGreaterThan(0);
                expect(images.filter((image) => !image.loaded)).toEqual([]);

                await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));

                const clearance = await page.evaluate(() => {
                    const main = document.querySelector('main');
                    const navElement = document.querySelector('nav[aria-label="Navegación principal"]');
                    if (!main || !navElement) {
                        return null;
                    }
                    const last = main.lastElementChild ?? main;
                    return {
                        contentBottom: last.getBoundingClientRect().bottom,
                        navTop: navElement.getBoundingClientRect().top,
                    };
                });
                expect(clearance).not.toBeNull();
                expect(clearance?.contentBottom).toBeLessThanOrEqual((clearance?.navTop ?? 0) + 0.5);
            });
        }
    });
}

test('se recorre con teclado y el foco siempre se ve', async ({ page }) => {
    await signInWithInvite(page);
    for (const current of pages) {
        await page.goto(current.path);
        const seen: string[] = [];

        for (let index = 0; index < 9; index++) {
            await page.keyboard.press('Tab');
            const focused = await page.evaluate(() => {
                const element = document.activeElement as HTMLElement | null;
                if (!element || element === document.body) {
                    return null;
                }
                const style = getComputedStyle(element);
                return {
                    tag: element.tagName,
                    type: element.getAttribute('type'),
                    name: (element.textContent ?? element.getAttribute('aria-label') ?? '').trim().slice(0, 40),
                    focusVisible: element.matches(':focus-visible'),
                    outlineStyle: style.outlineStyle,
                    outlineWidth: Number.parseFloat(style.outlineWidth),
                };
            });

            if (!focused) {
                continue;
            }

            seen.push(`${focused.tag}:${focused.name}`);
            // Chromium tabs into the date input's shadow picker indicator where
            // neither :focus-visible nor the host outline apply.
            if (focused.tag === 'INPUT' && focused.type === 'date' && !focused.focusVisible) {
                continue;
            }
            expect(focused.focusVisible).toBe(true);
            expect(focused.outlineStyle).not.toBe('none');
            expect(focused.outlineWidth).toBeGreaterThanOrEqual(2);
        }

        expect(seen.length).toBeGreaterThan(0);
    }
});

test('el enlace para saltar al contenido aparece al enfocarse', async ({ page }) => {
    await signInWithInvite(page);
    await page.goto('/');
    const skip = page.getByRole('link', { name: 'Saltar al contenido' });
    expect((await skip.boundingBox())?.width ?? 0).toBeLessThan(10);
    await page.keyboard.press('Tab');
    await expect(skip).toBeFocused();
    expect((await skip.boundingBox())?.width ?? 0).toBeGreaterThan(80);
});

test('el formulario de Agregar se completa con teclado', async ({ page }) => {
    await signInWithInvite(page);
    await page.goto('/agregar');

    const future = new Date();
    future.setDate(future.getDate() + 10);
    const date = `${future.getFullYear()}-${String(future.getMonth() + 1).padStart(2, '0')}-${String(
        future.getDate(),
    ).padStart(2, '0')}`;

    await page.getByLabel(/Nombre/).fill('Alquiler');
    await page.locator('input[name="monto"]').fill('600000');
    await page.getByLabel(/Moneda/).selectOption('ARS');
    await page.getByLabel(/Próxima fecha/).fill(date);
    await page.getByLabel(/Nombre/).press('Enter');

    await expect(page).toHaveURL(/\/pagos$/);
    await expect(page.getByText('Pago agregado.')).toBeVisible();
});

test('respeta prefers-reduced-motion', async ({ page }) => {
    await signInWithInvite(page);
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await page.goto('/');

    const durations = await page
        .locator('a, button')
        .evaluateAll((elements) => elements.map((element) => getComputedStyle(element).transitionDuration));

    for (const duration of durations) {
        for (const part of duration.split(',')) {
            const trimmed = part.trim();
            const value = trimmed.endsWith('ms') ? Number.parseFloat(trimmed) / 1000 : Number.parseFloat(trimmed);
            expect(value).toBeLessThanOrEqual(0.001);
        }
    }
});
