import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { PaymentCalendar } from '../components/curve/payment-calendar/payment-calendar';
import type { CalendarCharge } from '../components/curve/payment-calendar/payment-calendar';
import Home from '../pages/Home';

function charge(overrides: Partial<CalendarCharge>): CalendarCharge {
    return {
        id: 'c-1',
        payment_id: 1,
        charge_id: 1,
        name: 'Alquiler',
        due_date: '2026-12-10',
        state: 'overdue',
        state_label: 'Por confirmar',
        status: 'pending',
        price: {
            status: 'ok',
            total_cents: 60000000,
            total: '$600.000,00',
            estimated: false,
        },
        ...overrides,
    };
}

describe('Inicio', () => {
    it('sin datos muestra una sola acción: Agregar tu primer pago', () => {
        const html = renderToStaticMarkup(<Home />);
        expect(html).toContain('Todavía no hay pagos');
        expect(html).toContain('Agregar tu primer pago');
        expect(html).not.toContain('Falta este mes');
        expect(html.match(/href="\/agregar"/g)).toHaveLength(2); // main action + bottom nav
    });

    it('muestra próximo pago, total con USD, estimado, por confirmar y calendario', () => {
        const html = renderToStaticMarkup(
            <Home
                today="2026-12-27"
                hasPayments
                nextPayment={{
                    payment_id: 7,
                    name: 'Alquiler',
                    due_date: '2026-12-28',
                    date_label: 'mañana',
                    state: 'upcoming',
                    state_label: 'Próximo',
                    price: { status: 'ok', total_cents: 60000000, total: '$600.000,00', estimated: false },
                }}
                monthSummary={{
                    month: '2026-12',
                    total_cents: 63554025,
                    total: '$635.540,25',
                    estimated: true,
                    usd_cents: 500,
                    usd: 'USD 5,00',
                    missing_quote: false,
                    missing_quote_message: '',
                }}
                pendingReview={{ count: 2 }}
                calendar={{
                    month: '2026-12',
                    charges: [
                        charge({ id: 'c-1', charge_id: 1, name: 'Alquiler', due_date: '2026-12-10' }),
                        charge({
                            id: 'c-2',
                            charge_id: 2,
                            name: 'Internet',
                            due_date: '2026-12-10',
                            state: 'paid',
                            state_label: 'Pagado',
                            status: 'paid',
                            price: { status: 'ok', total_cents: 1000000, total: '$10.000,00', estimated: false },
                        }),
                    ],
                    total_cents: 60000000,
                    total: '$600.000,00',
                    estimated: false,
                    missing_quote: false,
                }}
            />,
        );

        expect(html).toContain('Próximo pago');
        expect(html).toContain('Alquiler');
        expect(html).toContain('Vence mañana');
        expect(html).toContain('$600.000,00');
        expect(html).toContain('Falta este mes');
        expect(html).toContain('$635.540,25');
        expect(html).toContain('Estimado');
        expect(html).toContain('Incluye USD 5,00');
        expect(html).toContain('Por confirmar');
        expect(html).toContain('2 cobros sin confirmar');
        expect(html).toContain('La lista incluye los de meses anteriores.');
        expect(html).toContain('Calendario');
        expect(html).toContain('href="/pagos/7"');
    });

    it('muestra el ahorro posible solo cuando es mayor que cero y enlaza a pagos', () => {
        const base = {
            today: '2026-12-27',
            hasPayments: true,
            nextPayment: null,
            monthSummary: {
                month: '2026-12',
                total_cents: 2532150,
                total: '$25.321,50',
                estimated: true,
                usd_cents: 1000,
                usd: 'USD 10,00',
                missing_quote: false,
                missing_quote_message: '',
            },
            pendingReview: { count: 0 },
            calendar: {
                month: '2026-12',
                charges: [],
                total_cents: 0,
                total: '$0,00',
                estimated: false,
                missing_quote: false,
            },
        };
        const withSavings = renderToStaticMarkup(
            <Home {...base} savings={{ total_cents: 488400, total: '$4.884,00' }} />,
        );
        expect(withSavings).toContain('Ahorro posible este mes');
        expect(withSavings).toContain('$4.884,00');
        expect(withSavings).toContain('href="/pagos"');

        const withoutSavings = renderToStaticMarkup(<Home {...base} savings={{ total_cents: 0, total: '$0,00' }} />);
        expect(withoutSavings).not.toContain('Ahorro posible este mes');
    });

    it('muestra aviso cuando falta una cotización y no escribe $0', () => {
        const html = renderToStaticMarkup(
            <Home
                today="2026-12-27"
                hasPayments
                nextPayment={null}
                monthSummary={{
                    month: '2026-12',
                    total_cents: 0,
                    total: '',
                    estimated: false,
                    usd_cents: 0,
                    usd: '',
                    missing_quote: true,
                    missing_quote_message: 'Falta la cotización del dólar oficial. El total está incompleto.',
                }}
                pendingReview={{ count: 0 }}
                calendar={{
                    month: '2026-12',
                    charges: [
                        charge({
                            state: 'due_today',
                            state_label: 'Vence hoy',
                            due_date: '2026-12-27',
                            price: {
                                status: 'missing_quote',
                                total_cents: 0,
                                total: '',
                                estimated: true,
                                missing_quote: 'oficial',
                            },
                        }),
                    ],
                    total_cents: 0,
                    total: '',
                    estimated: true,
                    missing_quote: true,
                }}
            />,
        );

        expect(html).toContain('Falta una cotización');
        expect(html).toContain('Falta la cotización del dólar oficial. El total está incompleto.');
        expect(html).toContain('Sin cotización');
        expect(html).not.toContain('$0,00');
    });
});

describe('Payment calendar de Curve UI adaptado', () => {
    const today = '2026-12-27';

    it('usa el estado del servidor: un vencido es Por confirmar y nunca Pagado', () => {
        const html = renderToStaticMarkup(
            <PaymentCalendar
                month="2026-12"
                today={today}
                onMonthChange={() => {}}
                charges={[
                    charge({
                        id: 'c-1',
                        charge_id: 1,
                        name: 'Alquiler',
                        due_date: '2026-12-10',
                    }),
                ]}
            />,
        );

        expect(html).toContain('data-state="overdue"');
        expect(html).toContain('Por confirmar');
        expect(html).toContain('Alquiler: $600.000,00, Por confirmar');
        expect(html).toContain('aria-label="Mes anterior"');
        expect(html).toContain('aria-label="Mes siguiente"');
        expect(html).toContain('Calendario de cobros de diciembre de 2026');
        expect(html).toContain('aria-current="date"');
        expect(html).toContain('href="/pagos/1"');
        expect(html).not.toContain('Pagado');
        expect(html).not.toContain('paid');
    });

    it('muestra los meses de 28, 30 y 31 días y la cantidad en días con varios cobros', () => {
        const day = '2027-02-10';
        const many = Array.from({ length: 6 }, (_, index) =>
            charge({
                id: `c-${index + 1}`,
                charge_id: index + 1,
                payment_id: index + 1,
                name: `Pago ${index + 1}`,
                due_date: day,
                state: 'upcoming',
                state_label: 'Próximo',
            }),
        );

        for (const [month, days] of [
            ['2027-02', 28],
            ['2027-04', 30],
            ['2027-01', 31],
        ] as const) {
            const html = renderToStaticMarkup(
                <PaymentCalendar
                    month={month}
                    today={today}
                    onMonthChange={() => {}}
                    charges={month === '2027-02' ? many : []}
                />,
            );
            expect(html.match(new RegExp(`data-day="${month}-\\d\\d"`, 'g'))).toHaveLength(days);
            if (month === '2027-02') {
                expect(html).toContain('6 cobros');
                expect(html).toContain('miércoles, 10 de febrero');
                expect(html).toContain('>6</span>');
            }
        }
    });

    it('formatea montos en ARS es-AR y escribe los textos de lector en español', () => {
        const html = renderToStaticMarkup(
            <PaymentCalendar
                month="2026-12"
                today={today}
                onMonthChange={() => {}}
                charges={[
                    charge({
                        id: 'c-1',
                        charge_id: 1,
                        due_date: '2026-12-08',
                        state: 'upcoming',
                        state_label: 'Próximo',
                    }),
                ]}
            />,
        );

        expect(html).toContain('$600.000,00');
        expect(html).toContain('lun');
        expect(html).toContain('mié');
        expect(html).toContain('sáb');
        expect(html).not.toMatch(/Previous month|Next month|Paid|Due|failed|Show the month/i);
    });
});
