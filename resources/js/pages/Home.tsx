import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { ButtonLink } from '../components/Button';
import EmptyState from '../components/EmptyState';
import Notice from '../components/Notice';
import { PaymentCalendar } from '../components/curve/payment-calendar/payment-calendar';
import type { CalendarCharge, CalendarPrice } from '../components/curve/payment-calendar/payment-calendar';
import { ReceiptIcon } from '../components/icons';
import AppLayout from '../layouts/AppLayout';
import { useOffline } from '../offline';

interface PriceView extends CalendarPrice {
    usd_paid_cents?: number;
    usd_paid?: string;
}

interface NextPaymentView {
    payment_id: number;
    charge_id?: number;
    name: string;
    due_date: string;
    date_label: string;
    state: string;
    state_label: string;
    price: PriceView;
}

interface MonthSummaryView {
    month: string;
    total_cents: number;
    total: string;
    estimated: boolean;
    usd_cents: number;
    usd: string;
    missing_quote: boolean;
    missing_quote_message: string;
}

interface PendingReviewView {
    count: number;
}

interface SavingsView {
    total_cents: number;
    total: string;
}

interface CalendarView {
    month: string;
    charges: CalendarCharge[];
    total_cents: number;
    total: string;
    estimated: boolean;
    missing_quote: boolean;
}

interface Props {
    today?: string;
    hasPayments?: boolean;
    nextPayment?: NextPaymentView | null;
    monthSummary?: MonthSummaryView | null;
    pendingReview?: PendingReviewView | null;
    calendar?: CalendarView | null;
    savings?: SavingsView | null;
    status?: string | null;
}

function PriceLabel({ price }: { price: PriceView }) {
    if (price.status !== 'ok') {
        return <span className="text-lg font-bold text-tinta">Sin cotización</span>;
    }
    return <span className="text-xl font-bold break-words text-tinta [overflow-wrap:anywhere]">{price.total}</span>;
}

export default function Home({
    today = '',
    hasPayments = false,
    nextPayment = null,
    monthSummary = null,
    pendingReview = null,
    calendar = null,
    savings = null,
    status = null,
}: Props) {
    const [navigating, setNavigating] = useState(false);
    const { offline } = useOffline();

    function changeMonth(next: string) {
        if (!calendar || next === calendar.month) {
            return;
        }
        setNavigating(true);
        router.get(
            '/',
            { mes: next },
            {
                only: ['calendar'],
                preserveState: true,
                preserveScroll: true,
                replace: true,
                onFinish: () => setNavigating(false),
            },
        );
    }

    if (!hasPayments || !calendar || !monthSummary || !today) {
        return (
            <AppLayout active="inicio">
                <div className="flex flex-col gap-6">
                    <header className="flex flex-col gap-1">
                        <p className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">
                            Tu calendario de pagos
                        </p>
                        <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Inicio</h1>
                    </header>

                    {status ? <Notice tone="success">{status}</Notice> : null}

                    <EmptyState
                        icon={<ReceiptIcon className="size-7" />}
                        title="Todavía no hay pagos"
                        description="Agregá tu primer pago fijo para ver cuánto falta este mes y cuánto sale con impuestos."
                        action={
                            <ButtonLink href="/agregar" disabled={offline}>
                                Agregar tu primer pago
                            </ButtonLink>
                        }
                    />
                </div>
            </AppLayout>
        );
    }

    return (
        <AppLayout active="inicio">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <p className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">
                        Tu calendario de pagos
                    </p>
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Inicio</h1>
                </header>

                {status ? <Notice tone="success">{status}</Notice> : null}

                <section aria-labelledby="proximo-pago" className="flex flex-col gap-2">
                    <h2 id="proximo-pago" className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">
                        Próximo pago
                    </h2>
                    {nextPayment ? (
                        <Link
                            href={`/pagos/${nextPayment.payment_id}`}
                            className="flex min-w-0 flex-wrap items-center justify-between gap-3 rounded-2xl border-2 border-tinta bg-acento p-4 hover:bg-acento/90 active:bg-acento/80 sm:p-5"
                            aria-label={`${nextPayment.name}. Vence ${nextPayment.date_label}. ${nextPayment.price.status === 'ok' ? nextPayment.price.total : 'Sin cotización'}. Abrir detalle.`}
                        >
                            <span className="min-w-0 flex-1">
                                <span className="block text-lg font-bold break-words text-tinta [overflow-wrap:anywhere]">
                                    {nextPayment.name}
                                </span>
                                <span className="mt-0.5 block text-base text-tinta">
                                    Vence {nextPayment.date_label}
                                </span>
                            </span>
                            <span className="flex shrink-0 flex-col items-end gap-1 text-right">
                                {nextPayment.price.status === 'ok' && nextPayment.price.estimated ? (
                                    <span className="rounded-full border border-tinta/40 bg-papel px-2 py-0.5 text-xs font-semibold text-tinta">
                                        Estimado
                                    </span>
                                ) : null}
                                <PriceLabel price={nextPayment.price} />
                            </span>
                        </Link>
                    ) : (
                        <p className="rounded-2xl border-2 border-borde bg-papel p-4 text-base text-tinta-suave">
                            No hay próximos cobros.
                        </p>
                    )}
                </section>

                <section
                    aria-labelledby="falta-este-mes"
                    className="flex flex-col gap-2 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <h2 id="falta-este-mes" className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">
                        Falta este mes
                    </h2>
                    <div className="flex flex-wrap items-baseline gap-2">
                        <p className="text-3xl font-bold tracking-tight break-words text-tinta [overflow-wrap:anywhere]">
                            {monthSummary.total || (monthSummary.missing_quote ? 'Sin cotización' : '$0,00')}
                        </p>
                        {monthSummary.estimated ? (
                            <span className="rounded-full border border-tinta/40 bg-papel px-2 py-0.5 text-xs font-semibold text-tinta">
                                Estimado
                            </span>
                        ) : null}
                    </div>
                    {monthSummary.usd ? <p className="text-sm text-tinta-suave">Incluye {monthSummary.usd}</p> : null}
                    {monthSummary.missing_quote ? (
                        <Notice tone="warning" title="Falta una cotización">
                            {monthSummary.missing_quote_message || 'El total está incompleto.'}
                        </Notice>
                    ) : null}
                </section>

                {savings && savings.total_cents > 0 ? (
                    <Link
                        href="/pagos"
                        aria-label={`Ahorro posible este mes: ${savings.total}. Ver pagos.`}
                        className="flex min-w-0 items-center justify-between gap-3 rounded-2xl border-2 border-borde bg-papel px-4 py-3 hover:bg-tinta/5 active:bg-tinta/10"
                    >
                        <span className="min-w-0 text-base break-words text-tinta [overflow-wrap:anywhere]">
                            Ahorro posible este mes: <strong className="font-bold">{savings.total}</strong>
                        </span>
                        <span aria-hidden="true" className="shrink-0 text-xl font-bold text-tinta">
                            →
                        </span>
                    </Link>
                ) : null}

                {pendingReview && pendingReview.count > 0 ? (
                    <Link
                        href="/pagos#por-confirmar"
                        className="flex min-w-0 items-center justify-between gap-3 rounded-2xl border-2 border-alerta/60 bg-papel p-4 hover:bg-tinta/5 active:bg-tinta/10 sm:p-5"
                    >
                        <span className="min-w-0">
                            <span className="block text-sm font-semibold tracking-wide text-alerta uppercase">
                                Por confirmar
                            </span>
                            <span className="mt-0.5 block text-base font-bold text-tinta">
                                {pendingReview.count === 1
                                    ? '1 cobro sin confirmar'
                                    : `${pendingReview.count} cobros sin confirmar`}
                            </span>
                            <span className="mt-0.5 block text-sm text-tinta-suave">
                                Revisalos en Pagos. La lista incluye los de meses anteriores.
                            </span>
                        </span>
                        <span aria-hidden="true" className="shrink-0 text-xl font-bold text-tinta">
                            →
                        </span>
                    </Link>
                ) : null}

                <section aria-labelledby="calendario" className="flex flex-col gap-3">
                    <h2 id="calendario" className="text-lg font-bold text-tinta">
                        Calendario
                    </h2>
                    <PaymentCalendar
                        charges={calendar.charges}
                        month={calendar.month}
                        today={today}
                        onMonthChange={changeMonth}
                        navigating={navigating}
                    />
                </section>
            </div>
        </AppLayout>
    );
}
