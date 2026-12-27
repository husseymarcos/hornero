import { Form, Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent } from 'react';

import Button, { ButtonLink, buttonClassName } from '../components/Button';
import Field from '../components/Field';
import Notice from '../components/Notice';
import Select from '../components/Select';
import AppLayout from '../layouts/AppLayout';
import { clearOfflineCopies, shouldShowIosInstallHelp, useOffline } from '../offline';
import { createPasskey, deletePasskey, errorMessage } from '../passkeys';
import { activatePush, deletePushSubscription, iosPushHelp, pushSupported, sendTestPush } from '../push';
import type { PushSubscriptionView } from '../push';

interface Passkey {
    id: number;
    name: string;
    last_used_at?: string | null;
    created_at?: string;
}

interface TaxRates {
    iva: string;
    iibb: string;
    ganancias: string;
}

interface PaymentMethod {
    id: number;
    name: string;
    type: string;
    usd_mode?: string | null;
    closing_day?: number | null;
    due_day?: number | null;
    archived_at?: string | null;
    created_at?: string;
}

interface PerceptionCharge {
    charge_id: number;
    payment_id: number;
    payment_name: string;
    paid_on: string;
    due_date: string;
    amount_cents: number;
    amount: string;
}

interface PerceptionYear {
    year: number;
    total_cents: number;
    total: string;
    charges: PerceptionCharge[];
}

interface Props {
    passkeys?: Passkey[];
    hasRecoveryCode?: boolean;
    recoveryCode?: string | null;
    status?: string | null;
    taxes?: TaxRates;
    taxDefaults?: TaxRates;
    paymentMethods?: PaymentMethod[];
    percepciones?: PerceptionYear[];
    notifyDays?: number;
    notifyTime?: string;
    pushSubscriptions?: PushSubscriptionView[];
    vapidPublicKey?: string;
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

const defaultTaxes: TaxRates = { iva: '21', iibb: '2', ganancias: '30' };

function paymentTypeLabel(type: string) {
    if (type === 'local') {
        return 'Tarjeta local';
    }
    if (type === 'global') {
        return 'Tarjeta global';
    }
    return 'Otro (débito, transferencia o efectivo)';
}

function usdModeLabel(mode?: string | null) {
    if (mode === 'ars') {
        return 'Saldo en dólares: en pesos';
    }
    if (mode === 'usd') {
        return 'Saldo en dólares: con mis dólares';
    }
    return 'Saldo en dólares: no sé';
}

function paymentMethodDetails(method: PaymentMethod) {
    const parts = [paymentTypeLabel(method.type)];
    if (method.type === 'local') {
        parts.push(usdModeLabel(method.usd_mode));
        if (method.closing_day) {
            parts.push(`Cierre día ${method.closing_day}`);
        }
        if (method.due_day) {
            parts.push(`Vencimiento día ${method.due_day}`);
        }
    }
    return parts;
}

export default function Settings({
    passkeys = [],
    hasRecoveryCode = false,
    recoveryCode = null,
    status = null,
    taxes = defaultTaxes,
    taxDefaults = defaultTaxes,
    paymentMethods = [],
    percepciones = [],
    notifyDays = 3,
    notifyTime = '09:00',
    pushSubscriptions = [],
    vapidPublicKey = '',
}: Props) {
    const [passkeyName, setPasskeyName] = useState('');
    const [error, setError] = useState('');
    const [notice, setNotice] = useState('');
    const [busy, setBusy] = useState<'add' | 'delete' | null>(null);
    const [confirmingReset, setConfirmingReset] = useState(false);
    const [resetting, setResetting] = useState(false);
    const [archivingId, setArchivingId] = useState<number | null>(null);
    const [pushBusy, setPushBusy] = useState<'activate' | 'test' | null>(null);
    const [removingPushId, setRemovingPushId] = useState<number | null>(null);
    const [pushError, setPushError] = useState('');
    const [pushNotice, setPushNotice] = useState('');
    const { offline } = useOffline();
    const showInstallHelp = shouldShowIosInstallHelp();
    const showIosPushHelp = iosPushHelp();
    const supportsPush = pushSupported();

    const notifyForm = useForm({
        dias: String(notifyDays),
        hora: notifyTime,
    });

    const taxForm = useForm<TaxRates>({
        iva: taxes.iva,
        iibb: taxes.iibb,
        ganancias: taxes.ganancias,
    });
    const methodForm = useForm({
        apodo: '',
        type: 'local',
        usd_mode: 'unknown',
        closing_day: '',
        due_day: '',
    });

    async function handleAddPasskey() {
        if (offline) {
            return;
        }
        setBusy('add');
        setError('');
        setNotice('');
        try {
            await createPasskey({
                optionsUrl: '/ajustes/passkeys/opciones',
                finishUrl: '/ajustes/passkeys',
                name: passkeyName,
            });
            setPasskeyName('');
            setNotice('Passkey agregada.');
            router.reload();
        } catch (caught) {
            setError(errorMessage(caught));
        } finally {
            setBusy(null);
        }
    }

    async function handleDeletePasskey(id: number) {
        if (offline) {
            return;
        }
        setBusy('delete');
        setError('');
        setNotice('');
        try {
            await deletePasskey(id);
            setNotice('Passkey borrada.');
            router.reload();
        } catch (caught) {
            setError(errorMessage(caught));
        } finally {
            setBusy(null);
        }
    }

    function handleSaveTaxes(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (offline) {
            return;
        }
        taxForm.put('/ajustes/impuestos', { preserveScroll: true });
    }

    function handleResetTaxes() {
        if (offline) {
            return;
        }
        setResetting(true);
        router.post(
            '/ajustes/impuestos/restablecer',
            {},
            {
                preserveScroll: true,
                onSuccess: () => {
                    setConfirmingReset(false);
                    taxForm.setData({ ...taxDefaults });
                    taxForm.setDefaults({ ...taxDefaults });
                    taxForm.clearErrors();
                },
                onFinish: () => setResetting(false),
            },
        );
    }

    function handleCreatePaymentMethod(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (offline) {
            return;
        }
        methodForm.post('/ajustes/medios', {
            preserveScroll: true,
            onSuccess: () => methodForm.resetAndClearErrors(),
        });
    }

    function handleTypeChange(type: string) {
        methodForm.setData({
            ...methodForm.data,
            type,
            ...(type === 'local' ? {} : { usd_mode: 'unknown', closing_day: '', due_day: '' }),
        });
    }

    function handleArchive(method: PaymentMethod) {
        if (offline) {
            return;
        }
        setArchivingId(method.id);
        if (method.archived_at) {
            router.delete(`/ajustes/medios/${method.id}/archivo`, {
                preserveScroll: true,
                onFinish: () => setArchivingId(null),
            });
            return;
        }
        router.post(
            `/ajustes/medios/${method.id}/archivo`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setArchivingId(null),
            },
        );
    }

    function handleSaveNotifications(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (offline) {
            return;
        }
        notifyForm.put('/ajustes/avisos', { preserveScroll: true });
    }

    async function handleActivatePush() {
        if (offline) {
            return;
        }
        setPushBusy('activate');
        setPushError('');
        setPushNotice('');
        try {
            if (!supportsPush) {
                throw new Error(showIosPushHelp ?? 'Este navegador no permite avisos.');
            }
            await activatePush(vapidPublicKey);
            setPushNotice('Avisos activados en este dispositivo.');
            router.reload();
        } catch (caught) {
            setPushError(errorMessage(caught));
        } finally {
            setPushBusy(null);
        }
    }

    async function handleSendTestPush() {
        if (offline) {
            return;
        }
        setPushBusy('test');
        setPushError('');
        setPushNotice('');
        try {
            await sendTestPush();
            setPushNotice('Prueba enviada.');
            router.reload();
        } catch (caught) {
            setPushError(errorMessage(caught));
        } finally {
            setPushBusy(null);
        }
    }

    async function handleRemovePush(id: number) {
        if (offline) {
            return;
        }
        setRemovingPushId(id);
        setPushError('');
        setPushNotice('');
        try {
            await deletePushSubscription(id);
            setPushNotice('Dispositivo quitado.');
            router.reload();
        } catch (caught) {
            setPushError(errorMessage(caught));
        } finally {
            setRemovingPushId(null);
        }
    }

    const canDelete = passkeys.length > 1;

    return (
        <AppLayout active="ajustes">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Ajustes</h1>
                    <p className="text-base text-tinta-suave">
                        Tu acceso, impuestos, medios de pago, avisos y copia de tus datos.
                    </p>
                </header>

                {showInstallHelp ? (
                    <section
                        aria-labelledby="ajustes-instalar"
                        className="flex flex-col gap-2 rounded-2xl border-2 border-borde bg-acento/20 p-4 sm:p-5"
                    >
                        <h2 id="ajustes-instalar" className="text-lg font-bold text-tinta">
                            Instalar en el iPhone
                        </h2>
                        <p className="text-sm text-tinta">
                            Tocá Compartir y después “Agregar a inicio” para abrir Hornero desde la pantalla de inicio.
                        </p>
                    </section>
                ) : null}

                {recoveryCode ? (
                    <Notice tone="warning" title="Guardá este código de recuperación">
                        <p>Se muestra una sola vez. Lo vas a necesitar si perdés tus passkeys.</p>
                        <p className="mt-2 rounded-lg border border-borde bg-papel px-3 py-2 font-mono text-base font-semibold break-all select-all">
                            {recoveryCode}
                        </p>
                    </Notice>
                ) : null}
                {status ? <Notice tone="success">{status}</Notice> : null}
                {error ? <Notice tone="error">{error}</Notice> : null}
                {notice ? <Notice tone="success">{notice}</Notice> : null}

                <section
                    aria-labelledby="ajustes-pagos"
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <div className="flex flex-col gap-1">
                        <h2 id="ajustes-pagos" className="text-lg font-bold text-tinta">
                            Pagos
                        </h2>
                        <p className="text-sm text-tinta-suave">
                            Tus suscripciones, alquileres y servicios fijos, con su precio final.
                        </p>
                    </div>
                    <ButtonLink href="/pagos" variant="secondary" className="w-full sm:w-auto">
                        Ver pagos
                    </ButtonLink>
                </section>

                <section
                    aria-labelledby="ajustes-impuestos"
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <div className="flex flex-col gap-1">
                        <h2 id="ajustes-impuestos" className="text-lg font-bold text-tinta">
                            Impuestos
                        </h2>
                        <p className="text-sm text-tinta-suave">
                            Se aplican al calcular el precio final. Podés cambiarlos cuando cambien las alícuotas.
                        </p>
                    </div>

                    <form className="flex flex-col gap-4" onSubmit={handleSaveTaxes} noValidate>
                        <div className="grid grid-cols-3 gap-3">
                            <Field
                                label="IVA"
                                name="iva"
                                className="min-w-0"
                                inputMode="decimal"
                                placeholder="21"
                                value={taxForm.data.iva}
                                onChange={(event) => taxForm.setData('iva', event.target.value)}
                                error={taxForm.errors.iva}
                                required
                            />
                            <Field
                                label="IIBB"
                                name="iibb"
                                className="min-w-0"
                                inputMode="decimal"
                                placeholder="2"
                                value={taxForm.data.iibb}
                                onChange={(event) => taxForm.setData('iibb', event.target.value)}
                                error={taxForm.errors.iibb}
                                required
                            />
                            <Field
                                label="Ganancias"
                                name="ganancias"
                                className="min-w-0"
                                inputMode="decimal"
                                placeholder="30"
                                value={taxForm.data.ganancias}
                                onChange={(event) => taxForm.setData('ganancias', event.target.value)}
                                error={taxForm.errors.ganancias}
                                required
                            />
                        </div>

                        <ul className="flex list-disc flex-col gap-1 pl-5 text-sm text-tinta-suave">
                            <li>
                                <span className="font-semibold text-tinta">IVA:</span> se suma en servicios digitales
                                del exterior y, si te lo cobran, con tarjeta global.
                            </li>
                            <li>
                                <span className="font-semibold text-tinta">IIBB:</span> alícuota de Ingresos Brutos de
                                Provincia de Buenos Aires y CABA.
                            </li>
                            <li>
                                <span className="font-semibold text-tinta">Ganancias:</span> percepción a cuenta cuando
                                pagás en pesos.
                            </li>
                        </ul>

                        <div className="flex flex-col gap-3">
                            <Button type="submit" disabled={taxForm.processing || resetting || offline}>
                                {taxForm.processing ? 'Guardando…' : 'Guardar impuestos'}
                            </Button>
                            {confirmingReset ? (
                                <div className="flex flex-col gap-3 rounded-xl border-2 border-borde bg-papel p-3">
                                    <p className="text-sm text-tinta">
                                        ¿Seguro? Se restablecen IVA {taxDefaults.iva} %, IIBB {taxDefaults.iibb} % y
                                        Ganancias {taxDefaults.ganancias} %.
                                    </p>
                                    <div className="flex flex-col gap-2 sm:flex-row">
                                        <Button
                                            variant="secondary"
                                            onClick={handleResetTaxes}
                                            disabled={resetting || offline}
                                        >
                                            {resetting ? 'Restableciendo…' : 'Sí, volver'}
                                        </Button>
                                        <Button
                                            variant="secondary"
                                            onClick={() => setConfirmingReset(false)}
                                            disabled={resetting}
                                        >
                                            Cancelar
                                        </Button>
                                    </div>
                                </div>
                            ) : (
                                <Button
                                    variant="secondary"
                                    onClick={() => setConfirmingReset(true)}
                                    disabled={taxForm.processing || resetting || offline}
                                >
                                    Volver a los valores iniciales
                                </Button>
                            )}
                        </div>
                    </form>
                </section>

                <section
                    aria-labelledby="ajustes-avisos"
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <div className="flex flex-col gap-1">
                        <h2 id="ajustes-avisos" className="text-lg font-bold text-tinta">
                            Avisos
                        </h2>
                        <p className="text-sm text-tinta-suave">
                            Vencimientos y fin de pruebas gratis en el teléfono, una vez por día.
                        </p>
                    </div>

                    {showIosPushHelp ? (
                        <Notice tone="warning" title="Avisos en iPhone">
                            {showIosPushHelp}
                        </Notice>
                    ) : null}
                    {!supportsPush && !showIosPushHelp ? (
                        <Notice tone="warning" title="Sin avisos en este navegador">
                            Este navegador no permite avisos push. En iPhone hace falta iOS 16.4 o posterior con la app
                            instalada.
                        </Notice>
                    ) : null}
                    {pushError ? <Notice tone="error">{pushError}</Notice> : null}
                    {pushNotice ? <Notice tone="success">{pushNotice}</Notice> : null}

                    <div className="flex flex-col gap-3 sm:flex-row">
                        <Button
                            onClick={handleActivatePush}
                            disabled={pushBusy !== null || removingPushId !== null || offline}
                            className="w-full sm:w-auto"
                        >
                            {pushBusy === 'activate' ? 'Activando…' : 'Activar avisos'}
                        </Button>
                        <Button
                            variant="secondary"
                            onClick={handleSendTestPush}
                            disabled={pushBusy !== null || removingPushId !== null || offline}
                            className="w-full sm:w-auto"
                        >
                            {pushBusy === 'test' ? 'Enviando…' : 'Enviar prueba'}
                        </Button>
                    </div>

                    {!vapidPublicKey ? (
                        <p className="text-sm text-tinta-suave">
                            Faltan las claves VAPID en el servidor. Generalas con{' '}
                            <code className="rounded bg-tinta/5 px-1 py-0.5">go run . push:keys</code>.
                        </p>
                    ) : null}

                    <div className="flex flex-col gap-3">
                        <h3 className="text-sm font-semibold text-tinta">Dispositivos</h3>
                        {pushSubscriptions.length === 0 ? (
                            <p className="text-sm text-tinta-suave">Todavía no hay dispositivos con avisos.</p>
                        ) : (
                            <ul className="flex flex-col divide-y divide-borde/50 rounded-xl border-2 border-borde">
                                {pushSubscriptions.map((subscription) => (
                                    <li
                                        key={subscription.id}
                                        className="flex flex-wrap items-center justify-between gap-3 px-3.5 py-3"
                                    >
                                        <div className="min-w-0">
                                            <p className="font-semibold break-words text-tinta">{subscription.name}</p>
                                            <p className="text-sm text-tinta-suave">
                                                Desde {formatDate(subscription.created_at.slice(0, 10))}
                                            </p>
                                        </div>
                                        <Button
                                            variant="secondary"
                                            onClick={() => handleRemovePush(subscription.id)}
                                            disabled={removingPushId !== null || pushBusy !== null || offline}
                                            aria-label={`Quitar ${subscription.name}`}
                                        >
                                            {removingPushId === subscription.id ? 'Quitando…' : 'Quitar'}
                                        </Button>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>

                    <form
                        className="flex flex-col gap-4 border-t border-borde/50 pt-4"
                        onSubmit={handleSaveNotifications}
                        noValidate
                    >
                        <h3 className="text-sm font-semibold text-tinta">Cuándo avisar</h3>
                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                            <Field
                                label="Días de anticipación"
                                name="dias"
                                type="number"
                                min={0}
                                max={14}
                                inputMode="numeric"
                                value={notifyForm.data.dias}
                                onChange={(event) => notifyForm.setData('dias', event.target.value)}
                                error={notifyForm.errors.dias}
                                hint="Del 0 al 14. Además avisa el mismo día."
                                required
                            />
                            <Field
                                label="Hora"
                                name="hora"
                                type="time"
                                value={notifyForm.data.hora}
                                onChange={(event) => notifyForm.setData('hora', event.target.value)}
                                error={notifyForm.errors.hora}
                                hint="Hora de Buenos Aires. Si el servidor estaba caído, envía al volver hasta las 21:00."
                                required
                            />
                        </div>
                        <Button
                            type="submit"
                            disabled={notifyForm.processing || offline || pushBusy !== null}
                            className="w-full sm:w-auto"
                        >
                            {notifyForm.processing ? 'Guardando…' : 'Guardar avisos'}
                        </Button>
                    </form>
                </section>

                <section
                    aria-labelledby="ajustes-percepciones"
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <div className="flex flex-col gap-1">
                        <h2 id="ajustes-percepciones" className="text-lg font-bold text-tinta">
                            Percepciones de Ganancias
                        </h2>
                        <p className="text-sm text-tinta-suave">
                            Total confirmado por año, según la fecha de pago. Los estimados no suman.
                        </p>
                    </div>

                    {percepciones.length === 0 ? (
                        <p className="text-sm text-tinta-suave">Todavía no hay percepciones confirmadas.</p>
                    ) : (
                        <ul className="flex flex-col gap-3">
                            {percepciones.map((perception) => (
                                <li
                                    key={perception.year}
                                    className="flex flex-col gap-2 rounded-xl border-2 border-borde p-3"
                                >
                                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                                        <h3 className="text-base font-bold text-tinta">{perception.year}</h3>
                                        <p className="text-xl font-bold text-tinta">{perception.total}</p>
                                    </div>
                                    <ul className="flex flex-col divide-y divide-borde/50 rounded-lg border border-borde">
                                        {perception.charges.map((charge) => (
                                            <li
                                                key={charge.charge_id}
                                                className="flex flex-wrap items-baseline justify-between gap-2 px-3 py-2 text-sm"
                                            >
                                                <span className="min-w-0 break-words text-tinta [overflow-wrap:anywhere]">
                                                    {charge.payment_name || 'Cobro'}
                                                    <span className="block text-tinta-suave">
                                                        Pagado el {formatDate(charge.paid_on)}
                                                    </span>
                                                </span>
                                                <span className="shrink-0 font-semibold text-tinta">
                                                    {charge.amount}
                                                </span>
                                            </li>
                                        ))}
                                    </ul>
                                </li>
                            ))}
                        </ul>
                    )}

                    <Notice tone="info" title="Posible devolución">
                        Es una percepción a cuenta: puede que puedas recuperarla, pero no es automático. El trámite se
                        hace en ARCA.
                    </Notice>
                </section>

                <section
                    aria-labelledby="ajustes-medios"
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <div className="flex flex-col gap-1">
                        <h2 id="ajustes-medios" className="text-lg font-bold text-tinta">
                            Medios de pago
                        </h2>
                        <p className="text-sm text-tinta-suave">
                            Cargá con qué pagás cada servicio. Usá un apodo, nunca el número de la tarjeta.
                        </p>
                    </div>

                    {paymentMethods.length === 0 ? (
                        <p className="text-sm text-tinta-suave">Todavía no cargaste medios de pago.</p>
                    ) : (
                        <ul className="flex flex-col divide-y divide-borde/50 rounded-xl border-2 border-borde">
                            {paymentMethods.map((method) => (
                                <li
                                    key={method.id}
                                    className="flex flex-col gap-3 px-3.5 py-3 sm:flex-row sm:items-center sm:justify-between"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <p className="font-semibold break-words text-tinta">{method.name}</p>
                                            {method.archived_at ? (
                                                <span className="rounded-full border border-borde px-2 py-0.5 text-xs font-semibold text-tinta-suave">
                                                    Archivado
                                                </span>
                                            ) : null}
                                        </div>
                                        <p className="text-sm text-tinta-suave">
                                            {paymentMethodDetails(method).join(' · ')}
                                        </p>
                                    </div>
                                    <Button
                                        variant="secondary"
                                        className="w-full sm:w-auto"
                                        onClick={() => handleArchive(method)}
                                        disabled={archivingId !== null || offline}
                                        aria-label={`${method.archived_at ? 'Reactivar' : 'Archivar'} ${method.name}`}
                                    >
                                        {archivingId === method.id
                                            ? method.archived_at
                                                ? 'Reactivando…'
                                                : 'Archivando…'
                                            : method.archived_at
                                              ? 'Reactivar'
                                              : 'Archivar'}
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    )}

                    <form
                        className="flex flex-col gap-4 border-t border-borde/50 pt-4"
                        onSubmit={handleCreatePaymentMethod}
                        noValidate
                    >
                        <h3 className="text-sm font-semibold text-tinta">Agregar medio de pago</h3>
                        <Field
                            label="Apodo"
                            name="apodo"
                            placeholder="Visa, Cuenta DNI…"
                            hint="Un nombre para reconocerlo. Nunca el número de la tarjeta."
                            value={methodForm.data.apodo}
                            onChange={(event) => methodForm.setData('apodo', event.target.value)}
                            error={methodForm.errors.apodo}
                            maxLength={60}
                            required
                        />
                        <Select
                            label="Tipo"
                            name="type"
                            value={methodForm.data.type}
                            onChange={(event) => handleTypeChange(event.target.value)}
                            error={methodForm.errors.type}
                            required
                        >
                            <option value="local">Tarjeta local</option>
                            <option value="global">Tarjeta global</option>
                            <option value="other">Otro (débito, transferencia o efectivo)</option>
                        </Select>

                        {methodForm.data.type === 'local' ? (
                            <>
                                <Select
                                    label="¿Cómo pagás el saldo en dólares?"
                                    name="usd_mode"
                                    value={methodForm.data.usd_mode}
                                    onChange={(event) => methodForm.setData('usd_mode', event.target.value)}
                                    error={methodForm.errors.usd_mode}
                                    hint={
                                        methodForm.data.usd_mode === 'unknown'
                                            ? 'Mirá tu resumen: si aparece una percepción del 30 %, estás pagando en pesos.'
                                            : undefined
                                    }
                                    required
                                >
                                    <option value="ars">En pesos</option>
                                    <option value="usd">Con mis dólares</option>
                                    <option value="unknown">No sé</option>
                                </Select>
                                <div className="grid grid-cols-2 gap-3">
                                    <Field
                                        label="Día de cierre"
                                        name="closing_day"
                                        className="min-w-0"
                                        inputMode="numeric"
                                        placeholder="Opcional"
                                        value={methodForm.data.closing_day}
                                        onChange={(event) => methodForm.setData('closing_day', event.target.value)}
                                        error={methodForm.errors.closing_day}
                                        hint="Del 1 al 31."
                                    />
                                    <Field
                                        label="Día de vencimiento"
                                        name="due_day"
                                        className="min-w-0"
                                        inputMode="numeric"
                                        placeholder="Opcional"
                                        value={methodForm.data.due_day}
                                        onChange={(event) => methodForm.setData('due_day', event.target.value)}
                                        error={methodForm.errors.due_day}
                                        hint="Del 1 al 31."
                                    />
                                </div>
                            </>
                        ) : null}

                        <Button type="submit" disabled={methodForm.processing || offline}>
                            {methodForm.processing ? 'Agregando…' : 'Agregar medio de pago'}
                        </Button>
                    </form>
                </section>

                <section
                    aria-labelledby="ajustes-acceso"
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <div className="flex flex-col gap-1">
                        <h2 id="ajustes-acceso" className="text-lg font-bold text-tinta">
                            Acceso
                        </h2>
                        <p className="text-sm text-tinta-suave">
                            Entrás solo con passkeys. Podés tener varias y borrar las que ya no uses.
                        </p>
                    </div>

                    <div className="flex flex-col gap-3">
                        <h3 className="text-sm font-semibold text-tinta">Tus passkeys</h3>
                        {passkeys.length === 0 ? (
                            <p className="text-sm text-tinta-suave">Todavía no hay passkeys.</p>
                        ) : (
                            <ul className="flex flex-col divide-y divide-borde/50 rounded-xl border-2 border-borde">
                                {passkeys.map((passkey) => (
                                    <li
                                        key={passkey.id}
                                        className="flex items-center justify-between gap-3 px-3.5 py-2.5"
                                    >
                                        <div className="min-w-0">
                                            <p className="truncate font-semibold text-tinta">{passkey.name}</p>
                                            {passkey.last_used_at ? (
                                                <p className="text-sm text-tinta-suave">
                                                    Último uso:{' '}
                                                    {new Date(passkey.last_used_at).toLocaleDateString('es-AR')}
                                                </p>
                                            ) : null}
                                        </div>
                                        <Button
                                            variant="danger"
                                            onClick={() => handleDeletePasskey(passkey.id)}
                                            disabled={!canDelete || busy !== null || offline}
                                            aria-label={`Borrar ${passkey.name}`}
                                        >
                                            Borrar
                                        </Button>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {!canDelete && passkeys.length > 0 ? (
                            <p className="text-sm text-tinta-suave">Tiene que quedar al menos una passkey.</p>
                        ) : null}
                    </div>

                    <div className="flex flex-col gap-3">
                        <Field
                            label="Nombre"
                            name="passkey-name"
                            placeholder="iPhone, computadora…"
                            value={passkeyName}
                            onChange={(event) => setPasskeyName(event.target.value)}
                            maxLength={60}
                            hint="Opcional. Te ayuda a reconocer la passkey."
                        />
                        <Button variant="secondary" onClick={handleAddPasskey} disabled={busy !== null || offline}>
                            {busy === 'add' ? 'Agregando…' : 'Agregar passkey'}
                        </Button>
                    </div>

                    <div className="flex flex-col gap-2 border-t border-borde/50 pt-4">
                        <h3 className="text-sm font-semibold text-tinta">Código de recuperación</h3>
                        <p className="text-sm text-tinta-suave">
                            {hasRecoveryCode
                                ? 'Tenés un código de recuperación configurado. Si generás otro, el anterior deja de funcionar.'
                                : 'Todavía no tenés un código de recuperación. Generá uno para poder recuperar el acceso.'}
                        </p>
                        <Form action="/ajustes/recuperacion" method="post">
                            {({ processing }) => (
                                <Button
                                    type="submit"
                                    variant="secondary"
                                    disabled={processing || busy !== null || offline}
                                >
                                    {processing ? 'Generando…' : 'Generar código nuevo'}
                                </Button>
                            )}
                        </Form>
                    </div>

                    <div className="border-t border-borde/50 pt-4">
                        {offline ? (
                            <Button variant="secondary" disabled>
                                Cerrar sesión
                            </Button>
                        ) : (
                            <Link
                                href="/salir"
                                method="post"
                                as="button"
                                onClick={clearOfflineCopies}
                                className={buttonClassName({ variant: 'secondary' })}
                            >
                                Cerrar sesión
                            </Link>
                        )}
                    </div>
                </section>

                <section
                    aria-labelledby="ajustes-datos"
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                >
                    <div className="flex flex-col gap-1">
                        <h2 id="ajustes-datos" className="text-lg font-bold text-tinta">
                            Tus datos
                        </h2>
                        <p className="text-sm text-tinta-suave">
                            Descargá una copia en JSON de tus ajustes, medios de pago, pagos, cobros y cotizaciones.
                        </p>
                    </div>
                    {offline ? (
                        <span
                            aria-disabled="true"
                            className={buttonClassName({
                                variant: 'secondary',
                                className: 'pointer-events-none w-full opacity-50 sm:w-auto',
                            })}
                        >
                            Descargar mis datos
                        </span>
                    ) : (
                        <a
                            href="/ajustes/datos"
                            download="hornero-datos.json"
                            className={buttonClassName({ variant: 'secondary', className: 'w-full sm:w-auto' })}
                        >
                            Descargar mis datos
                        </a>
                    )}
                    <p className="text-sm text-tinta-suave">
                        La copia no incluye passkeys, códigos de recuperación ni sesiones. Para restaurarla en una
                        instalación vacía se usa el comando data:import.
                    </p>
                </section>

                <Notice tone="warning">
                    Los montos son estimaciones y no son asesoramiento impositivo. Las alícuotas cambian: comparalas
                    siempre con tu resumen.
                </Notice>
            </div>
        </AppLayout>
    );
}
