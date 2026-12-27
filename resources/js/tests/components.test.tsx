import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Button from '../components/Button';
import EmptyState from '../components/EmptyState';
import Field from '../components/Field';
import Notice from '../components/Notice';
import Select from '../components/Select';

describe('componentes base', () => {
    it('Button usa acento con texto tinta y zona táctil de 44 px', () => {
        const html = renderToStaticMarkup(<Button>Guardar</Button>);

        expect(html).toContain('type="button"');
        expect(html).toContain('bg-acento');
        expect(html).toContain('text-tinta');
        expect(html).toContain('min-h-11');
        expect(html).toContain('Guardar');
    });

    it('Field asocia etiqueta, ayuda y error', () => {
        const html = renderToStaticMarkup(
            <Field label="Monto" name="monto" hint="En pesos" error="Ingresá un monto" required />,
        );

        expect(html).toMatch(/<label[^>]*for="([^"]+)"[^>]*>Monto/);
        expect(html).toContain('(obligatorio)');
        expect(html).toContain('aria-invalid="true"');
        expect(html).toContain('aria-describedby=');
        expect(html).toContain('Ingresá un monto');
        expect(html).toContain('text-base');
        expect(html).toContain('min-h-11');
        expect(html).toContain('border-error');
    });

    it('Select asocia etiqueta y conserva las opciones', () => {
        const html = renderToStaticMarkup(
            <Select label="Moneda" name="moneda" defaultValue="USD">
                <option value="ARS">Pesos</option>
                <option value="USD">Dólares</option>
            </Select>,
        );

        expect(html).toMatch(/<label[^>]*for="([^"]+)"[^>]*>Moneda/);
        expect(html).toContain('<select');
        expect(html).toContain('Pesos');
        expect(html).toContain('Dólares');
        expect(html).toContain('text-base');
        expect(html).toContain('min-h-11');
    });

    it('Notice muestra ícono y palabra para cada estado', () => {
        const cases = [
            ['info', 'Aviso', 'status'],
            ['success', 'Listo', 'status'],
            ['warning', 'Atención', 'status'],
            ['error', 'Error', 'alert'],
        ] as const;

        for (const [tone, label, role] of cases) {
            const html = renderToStaticMarkup(<Notice tone={tone}>Detalle</Notice>);

            expect(html).toContain(`role="${role}"`);
            expect(html).toContain(label);
            expect(html).toContain('aria-hidden="true"');
            expect(html).toContain('<svg');
        }
    });

    it('EmptyState muestra título, descripción, ícono y acción', () => {
        const html = renderToStaticMarkup(
            <EmptyState title="Sin pagos" description="Agregá el primero" action={<Button>Agregar</Button>} />,
        );

        expect(html).toContain('Sin pagos');
        expect(html).toContain('Agregá el primero');
        expect(html).toContain('bg-acento');
        expect(html).toContain('Agregar');
    });
});
