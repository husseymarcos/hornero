import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

function parseTokens(css: string) {
    const tokens: Record<string, string> = {};
    for (const match of css.matchAll(/--color-([a-z-]+):\s*(#[0-9a-fA-F]{6});/g)) {
        tokens[match[1]] = match[2];
    }
    return tokens;
}

function parseHex(hex: string) {
    const match = /^#?([0-9a-f]{6})$/i.exec(hex);
    if (!match) {
        throw new Error(`Color inválido: ${hex}`);
    }
    const value = match[1];
    return [0, 2, 4].map((offset) => parseInt(value.slice(offset, offset + 2), 16) / 255);
}

function luminance(hex: string) {
    const [r, g, b] = parseHex(hex).map((channel) =>
        channel <= 0.03928 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4,
    );
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string) {
    const first = luminance(a);
    const second = luminance(b);
    const light = Math.max(first, second);
    const dark = Math.min(first, second);
    return (light + 0.05) / (dark + 0.05);
}

const tokens = parseTokens(readFileSync(new URL('../../css/app.css', import.meta.url), 'utf8'));

describe('tokens de marca', () => {
    it('define todos los roles y el acento exacto', () => {
        expect(Object.keys(tokens).sort()).toEqual(
            ['acento', 'alerta', 'borde', 'error', 'exito', 'papel', 'tinta', 'tinta-suave'].sort(),
        );
        expect(tokens.acento.toUpperCase()).toBe('#FEE504');
    });

    it.each([
        ['tinta', 'papel', 4.5],
        ['tinta', 'acento', 4.5],
        ['tinta-suave', 'papel', 4.5],
        ['exito', 'papel', 4.5],
        ['alerta', 'papel', 4.5],
        ['error', 'papel', 4.5],
        ['borde', 'papel', 3],
    ])('%s sobre %s cumple %s:1', (foreground, background, minimum) => {
        const ratio = contrast(tokens[foreground], tokens[background]);
        expect(ratio).toBeGreaterThanOrEqual(minimum);
    });

    it('el acento no se usa como texto sobre papel', () => {
        expect(contrast(tokens.acento, tokens.papel)).toBeLessThan(4.5);
    });
});
