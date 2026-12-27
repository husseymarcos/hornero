import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Add from '../pages/Add';
import Settings from '../pages/Settings';
import Home from '../pages/Home';

describe('páginas', () => {
    it('Inicio muestra la estructura común y el estado vacío', () => {
        const html = renderToStaticMarkup(<Home />);

        expect(html).toContain('Inicio');
        expect(html).toContain('Todavía no hay pagos');
        expect(html).toContain('Agregar pago');
        expect(html).toContain('Navegación principal');
        expect(html).toContain('aria-current="page"');
        expect(html).toContain('Saltar al contenido');
        expect(html).toContain('/favicon.svg');
    });

    it('Agregar muestra los componentes de formulario', () => {
        const html = renderToStaticMarkup(<Add />);

        expect(html).toContain('Agregar pago');
        expect(html).toContain('Nombre');
        expect(html).toContain('Monto');
        expect(html).toContain('Moneda');
        expect(html).toContain('Guardar pago');
    });

    it('Ajustes muestra aviso y estado vacío', () => {
        const html = renderToStaticMarkup(<Settings />);

        expect(html).toContain('Ajustes en preparación');
        expect(html).toContain('Atención');
        expect(html).toContain('IVA 21 %');
    });
});
