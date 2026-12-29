import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';

import { signInWithInvite } from './helpers';

async function createPayment(page: Page, name: string) {
    await page.goto('/agregar');
    const today = await page.getByLabel(/Próxima fecha/).inputValue();
    await page.getByLabel(/Nombre/).fill(name);
    await page.locator('input[name="monto"]').fill('10.000');
    await page.getByLabel(/Moneda/).selectOption('ARS');
    await page.getByLabel(/Próxima fecha/).fill(today);
    await page.getByRole('button', { name: 'Guardar pago' }).click();
    await page.waitForURL('**/pagos');
    const link = page.getByRole('link', { name, exact: true });
    await expect(link).toBeVisible();
    const href = await link.getAttribute('href');
    const id = href?.match(/\/pagos\/(\d+)/)?.[1];
    if (!id) {
        throw new Error(`no payment id in ${href}`);
    }
    return { id: Number(id), name, today };
}

async function dataCopyPaths(page: Page) {
    return page.evaluate(async () => {
        const paths: string[] = [];
        for (const key of await caches.keys()) {
            if (!key.includes('-data-')) {
                continue;
            }
            const cache = await caches.open(key);
            for (const request of await cache.keys()) {
                paths.push(new URL(request.url).pathname);
            }
        }
        return paths;
    });
}

async function waitForCopies(page: Page, paths: string[]) {
    await expect
        .poll(
            async () => {
                const copies = await dataCopyPaths(page);
                return paths.every((path) => copies.includes(path));
            },
            { timeout: 15_000 },
        )
        .toBe(true);
}

async function waitForServiceWorker(page: Page) {
    await page.evaluate(() => navigator.serviceWorker.ready);
    await expect.poll(() => page.evaluate(() => Boolean(navigator.serviceWorker.controller))).toBe(true);
}

test.describe('PWA sin conexión', () => {
    test.use({ viewport: { width: 390, height: 844 } });

    test('reabre Inicio y el detalle con la fecha de los datos después de cortar la red', async ({ page, context }) => {
        await signInWithInvite(page);
        const name = `Sin red ${Date.now().toString(36)}`;
        const payment = await createPayment(page, name);

        await page.goto('/');
        await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();
        await page
            .getByRole('link', { name: new RegExp(name) })
            .first()
            .click();
        await page.waitForURL(new RegExp(`/pagos/${payment.id}$`));
        await expect(page.getByRole('heading', { name, level: 1 })).toBeVisible();

        await waitForCopies(page, ['/', `/pagos/${payment.id}`]);
        await waitForServiceWorker(page);

        await context.setOffline(true);

        await page.goto('/');
        await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();
        await expect(page.getByText(/Sin conexión\. Datos del \d{1,2} [a-z]{3}, \d{2}:\d{2}/)).toBeVisible();
        await expect(page.getByText(name).first()).toBeVisible();

        await page.goto(`/pagos/${payment.id}`);
        await expect(page.getByRole('heading', { name, level: 1 })).toBeVisible();
        await expect(page.getByText(/Sin conexión\. Datos del \d{1,2} [a-z]{3}, \d{2}:\d{2}/)).toBeVisible();

        // Una página que no se guardó no inventa datos personales.
        await page.goto('/pagos');
        await expect(page.getByRole('heading', { name: 'Sin conexión' })).toBeVisible();
        await expect(page.getByText(name)).toHaveCount(0);
    });

    test('con el SW activo, una ruta privada sin sesión redirige a Entrar', async ({ page }) => {
        await page.goto('/entrar');
        await waitForServiceWorker(page);

        await page.goto('/pagos');

        await expect(page).toHaveURL(/\/entrar$/);
        await expect(page.getByRole('heading', { name: 'Entrar', level: 1 })).toBeVisible();
    });

    test('sin conexión no se puede confirmar un pago', async ({ page, context }) => {
        await signInWithInvite(page);
        const name = `Por confirmar ${Date.now().toString(36)}`;
        const payment = await createPayment(page, name);

        await page.goto(`/pagos/${payment.id}`);
        await expect(page.getByRole('heading', { name, level: 1 })).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Por confirmar', exact: true, level: 2 })).toBeVisible();
        await expect(page.getByRole('button', { name: 'Pagado' })).toBeEnabled();

        await waitForCopies(page, [`/pagos/${payment.id}`]);
        await waitForServiceWorker(page);

        let confirmRequests = 0;
        page.on('request', (request) => {
            if (request.method() === 'POST' && request.url().includes('/pagado')) {
                confirmRequests++;
            }
        });

        await context.setOffline(true);
        await page.reload();
        await expect(page.getByRole('heading', { name, level: 1 })).toBeVisible();
        await expect(page.getByText(/Sin conexión\. Datos del \d{1,2} [a-z]{3}, \d{2}:\d{2}/)).toBeVisible();
        await expect(page.getByRole('button', { name: 'Pagado' })).toBeDisabled();
        await expect(page.getByRole('button', { name: 'Omitir' })).toBeDisabled();
        await expect(page.getByText(/Sin conexión\. Para confirmar o cambiar/).first()).toBeVisible();
        expect(confirmRequests).toBe(0);

        await context.setOffline(false);
        await page.reload();
        await expect(page.getByRole('heading', { name: 'Por confirmar', exact: true, level: 2 })).toBeVisible();
        await expect(page.getByRole('button', { name: 'Pagado' })).toBeEnabled();
    });

    test('al cerrar sesión se borran las copias y sin red no queda nada personal', async ({ page, context }) => {
        await signInWithInvite(page);
        const name = `Privado ${Date.now().toString(36)}`;
        const payment = await createPayment(page, name);

        await page.goto('/');
        await page
            .getByRole('link', { name: new RegExp(name) })
            .first()
            .click();
        await page.waitForURL(new RegExp(`/pagos/${payment.id}$`));
        await waitForCopies(page, ['/', `/pagos/${payment.id}`]);

        await page.goto('/ajustes');
        await page.getByRole('button', { name: 'Cerrar sesión' }).click();
        await page.waitForURL('**/entrar');
        await expect(page.getByRole('heading', { name: 'Entrar', level: 1 })).toBeVisible();

        await expect
            .poll(() => page.evaluate(async () => (await caches.keys()).filter((key) => key.includes('-data-')).length))
            .toBe(0);

        await context.setOffline(true);
        await page.goto('/');
        await expect(page.getByRole('heading', { name: 'Sin conexión' })).toBeVisible();
        const homeText = await page.locator('body').innerText();
        expect(homeText).not.toContain(name);
        expect(homeText).not.toContain('Falta este mes');

        await page.goto(`/pagos/${payment.id}`);
        await expect(page.getByRole('heading', { name: 'Sin conexión' })).toBeVisible();
        const detailText = await page.locator('body').innerText();
        expect(detailText).not.toContain(name);
        expect(detailText).not.toContain('Por confirmar');

        await page.goto('/entrar');
        const loginText = await page.locator('body').innerText();
        expect(loginText).not.toContain(name);
        const copies = await dataCopyPaths(page);
        expect(copies).toEqual([]);
    });

    test('nunca guarda acceso, exportaciones ni respuestas a POST', async ({ page }) => {
        await page.goto('/entrar');
        await waitForServiceWorker(page);
        await signInWithInvite(page);
        const name = `Solo lectura ${Date.now().toString(36)}`;
        const payment = await createPayment(page, name);

        await page.goto('/');
        await page
            .getByRole('link', { name: new RegExp(name) })
            .first()
            .click();
        await page.waitForURL(new RegExp(`/pagos/${payment.id}$`));
        await waitForCopies(page, ['/', `/pagos/${payment.id}`]);

        await page.evaluate(async () => {
            await fetch('/ajustes/datos', { credentials: 'same-origin' });
        });
        await page.goto('/ajustes');

        const cachesSnapshot = await page.evaluate(async () => {
            const snapshot: Record<string, string[]> = {};
            for (const key of await caches.keys()) {
                const cache = await caches.open(key);
                snapshot[key] = (await cache.keys()).map((request) => new URL(request.url).pathname);
            }
            return snapshot;
        });

        const copies = Object.values(cachesSnapshot).flat();
        expect(copies).toEqual(expect.arrayContaining(['/', `/pagos/${payment.id}`]));
        for (const forbidden of ['/entrar', '/recuperar', '/invitacion', '/salir', '/ajustes/datos']) {
            expect(copies.filter((path) => path.startsWith(forbidden))).toEqual([]);
        }
        for (const [key, paths] of Object.entries(cachesSnapshot)) {
            if (key.includes('-data-')) {
                expect(paths.sort()).toEqual(['/', `/pagos/${payment.id}`].sort());
            }
        }
    });

    test('el navegador reconoce la app como instalable', async ({ page, context }) => {
        await signInWithInvite(page);
        await page.goto('/');
        await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();
        await expect(page.locator('link[rel="manifest"]')).toHaveAttribute('href', '/manifest.webmanifest');

        await waitForServiceWorker(page);
        await page.reload();
        await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();

        const cdp = await context.newCDPSession(page);
        await cdp.send('Page.enable');
        const manifest = (await cdp.send('Page.getAppManifest')) as {
            url: string;
            errors: unknown[];
            data?: string;
        };
        expect(manifest.url).toContain('/manifest.webmanifest');
        expect(manifest.errors).toEqual([]);
        const parsedManifest = JSON.parse(manifest.data ?? '{}') as { display?: string };
        expect(parsedManifest.display).toBe('standalone');

        await expect
            .poll(async () => {
                const result = (await cdp.send('Page.getInstallabilityErrors')) as {
                    installabilityErrors: unknown[];
                };
                return result.installabilityErrors;
            })
            .toEqual([]);
    });

    test('una versión nueva elimina las cachés viejas sin mezclar archivos', async ({ page, context }) => {
        await page.goto('/entrar');
        await waitForServiceWorker(page);

        const before = await page.evaluate(async () => {
            const oldStatic = await caches.open('hornero-static-old-version');
            await oldStatic.put('/build/assets/viejo-viejo.js', new Response('viejo'));
            const oldData = await caches.open('hornero-data-old-version');
            await oldData.put('/pagos/999', new Response('<html>viejo</html>'));
            const registration = await navigator.serviceWorker.getRegistration('/');
            await registration?.unregister();
            return caches.keys();
        });
        expect(before).toEqual(expect.arrayContaining(['hornero-static-old-version', 'hornero-data-old-version']));

        await page.close();
        const fresh = await context.newPage();
        await fresh.goto('/entrar');
        await waitForServiceWorker(fresh);

        await expect
            .poll(() => fresh.evaluate(async () => (await caches.keys()).filter((key) => key.includes('old-version'))))
            .toEqual([]);

        const snapshot = await fresh.evaluate(async () => {
            const result: Record<string, string[]> = {};
            for (const key of await caches.keys()) {
                const cache = await caches.open(key);
                result[key] = (await cache.keys()).map((request) => new URL(request.url).pathname);
            }
            return result;
        });
        const staticKeys = Object.keys(snapshot).filter((key) => key.includes('-static-'));
        expect(staticKeys).toHaveLength(1);
        const staticFiles = snapshot[staticKeys[0]];
        expect(staticFiles.some((path) => path.includes('viejo-viejo.js'))).toBe(false);
        expect(staticFiles.some((path) => path.includes('/build/assets/'))).toBe(true);
        expect(staticFiles.some((path) => path.includes('old-version'))).toBe(false);
        expect(Object.keys(snapshot).some((key) => key.includes('old-version'))).toBe(false);
    });
});

const iphoneUserAgent =
    'Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1';

test.describe('Ayuda para instalar en iPhone', () => {
    test.use({ userAgent: iphoneUserAgent, viewport: { width: 390, height: 844 } });

    test('muestra Compartir y Agregar a inicio solo en iPhone no instalada', async ({ page }) => {
        await signInWithInvite(page);
        await page.goto('/ajustes');
        await expect(page.getByRole('heading', { name: 'Instalar en el iPhone', level: 2 })).toBeVisible();
        await expect(page.getByText(/Tocá Compartir y después “Agregar a inicio”/)).toBeVisible();
    });

    test('no se muestra si la app ya está instalada', async ({ page }) => {
        await page.addInitScript(() => {
            Object.defineProperty(navigator, 'standalone', { get: () => true });
        });
        await signInWithInvite(page);
        await page.goto('/ajustes');
        await expect(page.getByRole('heading', { name: 'Ajustes', level: 1 })).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Instalar en el iPhone' })).toHaveCount(0);
    });
});

test('en escritorio no muestra la ayuda de instalación en iPhone', async ({ page }) => {
    await signInWithInvite(page);
    await page.goto('/ajustes');
    await expect(page.getByRole('heading', { name: 'Ajustes', level: 1 })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Instalar en el iPhone' })).toHaveCount(0);
});
