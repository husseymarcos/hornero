import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Add from '../pages/Add';
import Home from '../pages/Home';
import Invitation from '../pages/Invitation';
import Login from '../pages/Login';
import Recovery from '../pages/Recovery';
import RecoveryPasskey from '../pages/RecoveryPasskey';
import Settings from '../pages/Settings';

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
        const html = renderToStaticMarkup(<Add paymentMethods={[{ id: 1, name: 'Visa' }]} />);

        expect(html).toContain('Agregar pago');
        expect(html).toContain('Nombre');
        expect(html).toContain('Monto');
        expect(html).toContain('Moneda');
        expect(html).toContain('Medio de pago');
        expect(html).toContain('No sé');
        expect(html).toContain('Visa');
        expect(html).toContain('Guardar pago');
    });

    it('Ajustes muestra impuestos, medios de pago, acceso, passkeys, recuperación y cierre de sesión', () => {
        const html = renderToStaticMarkup(
            <Settings
                passkeys={[{ id: 1, name: 'iPhone', created_at: '2026-12-27T00:00:00Z' }]}
                hasRecoveryCode
                paymentMethods={[
                    {
                        id: 2,
                        name: 'Visa',
                        type: 'local',
                        usd_mode: 'ars',
                        closing_day: 25,
                        due_day: 5,
                        archived_at: null,
                    },
                    {
                        id: 3,
                        name: 'Vieja',
                        type: 'other',
                        archived_at: '2026-12-27T00:00:00Z',
                    },
                ]}
            />,
        );

        expect(html).toContain('Ajustes');
        expect(html).toContain('Impuestos');
        expect(html).toContain('IVA');
        expect(html).toContain('Ingresos Brutos');
        expect(html).toContain('Volver a los valores iniciales');
        expect(html).toContain('value="21"');
        expect(html).toContain('Medios de pago');
        expect(html).toContain('Visa');
        expect(html).toContain('Tarjeta local');
        expect(html).toContain('Saldo en dólares: en pesos');
        expect(html).toContain('Cierre día 25');
        expect(html).toContain('Archivado');
        expect(html).toContain('Vieja');
        expect(html).toContain('Agregar medio de pago');
        expect(html).toContain('Mirá tu resumen: si aparece una percepción del 30 %');
        expect(html).toContain('Acceso');
        expect(html).toContain('iPhone');
        expect(html).toContain('Tiene que quedar al menos una passkey.');
        expect(html).toContain('Agregar passkey');
        expect(html).toContain('Código de recuperación');
        expect(html).toContain('Generar código nuevo');
        expect(html).toContain('Cerrar sesión');
        expect(html).toContain('Atención');
    });

    it('Ajustes muestra el código de recuperación nuevo una vez', () => {
        const html = renderToStaticMarkup(
            <Settings passkeys={[]} hasRecoveryCode recoveryCode="AAAA-BBBB-CCCC-DDDD-EEEE-FF" />,
        );

        expect(html).toContain('Guardá este código de recuperación');
        expect(html).toContain('AAAA-BBBB-CCCC-DDDD-EEEE-FF');
        expect(html).toContain('Todavía no hay passkeys.');
    });

    it('Entrar ofrece passkey y recuperación sin contraseña', () => {
        const html = renderToStaticMarkup(<Login />);

        expect(html).toContain('Entrar');
        expect(html).toContain('Entrar con passkey');
        expect(html).toContain('Recuperar acceso');
        expect(html).not.toContain('field type="password"');
    });

    it('Invitación muestra el alta de passkey', () => {
        const html = renderToStaticMarkup(<Invitation token="abc" />);

        expect(html).toContain('Crear tu acceso');
        expect(html).toContain('Crear passkey');
    });

    it('Recuperar muestra el campo de código', () => {
        const html = renderToStaticMarkup(<Recovery />);

        expect(html).toContain('Recuperar acceso');
        expect(html).toContain('Código de recuperación');
        expect(html).toContain('Continuar');
    });

    it('Nueva passkey muestra el código nuevo o el aviso de que ya se mostró', () => {
        const withCode = renderToStaticMarkup(<RecoveryPasskey recoveryCode="AAAA-BBBB-CCCC-DDDD-EEEE-FF" />);
        expect(withCode).toContain('Guardá este código de recuperación');
        expect(withCode).toContain('AAAA-BBBB-CCCC-DDDD-EEEE-FF');
        expect(withCode).toContain('Registrar passkey');

        const withoutCode = renderToStaticMarkup(<RecoveryPasskey recoveryCode="" />);
        expect(withoutCode).toContain('El código nuevo ya se mostró');
        expect(withoutCode).toContain('Registrar passkey');
    });
});
