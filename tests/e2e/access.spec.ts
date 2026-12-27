import { expect, test } from '@playwright/test';

import {
    enableVirtualAuthenticator,
    inviteLink,
    loginWithPasskey,
    registerFromInvite,
    signInWithInvite,
} from './helpers';

test('invitar, registrar, salir y volver a entrar con el autenticador virtual', async ({ page, context }) => {
    const { client, authenticatorId } = await enableVirtualAuthenticator(page);

    const link = inviteLink();
    await page.goto(link);
    await expect(page.getByRole('heading', { name: 'Crear tu acceso', level: 1 })).toBeVisible();
    await page.getByRole('button', { name: 'Crear passkey' }).click();
    await page.waitForURL('**/ajustes', { timeout: 20_000 });

    const codeLocator = page.locator('p.font-mono');
    let recoveryCode: string;
    if ((await codeLocator.count()) > 0) {
        // First passkey ever: the recovery code is shown once right away.
        await expect(page.getByText('Guardá este código de recuperación')).toBeVisible();
        await expect(codeLocator).toHaveCount(1);
        recoveryCode = (await codeLocator.innerText()).trim();
        await page.reload();
        await expect(page.getByText('Guardá este código de recuperación')).toHaveCount(0);
    } else {
        // The owner already had passkeys from an earlier run: generate a fresh code.
        await page.getByRole('button', { name: 'Generar código nuevo' }).click();
        await expect(page.getByText('Guardá este código de recuperación')).toBeVisible();
        recoveryCode = (await codeLocator.innerText()).trim();
        await page.reload();
        await expect(page.getByText('Guardá este código de recuperación')).toHaveCount(0);
    }
    expect(recoveryCode).toMatch(/^[A-Z2-7]{4}(-[A-Z2-7]{4}){5}$/);
    await expect(page.getByRole('heading', { name: 'Acceso', level: 2 })).toBeVisible();
    const passkeysBeforeRecovery = await page.locator('section ul li').count();

    const reusedInvite = await page.goto(link);
    expect(reusedInvite?.status()).toBe(404);

    await page.goto('/ajustes');
    const sessionCookieName = (await context.cookies()).find((cookie) => cookie.name.endsWith('_session'))?.name;
    expect(sessionCookieName).toBeTruthy();

    await page.getByRole('button', { name: 'Cerrar sesión' }).click();
    await page.waitForURL('**/entrar', { timeout: 10_000 });
    const beforeLogin = (await context.cookies()).find((cookie) => cookie.name === sessionCookieName)?.value;

    await loginWithPasskey(page);
    const afterLogin = (await context.cookies()).find((cookie) => cookie.name === sessionCookieName)?.value;
    expect(afterLogin).toBeTruthy();
    expect(afterLogin).not.toBe(beforeLogin);
    await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();

    // Un código de recuperación usado o reemplazado ya no sirve.
    await page.goto('/recuperar');
    await page.getByLabel(/Código de recuperación/).fill(recoveryCode);
    await page.getByRole('button', { name: 'Continuar' }).click();
    await page.waitForURL('**/recuperar/passkey', { timeout: 10_000 });
    const nextCode = (await page.locator('p.font-mono').innerText()).trim();
    expect(nextCode).toMatch(/^[A-Z2-7]{4}(-[A-Z2-7]{4}){5}$/);
    expect(nextCode).not.toBe(recoveryCode);

    await client.send('WebAuthn.clearCredentials', { authenticatorId });
    await page.getByRole('button', { name: 'Registrar passkey' }).click();
    await page.waitForURL('**/ajustes', { timeout: 20_000 });
    await expect(page.getByRole('heading', { name: 'Ajustes', level: 1 })).toBeVisible();
    await expect(page.locator('section ul li')).toHaveCount(passkeysBeforeRecovery + 1);

    await page.getByRole('button', { name: 'Cerrar sesión' }).click();
    await page.waitForURL('**/entrar', { timeout: 10_000 });
    await page.goto('/recuperar');
    await page.getByLabel(/Código de recuperación/).fill(recoveryCode);
    await page.getByRole('button', { name: 'Continuar' }).click();
    await expect(page.getByText('El código no es válido.')).toBeVisible();
    expect(page.url()).toContain('/recuperar');
});

test('no se puede repetir una respuesta de passkey ya usada', async ({ page }) => {
    await signInWithInvite(page);
    await page.getByRole('button', { name: 'Cerrar sesión' }).click();
    await page.waitForURL('**/entrar', { timeout: 10_000 });

    let capturedBody: string | null = null;
    page.on('request', (request) => {
        if (request.method() === 'POST' && request.url().endsWith('/entrar/verificar')) {
            capturedBody = request.postData();
        }
    });

    await loginWithPasskey(page);
    if (!capturedBody) {
        throw new Error('login did not send a verify request');
    }
    const loginBody = capturedBody;

    await page.goto('/ajustes');
    await page.getByRole('button', { name: 'Cerrar sesión' }).click();
    await page.waitForURL('**/entrar', { timeout: 10_000 });

    const replay = await page.evaluate(async (body) => {
        const token = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
        const response = await fetch('/entrar/verificar', {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-CSRF-TOKEN': token,
            },
            body,
        });
        return { status: response.status, json: (await response.json()) as { message?: string } };
    }, loginBody);
    expect(replay.status).toBe(422);
    expect(replay.json.message).toBe('No se pudo entrar. Probá de nuevo.');

    const freshChallengeReplay = await page.evaluate(async (body) => {
        const token = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
        const optionsResponse = await fetch('/entrar/opciones', {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-CSRF-TOKEN': token,
            },
            body: '{}',
        });
        const options = (await optionsResponse.json()) as { token: string };
        const parsed = JSON.parse(body) as Record<string, unknown>;
        parsed.token = options.token;
        const response = await fetch('/entrar/verificar', {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-CSRF-TOKEN': token,
            },
            body: JSON.stringify(parsed),
        });
        return { status: response.status, json: (await response.json()) as { message?: string } };
    }, loginBody);
    expect(freshChallengeReplay.status).toBe(422);
    expect(freshChallengeReplay.json.message).toBe('No se pudo entrar. Probá de nuevo.');

    await page.goto('/entrar');
    await loginWithPasskey(page);
    await expect(page.getByRole('heading', { name: 'Inicio', level: 1 })).toBeVisible();
});

test('en Ajustes se agrega y borra una passkey y se genera un código nuevo', async ({ page }) => {
    const { client, authenticatorId } = await enableVirtualAuthenticator(page);
    await registerFromInvite(page);
    await page.getByRole('heading', { name: 'Ajustes', level: 1 }).waitFor();

    const name = `Notebook ${Date.now()}`;
    await client.send('WebAuthn.clearCredentials', { authenticatorId });
    await page.getByLabel(/Nombre/).fill(name);
    await page.getByRole('button', { name: 'Agregar passkey' }).click();
    await expect(page.getByText('Passkey agregada.')).toBeVisible({ timeout: 20_000 });
    await expect(page.getByRole('listitem').filter({ hasText: name })).toHaveCount(1);

    await page.getByRole('button', { name: `Borrar ${name}` }).click();
    await expect(page.getByText('Passkey borrada.')).toBeVisible({ timeout: 20_000 });
    await expect(page.getByRole('listitem').filter({ hasText: name })).toHaveCount(0);

    await page.getByRole('button', { name: 'Generar código nuevo' }).click();
    await expect(page.getByText('Guardá este código de recuperación')).toBeVisible({ timeout: 20_000 });
    const code = (await page.locator('p.font-mono').innerText()).trim();
    expect(code).toMatch(/^[A-Z2-7]{4}(-[A-Z2-7]{4}){5}$/);
    await page.reload();
    await expect(page.getByText('Guardá este código de recuperación')).toHaveCount(0);
});
