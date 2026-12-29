import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import PaymentForm from '../components/PaymentForm';
import Add from '../pages/Add';
import EditPayment from '../pages/EditPayment';
import ErrorPage from '../pages/Error';
import Home from '../pages/Home';
import Invitation from '../pages/Invitation';
import Login from '../pages/Login';
import PaymentDetail from '../pages/PaymentDetail';
import Payments from '../pages/Payments';
import Recovery from '../pages/Recovery';
import RecoveryPasskey from '../pages/RecoveryPasskey';
import Settings from '../pages/Settings';

describe('páginas', () => {
    it('Inicio muestra la estructura común y el estado vacío', () => {
        const html = renderToStaticMarkup(<Home />);

        expect(html).toContain('Inicio');
        expect(html).toContain('Todavía no hay pagos');
        expect(html).toContain('Agregar tu primer pago');
        expect(html).toContain('Navegación principal');
        expect(html).toContain('aria-current="page"');
        expect(html).toContain('Saltar al contenido');
        expect(html).toContain('/favicon.svg');
    });

    it('Agregar muestra los cuatro campos visibles y Más opciones', () => {
        const html = renderToStaticMarkup(<Add paymentMethods={[{ id: 1, name: 'Visa' }]} today="2026-12-27" />);

        expect(html).toContain('Agregar pago');
        expect(html).toContain('Nombre');
        expect(html).toContain('Monto');
        expect(html).toContain('Moneda');
        expect(html).toContain('Próxima fecha');
        expect(html).toContain('Más opciones');
        expect(html).toContain('Frecuencia');
        expect(html).toContain('Medio de pago');
        expect(html).toContain('No sé');
        expect(html).toContain('Visa');
        expect(html).toContain('Tipo de impuesto');
        expect(html).toContain('Monto variable');
        expect(html).toContain('Fin de prueba');
        expect(html).toContain('Fecha de fin');
        expect(html).toContain('Dividido entre N');
        expect(html).toContain('Cuántas partes son propias');
        expect(html).toContain('Precio final');
        expect(html).toContain('Completá el monto para ver el precio final.');
        expect(html).toContain('Guardar pago');
        expect(html).not.toContain('Acepta tarjeta global');
    });

    it('PaymentForm muestra la vista previa estimada y sin cotización', () => {
        const estimated = renderToStaticMarkup(
            <PaymentForm
                initial={{ monto: '10', moneda: 'USD', tipo_impuesto: 'exterior' }}
                initialPreview={{
                    status: 'ok',
                    total_cents: 2532150,
                    total: '$25.321,50',
                    estimated: true,
                }}
            />,
        );
        expect(estimated).toContain('$25.321,50');
        expect(estimated).toContain('Estimado');
        expect(estimated).toContain('Acepta tarjeta global');
        expect(estimated).toContain('Cobra IVA con tarjeta global');

        const missing = renderToStaticMarkup(
            <PaymentForm
                initial={{ monto: '10', moneda: 'USD', tipo_impuesto: 'exterior' }}
                initialPreview={{
                    status: 'missing_quote',
                    total_cents: 0,
                    total: '',
                    estimated: false,
                    missing_quote: 'oficial',
                }}
            />,
        );
        expect(missing).toContain('Sin cotización');
        expect(missing).not.toContain('$0');
    });

    it('Pagos agrupa activos, pausados y terminados y respeta Borrar', () => {
        const base = {
            amount: '$600.000,00',
            amount_cents: 60000000,
            currency: 'ARS',
            next_date: '2027-01-10',
            every_months: 1,
            frequency: 'Mensual',
            tax_type: 'local',
            variable_amount: false,
            payment_method_name: '',
            payment_method_archived: false,
            shared: false,
            share_numerator: 1,
            share_denominator: 1,
            trial_end_date: '',
            end_date: '',
        };
        const html = renderToStaticMarkup(
            <Payments
                status="Pago agregado."
                payments={[
                    {
                        ...base,
                        id: 1,
                        name: 'Alquiler',
                        status: 'active',
                        status_label: 'Activo',
                        charges_count: 0,
                        can_delete: true,
                        can_pause: true,
                        can_resume: false,
                        can_end: true,
                    },
                    {
                        ...base,
                        id: 2,
                        name: 'Gimnasio',
                        status: 'paused',
                        status_label: 'Pausado',
                        charges_count: 2,
                        can_delete: false,
                        can_pause: false,
                        can_resume: true,
                        can_end: true,
                    },
                    {
                        ...base,
                        id: 3,
                        name: 'Viejo',
                        status: 'ended',
                        status_label: 'Terminado',
                        charges_count: 0,
                        can_delete: true,
                        can_pause: false,
                        can_resume: false,
                        can_end: false,
                    },
                ]}
            />,
        );

        expect(html).toContain('Pagos');
        expect(html).toContain('Pago agregado.');
        expect(html).toContain('Activos');
        expect(html).toContain('Pausados');
        expect(html).toContain('Terminados');
        expect(html).toContain('Alquiler');
        expect(html).toContain('Gimnasio');
        expect(html).toContain('Viejo');
        expect(html).toContain('Pausar');
        expect(html).toContain('Reanudar');
        expect(html).toContain('Terminar');
        expect(html).toContain('Borrar');
        expect(html).toContain('No se puede borrar porque ya tiene cobros.');
        expect(html).toContain('/pagos/1/editar');
    });

    it('Editar pago precarga los datos y la vista previa', () => {
        const html = renderToStaticMarkup(
            <EditPayment
                payment={{
                    id: 7,
                    nombre: 'Alquiler',
                    monto: '600.000',
                    moneda: 'ARS',
                    proxima_fecha: '2027-01-10',
                    frecuencia: '1',
                    medio: '',
                    tipo_impuesto: 'local',
                    variable: false,
                    fin_prueba: '',
                    fecha_fin: '',
                    partes: '1',
                    propias: '1',
                    acepta_tarjeta_global: false,
                    cobra_iva_tarjeta_global: false,
                }}
                today="2026-12-27"
                preview={{ status: 'ok', total_cents: 60000000, total: '$600.000,00', estimated: true }}
                canDelete={false}
            />,
        );

        expect(html).toContain('Editar pago');
        expect(html).toContain('value="Alquiler"');
        expect(html).toContain('value="600.000"');
        expect(html).toContain('$600.000,00');
        expect(html).toContain('No se puede borrar porque ya tiene cobros.');
        expect(html).not.toContain('Borrar pago');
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
        expect(html).toContain('Ver pagos');
        expect(html).toContain('/pagos');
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
        expect(html).toContain('Tus datos');
        expect(html).toContain('Descargar mis datos');
        expect(html).toContain('/ajustes/datos');
        expect(html).toContain('data:import');
        expect(html).toContain('Atención');
    });

    it('Ajustes muestra avisos, dispositivos y preferencias', () => {
        const html = renderToStaticMarkup(
            <Settings
                passkeys={[]}
                notifyDays={5}
                notifyTime="08:30"
                vapidPublicKey="clave-publica"
                pushSubscriptions={[{ id: 9, name: 'iPhone', created_at: '2026-12-27T12:00:00Z' }]}
            />,
        );

        expect(html).toContain('Avisos');
        expect(html).toContain('Activar avisos');
        expect(html).toContain('Enviar prueba');
        expect(html).toContain('iPhone');
        expect(html).toContain('Quitar iPhone');
        expect(html).toContain('Desde 27/12/2026');
        expect(html).toContain('Días de anticipación');
        expect(html).toContain('value="5"');
        expect(html).toContain('Hora');
        expect(html).toContain('value="08:30"');
        expect(html).toContain('Guardar avisos');
        expect(html).not.toContain('Todavía no hay dispositivos con avisos.');
    });

    it('Ajustes sin dispositivos explica cómo activar los avisos', () => {
        const html = renderToStaticMarkup(<Settings passkeys={[]} />);

        expect(html).toContain('Todavía no hay dispositivos con avisos.');
        expect(html).toContain('Activar avisos');
        expect(html).toContain('Enviar prueba');
        expect(html).toContain('go run . push:keys');
    });

    it('Ajustes muestra percepciones del año con posible devolución en ARCA', () => {
        const html = renderToStaticMarkup(
            <Settings
                passkeys={[]}
                hasRecoveryCode
                percepciones={[
                    {
                        year: 2027,
                        total_cents: 993000,
                        total: '$9.930,00',
                        charges: [
                            {
                                charge_id: 4,
                                payment_id: 2,
                                payment_name: 'Streaming',
                                paid_on: '2027-01-05',
                                due_date: '2026-12-20',
                                amount_cents: 993000,
                                amount: '$9.930,00',
                            },
                        ],
                    },
                ]}
            />,
        );

        expect(html).toContain('Percepciones de Ganancias');
        expect(html).toContain('2027');
        expect(html).toContain('$9.930,00');
        expect(html).toContain('Streaming');
        expect(html).toContain('Pagado el 05/01/2027');
        expect(html).toContain('Posible devolución');
        expect(html).toContain('ARCA');
        expect(html).toContain('Los estimados no suman');
    });

    it('Detalle muestra la comparación con actual, más barata, ahorro, cotizaciones y aclaraciones', () => {
        const html = renderToStaticMarkup(
            <PaymentDetail
                payment={{
                    id: 7,
                    name: 'Streaming',
                    amount: 'USD 10,00',
                    amount_cents: 1000,
                    currency: 'USD',
                    next_date: '2026-12-27',
                    next_state: 'due_today',
                    next_state_label: 'Vence hoy',
                    every_months: 1,
                    frequency: 'Mensual',
                    status: 'active',
                    status_label: 'Activo',
                    tax_type: 'exterior',
                    variable_amount: false,
                    shared: false,
                    share_numerator: 1,
                    share_denominator: 1,
                    payment_method_name: 'Visa',
                    payment_method_archived: false,
                    is_local_usd: false,
                    trial_end_date: '',
                    end_date: '',
                    card_due_date: '',
                }}
                comparison={{
                    current_key: 'local_ars',
                    current_label: 'Tarjeta local en pesos',
                    cheapest_key: 'local_usd',
                    cheapest_label: 'Tarjeta local con tus dólares',
                    savings_cents: 488400,
                    savings: '$4.884,00',
                    estimated: false,
                    options: [
                        {
                            key: 'local_ars',
                            label: 'Tarjeta local en pesos',
                            status: 'ok',
                            total_cents: 2532150,
                            total: '$25.321,50',
                            current: true,
                            cheapest: false,
                            estimated: false,
                            quotes: [
                                {
                                    house: 'oficial',
                                    label: 'Oficial',
                                    amount_cents: 165500,
                                    amount: '$1.655,00',
                                    date: '2026-12-27',
                                    available: true,
                                },
                            ],
                        },
                        {
                            key: 'local_usd',
                            label: 'Tarjeta local con tus dólares',
                            status: 'ok',
                            total_cents: 2043750,
                            total: '$20.437,50',
                            current: false,
                            cheapest: true,
                            estimated: false,
                            quotes: [
                                {
                                    house: 'bolsa',
                                    label: 'MEP',
                                    amount_cents: 166310,
                                    amount: '$1.663,10',
                                    date: '2026-12-27',
                                    available: true,
                                },
                            ],
                        },
                    ],
                }}
            />,
        );

        expect(html).toContain('Comparación');
        expect(html).toContain('$25.321,50');
        expect(html).toContain('$20.437,50');
        expect(html).toContain('Actual');
        expect(html).toContain('Más barata');
        expect(html).toContain('Ahorrás $4.884,00 si pagás con Tarjeta local con tus dólares.');
        expect(html).toContain('Oficial: $1.655,00 (27/12/2026)');
        expect(html).toContain('MEP: $1.663,10 (27/12/2026)');
        expect(html).toContain('Pagar con tus dólares requiere tenerlos.');
        expect(html).toContain('La percepción del 30 % puede ser recuperable.');
        expect(html).toContain('No se incluyen comisiones.');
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

    it('Pagos, detalle y edición no marcan ninguna sección del menú como actual', () => {
        const pagos = renderToStaticMarkup(<Payments payments={[]} />);

        expect(pagos).not.toContain('aria-current="page"');

        const detalle = renderToStaticMarkup(
            <PaymentDetail
                payment={{
                    id: 7,
                    name: 'Streaming',
                    amount: 'USD 10,00',
                    amount_cents: 1000,
                    currency: 'USD',
                    next_date: '2026-12-27',
                    next_state: 'due_today',
                    next_state_label: 'Vence hoy',
                    every_months: 1,
                    frequency: 'Mensual',
                    status: 'active',
                    status_label: 'Activo',
                    tax_type: 'exterior',
                    variable_amount: false,
                    shared: false,
                    share_numerator: 1,
                    share_denominator: 1,
                    payment_method_name: '',
                    payment_method_archived: false,
                    is_local_usd: false,
                    trial_end_date: '',
                    end_date: '',
                    card_due_date: '',
                }}
            />,
        );

        expect(detalle).not.toContain('aria-current="page"');

        const editar = renderToStaticMarkup(
            <EditPayment
                payment={{
                    id: 7,
                    nombre: 'Alquiler',
                    monto: '600.000',
                    moneda: 'ARS',
                    proxima_fecha: '2027-01-10',
                    frecuencia: '1',
                    medio: '',
                    tipo_impuesto: 'local',
                    variable: false,
                    fin_prueba: '',
                    fecha_fin: '',
                    partes: '1',
                    propias: '1',
                    acepta_tarjeta_global: false,
                    cobra_iva_tarjeta_global: false,
                }}
                today="2026-12-27"
            />,
        );

        expect(editar).not.toContain('aria-current="page"');
    });

    it('El contenido principal se puede enfocar desde el enlace de salto', () => {
        const html = renderToStaticMarkup(<Home />);

        expect(html).toContain('id="contenido" tabindex="-1"');
    });

    it('El error 404 se muestra en español', () => {
        const html = renderToStaticMarkup(<ErrorPage error={{ status: 404, message: 'Not Found' }} />);

        expect(html).toContain('Esta página no existe');
        expect(html).not.toContain('Not Found');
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
