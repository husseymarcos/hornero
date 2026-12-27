import { describe, expect, it } from 'vitest';

import { formatCachedAt, shouldShowIosInstallHelp } from '../offline';

describe('copias sin conexión', () => {
    it('formatea la fecha en hora de Buenos Aires', () => {
        expect(formatCachedAt('2026-12-23T17:05:00.000Z')).toBe('23 dic, 14:05');
        expect(formatCachedAt('2027-01-05T12:00:00.000Z')).toBe('5 ene, 09:00');
    });

    it('ignora fechas inválidas', () => {
        expect(formatCachedAt('')).toBe('');
        expect(formatCachedAt('no es fecha')).toBe('');
    });

    it('sin navegador no muestra la ayuda de instalación', () => {
        expect(shouldShowIosInstallHelp()).toBe(false);
    });
});
