import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import Button, { ButtonLink } from '../components/Button';
import Field from '../components/Field';
import Notice from '../components/Notice';
import { useOffline } from '../offline';
import AppLayout from '../layouts/AppLayout';

export interface PriceView {
    status: 'ok' | 'missing_quote';
    total_cents: number;
    total: string;
    estimated: boolean;
    missing_quote?: string;
    base_cents?: number;
    base?: string;
    iva_cents?: number;
    iva?: string;
    iibb_cents?: number;
    iibb?: string;
    ganancias_cents?: number;
    ganancias?: string;
    taxes_cents?: number;
    taxes?: string;
    usd_paid_cents?: number;
    usd_paid?: string;
}

interface PayDefaults {
    fecha_pago: string;
    importe: string;
    usd: string;
    impuestos: string;
    ganancias: string;
    vencimiento?: string;
}

interface ChargeItem {
    id: number;
    due_date: string;
    state: string;
    state_label: string;
    status: string;
    is_local_usd: boolean;
    method_name: string;
    price: PriceView;
    estimated_total_cents: number;
    estimated_total: string;
    paid_total_cents: number;
    paid_total: string;
    paid_usd_cents: number;
    paid_usd: string;
    paid_taxes_cents: number;
    paid_taxes: string;
    paid_on: string;
    omitted_on: string;
    difference_cents: number;
    difference: string;
    rates?: { iva: string; iibb: string; ganancias: string };
    quotes?: { oficial: string; mep: string; cripto: string };
    can_pay: boolean;
    can_omit: boolean;
    can_undo: boolean;
    defaults: PayDefaults;
}

interface PaymentDetailData {
    id: number;
    name: string;
    amount: string;
    amount_cents: number;
    currency: string;
    next_date: string;
    next_state: string;
    next_state_label: string;
    every_months: number;
    frequency: string;
    status: string;
    status_label: string;
    tax_type: string;
    variable_amount: boolean;
    shared: boolean;
    share_numerator: number;
    share_denominator: number;
    payment_method_name: string;
    payment_method_archived: boolean;
    is_local_usd: boolean;
    trial_end_date: string;
    end_date: string;
    card_due_date: string;
}

interface AdvanceView {
    due_date: string;
    price: PriceView;
    is_local_usd: boolean;
    defaults: PayDefaults;
}

interface ComparisonQuote {
    house: string;
    label: string;
    amount_cents: number;
    amount: string;
    date: string;
    available: boolean;
}

interface ComparisonOption {
    key: string;
    label: string;
    status: 'ok' | 'missing_quote';
    missing_quote?: string;
    total_cents: number;
    total: string;
    current: boolean;
    cheapest: boolean;
    estimated: boolean;
    quotes: ComparisonQuote[];
}

interface ComparisonView {
    current_key: string;
    current_label: string;
    cheapest_key?: string;
    cheapest_label?: string;
    savings_cents: number;
    savings: string;
    estimated: boolean;
    options: ComparisonOption[];
}

interface Props {
    payment: PaymentDetailData;
    price?: PriceView;
    nextDate?: string;
    cardDueDate?: string;
    pending?: ChargeItem[];
    advance?: AdvanceView | null;
    history?: ChargeItem[];
    today?: string;
    comparison?: ComparisonView | null;
    status?: string | null;
    errors?: Record<string, string>;
}

function formatDate(value: string) {
    if (!value) {
        return '';
    }
    const [year, month, day] = value.split('-');
    if (!year || !month || !day) {
        return value;
    }
    return `${day}/${month}/${year}`;
}

function PriceSummary({ price, showBreakdown = true }: { price: PriceView; showBreakdown?: boolean }) {
    return (
        <div className="flex flex-col gap-2">
            {price.status === 'missing_quote' ? (
                <p className="text-xl font-bold text-tinta">Sin cotización</p>
            ) : (
                <div className="flex flex-wrap items-baseline gap-2">
                    <p className="text-2xl font-bold break-words text-tinta [overflow-wrap:anywhere]">{price.total}</p>
                    {price.estimated ? (
                        <span className="rounded-full border border-tinta/40 bg-papel px-2 py-0.5 text-xs font-semibold text-tinta">
                            Estimado
                        </span>
                    ) : null}
                </div>
            )}
            {showBreakdown && price.status === 'ok' ? (
                <dl className="grid grid-cols-1 gap-1 text-sm text-tinta-suave sm:grid-cols-2">
                    <div className="flex justify-between gap-2">
                        <dt>Base</dt>
                        <dd>{price.base}</dd>
                    </div>
                    <div className="flex justify-between gap-2">
                        <dt>IVA</dt>
                        <dd>{price.iva}</dd>
                    </div>
                    <div className="flex justify-between gap-2">
                        <dt>Ingresos Brutos</dt>
                        <dd>{price.iibb}</dd>
                    </div>
                    <div className="flex justify-between gap-2">
                        <dt>Ganancias</dt>
                        <dd>{price.ganancias}</dd>
                    </div>
                    {price.usd_paid_cents ? (
                        <div className="flex justify-between gap-2">
                            <dt>Dólares</dt>
                            <dd>{price.usd_paid}</dd>
                        </div>
                    ) : null}
                </dl>
            ) : null}
        </div>
    );
}

interface PayFormProps {
    action: string;
    isLocalUSD: boolean;
    defaults: PayDefaults;
    submitLabel: string;
    busyOmit?: boolean;
    onOmit?: () => void;
    showOmit?: boolean;
    advanceDue?: string;
}

function PayForm({ action, isLocalUSD, defaults, submitLabel, showOmit, onOmit, busyOmit }: PayFormProps) {
    const { offline } = useOffline();
    const form = useForm({
        fecha_pago: defaults.fecha_pago,
        importe: defaults.importe,
        usd: defaults.usd,
        impuestos: defaults.impuestos,
        ganancias: defaults.ganancias,
        vencimiento: defaults.vencimiento ?? '',
    });

    function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (offline) {
            return;
        }
        form.post(action, { preserveScroll: true });
    }

    const cobroError = (form.errors as Record<string, string | undefined>).cobro;
    const vencimientoError = (form.errors as Record<string, string | undefined>).vencimiento;

    return (
        <form className="flex flex-col gap-3" onSubmit={handleSubmit} noValidate>
            {cobroError ? <Notice tone="error">{cobroError}</Notice> : null}
            {vencimientoError ? <Notice tone="error">{vencimientoError}</Notice> : null}
            {defaults.vencimiento ? (
                <input type="hidden" name="vencimiento" value={form.data.vencimiento} readOnly />
            ) : null}

            <Field
                label="Fecha de pago"
                name="fecha_pago"
                type="date"
                value={form.data.fecha_pago}
                onChange={(event) => form.setData('fecha_pago', event.target.value)}
                error={form.errors.fecha_pago}
            />

            {isLocalUSD ? (
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    <Field
                        label="Dólares pagados"
                        name="usd"
                        inputMode="decimal"
                        value={form.data.usd}
                        onChange={(event) => form.setData('usd', event.target.value)}
                        error={form.errors.usd}
                    />
                    <Field
                        label="Pesos por impuestos"
                        name="impuestos"
                        inputMode="decimal"
                        value={form.data.impuestos}
                        onChange={(event) => form.setData('impuestos', event.target.value)}
                        error={form.errors.impuestos}
                    />
                </div>
            ) : (
                <Field
                    label="Importe pagado"
                    name="importe"
                    inputMode="decimal"
                    hint="Podés aceptar el estimado o corregirlo."
                    value={form.data.importe}
                    onChange={(event) => form.setData('importe', event.target.value)}
                    error={form.errors.importe}
                />
            )}

            <Field
                label="Percepción de Ganancias"
                name="ganancias"
                inputMode="decimal"
                hint="Con el valor estimado. Podés corregirla."
                value={form.data.ganancias}
                onChange={(event) => form.setData('ganancias', event.target.value)}
                error={form.errors.ganancias}
            />

            <div className="flex flex-col gap-2 sm:flex-row">
                <Button type="submit" className="flex-1" disabled={form.processing || offline}>
                    {form.processing ? 'Guardando…' : submitLabel}
                </Button>
                {showOmit && onOmit ? (
                    <Button
                        type="button"
                        variant="secondary"
                        className="flex-1"
                        onClick={onOmit}
                        disabled={busyOmit || form.processing || offline}
                    >
                        {busyOmit ? 'Omitiendo…' : 'Omitir'}
                    </Button>
                ) : null}
            </div>
            {offline ? (
                <p className="text-sm text-tinta-suave">Sin conexión. Para confirmar o cambiar, volvé a conectarte.</p>
            ) : null}
        </form>
    );
}

function PendingCharge({ paymentId, item }: { paymentId: number; item: ChargeItem }) {
    const [busy, setBusy] = useState(false);
    const { offline } = useOffline();

    function omit() {
        if (offline) {
            return;
        }
        setBusy(true);
        router.post(
            `/pagos/${paymentId}/cobros/${item.id}/omitido`,
            {},
            { preserveScroll: true, onFinish: () => setBusy(false) },
        );
    }

    return (
        <li className="flex min-w-0 flex-col gap-3 rounded-2xl border-2 border-borde bg-papel p-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="min-w-0">
                    <p className="text-sm font-semibold text-tinta-suave">Vence el {formatDate(item.due_date)}</p>
                    <p className="text-lg font-bold text-tinta">
                        {item.state === 'due_today'
                            ? 'Vence hoy'
                            : item.state === 'overdue'
                              ? 'Por confirmar'
                              : 'Próximo'}
                    </p>
                </div>
                <span className="shrink-0 rounded-full border border-borde px-2 py-0.5 text-xs font-semibold text-tinta-suave">
                    {item.state_label}
                </span>
            </div>

            <PriceSummary price={item.price} />

            {item.can_pay ? (
                <PayForm
                    action={`/pagos/${paymentId}/cobros/${item.id}/pagado`}
                    isLocalUSD={item.is_local_usd}
                    defaults={item.defaults}
                    submitLabel="Pagado"
                    showOmit={item.can_omit}
                    onOmit={omit}
                    busyOmit={busy}
                />
            ) : null}
        </li>
    );
}

function HistoryCharge({ paymentId, item }: { paymentId: number; item: ChargeItem }) {
    const [confirming, setConfirming] = useState(false);
    const [busy, setBusy] = useState(false);
    const { offline } = useOffline();

    function undo() {
        if (offline) {
            return;
        }
        setBusy(true);
        router.delete(`/pagos/${paymentId}/cobros/${item.id}/estado`, {
            preserveScroll: true,
            onFinish: () => {
                setBusy(false);
                setConfirming(false);
            },
        });
    }

    return (
        <li className="flex min-w-0 flex-col gap-3 rounded-2xl border-2 border-borde bg-papel p-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="min-w-0">
                    <p className="text-sm font-semibold text-tinta-suave">Vencía el {formatDate(item.due_date)}</p>
                    <p className="text-lg font-bold text-tinta">{item.status === 'paid' ? 'Pagado' : 'Omitido'}</p>
                </div>
                <span className="shrink-0 rounded-full border border-borde px-2 py-0.5 text-xs font-semibold text-tinta-suave">
                    {item.state_label}
                </span>
            </div>

            {item.status === 'paid' ? (
                <div className="flex flex-col gap-2">
                    <p className="text-2xl font-bold break-words text-tinta [overflow-wrap:anywhere]">
                        {item.paid_total}
                    </p>
                    <dl className="grid grid-cols-1 gap-1 text-sm text-tinta-suave">
                        {item.paid_on ? (
                            <div className="flex justify-between gap-2">
                                <dt>Pagado el</dt>
                                <dd>{formatDate(item.paid_on)}</dd>
                            </div>
                        ) : null}
                        <div className="flex justify-between gap-2">
                            <dt>Estimado</dt>
                            <dd>{item.estimated_total}</dd>
                        </div>
                        <div className="flex justify-between gap-2">
                            <dt>Diferencia</dt>
                            <dd className={item.difference_cents === 0 ? '' : 'font-semibold text-tinta'}>
                                {item.difference}
                            </dd>
                        </div>
                        {item.is_local_usd ? (
                            <>
                                <div className="flex justify-between gap-2">
                                    <dt>Dólares</dt>
                                    <dd>{item.paid_usd}</dd>
                                </div>
                                <div className="flex justify-between gap-2">
                                    <dt>Impuestos</dt>
                                    <dd>{item.paid_taxes}</dd>
                                </div>
                            </>
                        ) : null}
                        {item.method_name ? (
                            <div className="flex justify-between gap-2">
                                <dt>Medio</dt>
                                <dd>{item.method_name}</dd>
                            </div>
                        ) : null}
                    </dl>
                    <details className="rounded-xl border-2 border-borde p-3">
                        <summary className="cursor-pointer text-sm font-semibold text-tinta">Desglose</summary>
                        <div className="mt-2">
                            <PriceSummary price={item.price} />
                        </div>
                        {item.rates ? (
                            <p className="mt-2 text-sm text-tinta-suave">
                                IVA {item.rates.iva} % · IIBB {item.rates.iibb} % · Ganancias {item.rates.ganancias} %
                            </p>
                        ) : null}
                    </details>
                </div>
            ) : (
                <p className="text-sm text-tinta-suave">
                    {item.omitted_on ? `Omitido el ${formatDate(item.omitted_on)}.` : 'No se cobró.'}
                </p>
            )}

            {confirming ? (
                <div className="flex flex-col gap-3 rounded-xl border-2 border-borde bg-papel p-3">
                    <p className="text-sm text-tinta">¿Volver a pendiente este cobro?</p>
                    <div className="flex flex-col gap-2 sm:flex-row">
                        <Button variant="secondary" onClick={undo} disabled={busy || offline}>
                            {busy ? 'Deshaciendo…' : 'Sí, deshacer'}
                        </Button>
                        <Button variant="secondary" onClick={() => setConfirming(false)} disabled={busy}>
                            Cancelar
                        </Button>
                    </div>
                </div>
            ) : (
                <Button variant="secondary" onClick={() => setConfirming(true)} disabled={offline}>
                    Deshacer
                </Button>
            )}
        </li>
    );
}

function ComparisonSection({ comparison }: { comparison: ComparisonView }) {
    return (
        <section
            aria-labelledby="detalle-comparacion"
            className="flex flex-col gap-3 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
        >
            <div className="flex flex-col gap-1">
                <h2 id="detalle-comparacion" className="text-lg font-bold text-tinta">
                    Comparación
                </h2>
                <p className="text-sm text-tinta-suave">Cuánto sale según cómo pagues el saldo en dólares.</p>
            </div>

            <ul className="flex flex-col gap-2">
                {comparison.options.map((option) => (
                    <li
                        key={option.key}
                        className={[
                            'flex flex-col gap-1 rounded-xl border-2 p-3',
                            option.cheapest ? 'border-tinta bg-acento/20' : 'border-borde',
                        ].join(' ')}
                    >
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <p className="min-w-0 flex-1 text-base font-semibold break-words text-tinta [overflow-wrap:anywhere]">
                                {option.label}
                            </p>
                            <div className="flex flex-wrap items-center gap-1.5">
                                {option.current ? (
                                    <span className="rounded-full border border-tinta/40 bg-papel px-2 py-0.5 text-xs font-semibold text-tinta">
                                        Actual
                                    </span>
                                ) : null}
                                {option.cheapest ? (
                                    <span className="rounded-full border border-tinta/40 bg-papel px-2 py-0.5 text-xs font-semibold text-tinta">
                                        Más barata
                                    </span>
                                ) : null}
                                {option.estimated ? (
                                    <span className="rounded-full border border-tinta/40 bg-papel px-2 py-0.5 text-xs font-semibold text-tinta">
                                        Estimado
                                    </span>
                                ) : null}
                            </div>
                        </div>
                        <p className="text-xl font-bold break-words text-tinta [overflow-wrap:anywhere]">
                            {option.status === 'ok' ? option.total : 'Sin cotización'}
                        </p>
                        <ul className="flex flex-col gap-0.5 text-sm text-tinta-suave">
                            {option.quotes.map((quote) => (
                                <li key={`${option.key}-${quote.house}`}>
                                    {quote.available
                                        ? `${quote.label}: ${quote.amount} (${formatDate(quote.date)})`
                                        : `${quote.label}: sin cotización`}
                                </li>
                            ))}
                        </ul>
                    </li>
                ))}
            </ul>

            {comparison.savings_cents > 0 && comparison.cheapest_label ? (
                <p className="text-base font-semibold text-tinta">
                    Ahorrás {comparison.savings} si pagás con {comparison.cheapest_label}.
                </p>
            ) : comparison.cheapest_label ? (
                <p className="text-base text-tinta">No hay una forma más barata disponible.</p>
            ) : null}

            {comparison.estimated ? (
                <p className="text-sm text-tinta-suave">
                    Como no sabemos cómo pagás, comparamos contra pagar en pesos y el cálculo es estimado.
                </p>
            ) : null}

            <ul className="flex list-disc flex-col gap-1 pl-5 text-sm text-tinta-suave">
                <li>Pagar con tus dólares requiere tenerlos.</li>
                <li>La percepción del 30 % puede ser recuperable.</li>
                <li>No se incluyen comisiones.</li>
            </ul>
        </section>
    );
}

export default function PaymentDetail({
    payment,
    price = { status: 'missing_quote', total_cents: 0, total: '', estimated: false },
    nextDate = '',
    cardDueDate = '',
    pending = [],
    advance = null,
    history = [],
    status = null,
    comparison = null,
    errors,
}: Props) {
    const pageError = errors?.cobro;
    const { offline } = useOffline();

    return (
        <AppLayout active="inicio">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <Link href="/pagos" className="text-sm font-semibold text-tinta-suave underline">
                        Volver a pagos
                    </Link>
                    <p className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">Detalle del pago</p>
                    <h1 className="text-2xl font-bold tracking-tight break-words text-tinta sm:text-3xl [overflow-wrap:anywhere]">
                        {payment.name}
                    </h1>
                    <div className="flex flex-wrap items-center gap-2">
                        <p className="text-lg font-semibold text-tinta">{payment.amount}</p>
                        <span className="rounded-full border border-borde px-2 py-0.5 text-xs font-semibold text-tinta-suave">
                            {payment.status_label}
                        </span>
                    </div>
                </header>

                {status ? <Notice tone="success">{status}</Notice> : null}
                {pageError ? <Notice tone="error">{pageError}</Notice> : null}

                <section
                    aria-labelledby="detalle-precio"
                    className="flex flex-col gap-2 rounded-2xl border-2 border-borde bg-acento/20 p-4 sm:p-5"
                >
                    <h2 id="detalle-precio" className="text-sm font-semibold text-tinta-suave">
                        Precio final
                    </h2>
                    <PriceSummary price={price} />
                </section>

                {comparison ? <ComparisonSection comparison={comparison} /> : null}

                <section
                    aria-labelledby="detalle-datos"
                    className="flex flex-col gap-3 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <h2 id="detalle-datos" className="text-lg font-bold text-tinta">
                        Datos
                    </h2>
                    <dl className="grid grid-cols-1 gap-2 text-sm text-tinta-suave">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <dt className="font-semibold text-tinta">Próxima fecha</dt>
                            <dd>
                                {nextDate ? (
                                    <>
                                        <time dateTime={nextDate}>{formatDate(nextDate)}</time>
                                        {payment.next_state_label ? (
                                            <span className="ml-2 rounded-full border border-borde px-2 py-0.5 text-xs font-semibold">
                                                {payment.next_state_label}
                                            </span>
                                        ) : null}
                                    </>
                                ) : (
                                    'Sin próximas fechas'
                                )}
                            </dd>
                        </div>
                        {cardDueDate ? (
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <dt className="font-semibold text-tinta">Vencimiento del resumen</dt>
                                <dd>
                                    <time dateTime={cardDueDate}>{formatDate(cardDueDate)}</time>
                                </dd>
                            </div>
                        ) : null}
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <dt className="font-semibold text-tinta">Frecuencia</dt>
                            <dd>{payment.frequency}</dd>
                        </div>
                        {payment.payment_method_name ? (
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <dt className="font-semibold text-tinta">Medio</dt>
                                <dd className="break-words [overflow-wrap:anywhere]">
                                    {payment.payment_method_name}
                                    {payment.payment_method_archived ? ' (archivado)' : ''}
                                </dd>
                            </div>
                        ) : null}
                        {payment.shared ? (
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <dt className="font-semibold text-tinta">Partes</dt>
                                <dd>
                                    {payment.share_numerator} de {payment.share_denominator}
                                </dd>
                            </div>
                        ) : null}
                        {payment.variable_amount ? (
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <dt className="font-semibold text-tinta">Monto</dt>
                                <dd>variable</dd>
                            </div>
                        ) : null}
                        {payment.trial_end_date ? (
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <dt className="font-semibold text-tinta">Fin de prueba</dt>
                                <dd>{formatDate(payment.trial_end_date)}</dd>
                            </div>
                        ) : null}
                        {payment.end_date ? (
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <dt className="font-semibold text-tinta">Termina</dt>
                                <dd>{formatDate(payment.end_date)}</dd>
                            </div>
                        ) : null}
                    </dl>

                    <div className="flex flex-wrap gap-2">
                        <ButtonLink
                            href={`/pagos/${payment.id}/editar`}
                            variant="secondary"
                            className="flex-1"
                            disabled={offline}
                        >
                            Editar
                        </ButtonLink>
                    </div>
                </section>

                <section aria-labelledby="detalle-por-confirmar" className="flex flex-col gap-3">
                    <h2 id="detalle-por-confirmar" className="text-lg font-bold text-tinta">
                        Por confirmar
                    </h2>
                    {pending.length === 0 ? (
                        <p className="text-sm text-tinta-suave">No hay cobros por confirmar.</p>
                    ) : (
                        <ul className="flex flex-col gap-3">
                            {pending.map((item) => (
                                <PendingCharge key={item.id} paymentId={payment.id} item={item} />
                            ))}
                        </ul>
                    )}
                </section>

                {advance ? (
                    <section
                        aria-labelledby="detalle-adelantado"
                        className="flex flex-col gap-3 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                    >
                        <div className="flex flex-col gap-1">
                            <h2 id="detalle-adelantado" className="text-lg font-bold text-tinta">
                                Próximo cobro
                            </h2>
                            <p className="text-sm text-tinta-suave">
                                Vence el {formatDate(advance.due_date)}. Podés pagarlo por adelantado.
                            </p>
                        </div>
                        <PriceSummary price={advance.price} showBreakdown={false} />
                        <PayForm
                            action={`/pagos/${payment.id}/cobros/adelantado`}
                            isLocalUSD={advance.is_local_usd}
                            defaults={advance.defaults}
                            submitLabel="Pagar por adelantado"
                        />
                    </section>
                ) : null}

                <section aria-labelledby="detalle-historial" className="flex flex-col gap-3">
                    <h2 id="detalle-historial" className="text-lg font-bold text-tinta">
                        Historial
                    </h2>
                    {history.length === 0 ? (
                        <p className="text-sm text-tinta-suave">Todavía no hay cobros confirmados.</p>
                    ) : (
                        <ul className="flex flex-col gap-3">
                            {history.map((item) => (
                                <HistoryCharge key={item.id} paymentId={payment.id} item={item} />
                            ))}
                        </ul>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}
