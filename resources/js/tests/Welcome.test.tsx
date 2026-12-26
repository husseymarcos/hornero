import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Welcome from '../pages/Welcome';

describe('Welcome', () => {
    it('muestra el nombre de la app', () => {
        expect(renderToStaticMarkup(<Welcome name="Hornero" />)).toContain('Hornero');
    });
});
