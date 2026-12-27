import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Button, { ButtonLink } from '../components/Button';
import EmptyState from '../components/EmptyState';
import Notice from '../components/Notice';
import { ReceiptIcon } from '../components/icons';
import AppLayout from '../layouts/AppLayout';
import { useOffline } from '../offline';

export interface PaymentItem {
    id: number;
    name: string;
    amount: string;
    amount_cents: number;
    currency: string;
    next_date: string;
    every_months: number;
    frequency: string;
    status: string;
    status_label: string;
    tax_type: string;
    variable_amount: boolean;
    payment_method_name: string;
    payment_method_archived: boolean;
    shared: boolean;
    share_numerator: number;
    share_denominator: number;
    trial_end_date: string;
    end_date: string;
    charges_count: number;
    can_delete: boolean;
    can_pause: boolean;
    can_resume: boolean;
    can_end: boolean;
}

interface PendingChargeItem {
    charge_id: number;
    payment_id: number;
    payment_name: string;
    due_date: string;
    state: string;
    state_label: string;
    price: {
        status: 'ok' | 'missing_quote';
        total: string;
        estimated: boolean;
    };
}

interface Props {
    payments?: PaymentItem[];
    pendingCharges?: PendingChargeItem[];
    status?: string | null;
    errors?: { pago?: string };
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

const groups = [
    { key: 'active', title: 'Activos', empty: 'No hay pagos activos.' },
    { key: 'paused', title: 'Pausados', empty: 'No hay pagos pausados.' },
    { key: 'ended', title: 'Terminados', empty: 'No hay pagos terminados.' },
] as const;

export default function Payments({ payments = [], pendingCharges = [], status = null, errors }: Props) {
    const [busy, setBusy] = useState<string | null>(null);
    const { offline } = useOffline();

    function pause(item: PaymentItem) {
        if (offline) {
            return;
        }
        const key = `${item.id}:pause`;
        setBusy(key);
        router.post(`/pagos/${item.id}/pausa`, {}, { preserveScroll: true, onFinish: () => setBusy(null) });
    }

    function resume(item: PaymentItem) {
        if (offline) {
            return;
        }
        const key = `${item.id}:resume`;
        setBusy(key);
        router.delete(`/pagos/${item.id}/pausa`, {
            preserveScroll: true,
            onFinish: () => setBusy(null),
        });
    }

    function end(item: PaymentItem) {
        if (offline) {
            return;
        }
        const key = `${item.id}:end`;
        setBusy(key);
        router.post(`/pagos/${item.id}/fin`, {}, { preserveScroll: true, onFinish: () => setBusy(null) });
    }

    function remove(item: PaymentItem) {
        if (offline) {
            return;
        }
        const key = `${item.id}:delete`;
        setBusy(key);
        router.delete(`/pagos/${item.id}`, {
            preserveScroll: true,
            onFinish: () => setBusy(null),
        });
    }

    return (
        <AppLayout active="ajustes">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <p className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">Tus pagos fijos</p>
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Pagos</h1>
                    <p className="text-base text-tinta-suave">
                        Agregá, editá, pausá o terminá tus pagos. Los terminados quedan como historial.
                    </p>
                </header>

                {status ? <Notice tone="success">{status}</Notice> : null}
                {errors?.pago ? <Notice tone="error">{errors.pago}</Notice> : null}

                {pendingCharges.length > 0 ? (
                    <section
                        id="por-confirmar"
                        aria-labelledby="por-confirmar-titulo"
                        className="flex scroll-mt-20 flex-col gap-3 rounded-2xl border-2 border-alerta/60 bg-papel p-4 sm:p-5"
                    >
                        <div className="flex flex-col gap-1">
                            <h2 id="por-confirmar-titulo" className="text-lg font-bold text-tinta">
                                Por confirmar
                            </h2>
                            <p className="text-sm text-tinta-suave">
                                Cobros que ya vencieron, también de meses anteriores. Confirmalos o omitilos en su
                                detalle.
                            </p>
                        </div>
                        <ul className="flex flex-col divide-y divide-borde/50 rounded-xl border-2 border-borde">
                            {pendingCharges.map((charge) => (
                                <li key={charge.charge_id} className="min-w-0">
                                    <Link
                                        href={`/pagos/${charge.payment_id}`}
                                        className="flex min-h-14 flex-wrap items-center justify-between gap-2 px-3.5 py-3 hover:bg-tinta/5 active:bg-tinta/10"
                                    >
                                        <span className="min-w-0">
                                            <span className="block font-semibold break-words text-tinta [overflow-wrap:anywhere]">
                                                {charge.payment_name}
                                            </span>
                                            <span className="block text-sm text-tinta-suave">
                                                {charge.state_label} ·{' '}
                                                <time dateTime={charge.due_date}>{formatDate(charge.due_date)}</time>
                                            </span>
                                        </span>
                                        <span className="shrink-0 text-right text-sm font-semibold text-tinta">
                                            {charge.price.status === 'ok' ? charge.price.total : 'Sin cotización'}
                                            {charge.price.status === 'ok' && charge.price.estimated ? (
                                                <span className="block text-xs font-normal text-tinta-suave">
                                                    Estimado
                                                </span>
                                            ) : null}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </section>
                ) : null}

                {payments.length === 0 ? (
                    <EmptyState
                        icon={<ReceiptIcon className="size-7" />}
                        title="Todavía no hay pagos"
                        description="Agregá tu primer pago fijo para ver cuánto falta este mes y cuánto sale con impuestos."
                        action={
                            <ButtonLink href="/agregar" disabled={offline}>
                                Agregar pago
                            </ButtonLink>
                        }
                    />
                ) : (
                    <>
                        <div>
                            <ButtonLink href="/agregar" className="w-full sm:w-auto" disabled={offline}>
                                Agregar pago
                            </ButtonLink>
                        </div>

                        {groups.map((group) => {
                            const items = payments.filter((payment) => payment.status === group.key);
                            return (
                                <section
                                    key={group.key}
                                    aria-labelledby={`pagos-${group.key}`}
                                    className="flex flex-col gap-3"
                                >
                                    <h2 id={`pagos-${group.key}`} className="text-lg font-bold text-tinta">
                                        {group.title}{' '}
                                        <span className="text-sm font-semibold text-tinta-suave">({items.length})</span>
                                    </h2>
                                    {items.length === 0 ? (
                                        <p className="text-sm text-tinta-suave">{group.empty}</p>
                                    ) : (
                                        <ul className="flex flex-col gap-3">
                                            {items.map((item) => (
                                                <li
                                                    key={item.id}
                                                    className="flex min-w-0 flex-col gap-3 rounded-2xl border-2 border-borde bg-papel p-4"
                                                >
                                                    <div className="flex min-w-0 flex-wrap items-start justify-between gap-2">
                                                        <div className="min-w-0 flex-1">
                                                            <Link
                                                                href={`/pagos/${item.id}`}
                                                                className="min-w-0 text-lg font-bold break-words text-tinta underline [overflow-wrap:anywhere]"
                                                            >
                                                                {item.name}
                                                            </Link>
                                                            <p className="text-base font-semibold text-tinta [overflow-wrap:anywhere]">
                                                                {item.amount}
                                                            </p>
                                                        </div>
                                                        <span className="shrink-0 rounded-full border border-borde px-2 py-0.5 text-xs font-semibold text-tinta-suave">
                                                            {item.status_label}
                                                        </span>
                                                    </div>

                                                    <dl className="grid grid-cols-1 gap-1 text-sm text-tinta-suave">
                                                        <div className="flex flex-wrap gap-x-2">
                                                            <dt className="font-semibold text-tinta">Próximo:</dt>
                                                            <dd>
                                                                <time dateTime={item.next_date}>
                                                                    {formatDate(item.next_date)}
                                                                </time>
                                                            </dd>
                                                        </div>
                                                        <div className="flex flex-wrap gap-x-2">
                                                            <dt className="font-semibold text-tinta">Frecuencia:</dt>
                                                            <dd>{item.frequency}</dd>
                                                        </div>
                                                        {item.payment_method_name ? (
                                                            <div className="flex flex-wrap gap-x-2">
                                                                <dt className="font-semibold text-tinta">Medio:</dt>
                                                                <dd className="[overflow-wrap:anywhere]">
                                                                    {item.payment_method_name}
                                                                    {item.payment_method_archived ? ' (archivado)' : ''}
                                                                </dd>
                                                            </div>
                                                        ) : null}
                                                        {item.shared ? (
                                                            <div className="flex flex-wrap gap-x-2">
                                                                <dt className="font-semibold text-tinta">Partes:</dt>
                                                                <dd>
                                                                    {item.share_numerator} de {item.share_denominator}
                                                                </dd>
                                                            </div>
                                                        ) : null}
                                                        {item.variable_amount ? (
                                                            <div className="flex flex-wrap gap-x-2">
                                                                <dt className="font-semibold text-tinta">Monto:</dt>
                                                                <dd>variable</dd>
                                                            </div>
                                                        ) : null}
                                                        {item.trial_end_date ? (
                                                            <div className="flex flex-wrap gap-x-2">
                                                                <dt className="font-semibold text-tinta">
                                                                    Fin de prueba:
                                                                </dt>
                                                                <dd>{formatDate(item.trial_end_date)}</dd>
                                                            </div>
                                                        ) : null}
                                                        {item.end_date ? (
                                                            <div className="flex flex-wrap gap-x-2">
                                                                <dt className="font-semibold text-tinta">Termina:</dt>
                                                                <dd>{formatDate(item.end_date)}</dd>
                                                            </div>
                                                        ) : null}
                                                    </dl>

                                                    <div className="flex flex-wrap gap-2">
                                                        <ButtonLink
                                                            href={`/pagos/${item.id}`}
                                                            variant="secondary"
                                                            className="flex-1"
                                                        >
                                                            Ver detalle
                                                        </ButtonLink>
                                                        <ButtonLink
                                                            href={`/pagos/${item.id}/editar`}
                                                            variant="secondary"
                                                            className="flex-1"
                                                            disabled={offline}
                                                        >
                                                            Editar
                                                        </ButtonLink>
                                                        {item.can_pause ? (
                                                            <Button
                                                                variant="secondary"
                                                                className="flex-1"
                                                                onClick={() => pause(item)}
                                                                disabled={busy !== null || offline}
                                                                aria-label={`Pausar ${item.name}`}
                                                            >
                                                                {busy === `${item.id}:pause` ? 'Pausando…' : 'Pausar'}
                                                            </Button>
                                                        ) : null}
                                                        {item.can_resume ? (
                                                            <Button
                                                                variant="secondary"
                                                                className="flex-1"
                                                                onClick={() => resume(item)}
                                                                disabled={busy !== null || offline}
                                                                aria-label={`Reanudar ${item.name}`}
                                                            >
                                                                {busy === `${item.id}:resume`
                                                                    ? 'Reanudando…'
                                                                    : 'Reanudar'}
                                                            </Button>
                                                        ) : null}
                                                        {item.can_end ? (
                                                            <Button
                                                                variant="secondary"
                                                                className="flex-1"
                                                                onClick={() => end(item)}
                                                                disabled={busy !== null || offline}
                                                                aria-label={`Terminar ${item.name}`}
                                                            >
                                                                {busy === `${item.id}:end` ? 'Terminando…' : 'Terminar'}
                                                            </Button>
                                                        ) : null}
                                                        {item.can_delete ? (
                                                            <Button
                                                                variant="danger"
                                                                className="flex-1"
                                                                onClick={() => remove(item)}
                                                                disabled={busy !== null || offline}
                                                                aria-label={`Borrar ${item.name}`}
                                                            >
                                                                {busy === `${item.id}:delete` ? 'Borrando…' : 'Borrar'}
                                                            </Button>
                                                        ) : null}
                                                    </div>
                                                    {!item.can_delete ? (
                                                        <p className="text-xs text-tinta-suave">
                                                            No se puede borrar porque ya tiene cobros.
                                                        </p>
                                                    ) : null}
                                                </li>
                                            ))}
                                        </ul>
                                    )}
                                </section>
                            );
                        })}
                    </>
                )}
            </div>
        </AppLayout>
    );
}
