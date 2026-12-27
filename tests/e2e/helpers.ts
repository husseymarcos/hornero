import { execFileSync } from 'node:child_process';
import type { Page } from '@playwright/test';

export function inviteLink(): string {
    const output = execFileSync('go', ['run', '.', 'owner:invite'], {
        encoding: 'utf8',
        cwd: process.cwd(),
    });
    const link = output
        .split('\n')
        .map((line) => line.trim())
        .find((line) => line.startsWith('http'));
    if (!link) {
        throw new Error(`owner:invite did not print a link:\n${output}`);
    }
    return link;
}

export async function enableVirtualAuthenticator(page: Page) {
    const client = await page.context().newCDPSession(page);
    await client.send('WebAuthn.enable');
    const { authenticatorId } = await client.send('WebAuthn.addVirtualAuthenticator', {
        options: {
            protocol: 'ctap2',
            transport: 'internal',
            hasResidentKey: true,
            hasUserVerification: true,
            isUserVerified: true,
            automaticPresenceSimulation: true,
        },
    });
    return { client, authenticatorId };
}

export async function registerFromInvite(page: Page, name?: string) {
    const link = inviteLink();
    await page.goto(link);
    if (name) {
        await page.getByLabel(/Nombre/).fill(name);
    }
    await page.getByRole('button', { name: 'Crear passkey' }).click();
    await page.waitForURL('**/ajustes', { timeout: 20_000 });
    return link;
}

export async function signInWithInvite(page: Page) {
    await enableVirtualAuthenticator(page);
    await registerFromInvite(page);
}

export async function loginWithPasskey(page: Page) {
    await page.getByRole('button', { name: 'Entrar con passkey' }).click();
    await page.waitForURL('http://localhost:8000/', { timeout: 20_000 });
}
