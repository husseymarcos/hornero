import { useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';

import Button from './Button';
import Field from './Field';
import Notice from './Notice';
import styles from './PaymentForm.module.css';
import Select from './Select';
import { AlertCircleIcon } from './icons';
import { useOffline } from '../offline';

export interface PaymentMethodOption {
    id: number;
    name: string;
    type?: string;
    archived_at?: string | null;
}

export interface PaymentFormData {
    id?: number;
    nombre: string;
    monto: string;
    moneda: string;
    proxima_fecha: string;
    frecuencia: string;
    medio: string;
    tipo_impuesto: string;
    variable: boolean;
    fin_prueba: string;
    fecha_fin: string;
    partes: string;
    propias: string;
    acepta_tarjeta_global: boolean;
    cobra_iva_tarjeta_global: boolean;
    aviso?: string;
    dias_aviso?: string;
}

export interface PaymentPreview {
    status: 'ok' | 'missing_quote';
    total_cents: number;
    total: string;
    estimated: boolean;
    missing_quote?: string;
}

interface PaymentFormProps {
    paymentMethods?: PaymentMethodOption[];
    initial?: Partial<PaymentFormData>;
    paymentId?: number;
    today?: string;
    initialPreview?: PaymentPreview | null;
}

function csrfToken() {
    return document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
}

function defaults(today?: string): PaymentFormData {
    return {
        nombre: '',
        monto: '',
        moneda: 'ARS',
        proxima_fecha: today ?? '',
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
        aviso: 'default',
        dias_aviso: '',
    };
}

function Checkbox({
    label,
    hint,
    checked,
    onChange,
}: {
    label: string;
    hint?: string;
    checked: boolean;
    onChange: (checked: boolean) => void;
}) {
    return (
        <label className={['flex cursor-pointer items-start gap-3 py-3', styles.checkbox].join(' ')}>
            <input
                type="checkbox"
                className="mt-0.5 size-5 shrink-0 accent-tinta"
                checked={checked}
                onChange={(event) => onChange(event.target.checked)}
            />
            <span className="min-w-0">
                <span className="block text-base font-semibold text-tinta">{label}</span>
                {hint ? <span className="block text-sm text-tinta-suave">{hint}</span> : null}
            </span>
        </label>
    );
}

export default function PaymentForm({
    paymentMethods = [],
    initial,
    paymentId,
    today,
    initialPreview = null,
}: PaymentFormProps) {
    const form = useForm<PaymentFormData>({ ...defaults(today), ...initial });
    const [taxTypeTouched, setTaxTypeTouched] = useState(Boolean(initial?.tipo_impuesto));
    const [preview, setPreview] = useState<PaymentPreview | null>(initialPreview);
    const [previewError, setPreviewError] = useState(false);
    const [previewLoading, setPreviewLoading] = useState(false);
    const requestId = useRef(0);
    const hasMounted = useRef(false);
    const { offline } = useOffline();

    const previewFields = [
        form.data.monto,
        form.data.moneda,
        form.data.medio,
        form.data.tipo_impuesto,
        form.data.variable,
        form.data.partes,
        form.data.propias,
        form.data.cobra_iva_tarjeta_global,
    ];

    useEffect(() => {
        if (!hasMounted.current) {
            hasMounted.current = true;
            if (initialPreview) {
                return;
            }
        }
        const amount = form.data.monto.trim();
        if (!amount) {
            setPreview(null);
            setPreviewError(false);
            setPreviewLoading(false);
            return;
        }
        if (offline) {
            setPreviewLoading(false);
            return;
        }

        const currentRequest = ++requestId.current;
        const timer = window.setTimeout(async () => {
            setPreviewLoading(true);
            try {
                const response = await fetch('/pagos/vista-previa', {
                    method: 'POST',
                    credentials: 'same-origin',
                    headers: {
                        Accept: 'application/json',
                        'Content-Type': 'application/json',
                        'X-CSRF-TOKEN': csrfToken(),
                    },
                    body: JSON.stringify({
                        monto: form.data.monto,
                        moneda: form.data.moneda,
                        medio: form.data.medio,
                        tipo_impuesto: form.data.tipo_impuesto,
                        variable: form.data.variable,
                        partes: form.data.partes,
                        propias: form.data.propias,
                        cobra_iva_tarjeta_global: form.data.cobra_iva_tarjeta_global,
                    }),
                });
                if (currentRequest !== requestId.current) {
                    return;
                }
                if (!response.ok) {
                    setPreview(null);
                    setPreviewError(true);
                    return;
                }
                const data = (await response.json()) as PaymentPreview;
                if (currentRequest !== requestId.current) {
                    return;
                }
                setPreview(data);
                setPreviewError(false);
            } catch {
                if (currentRequest === requestId.current) {
                    setPreview(null);
                    setPreviewError(true);
                }
            } finally {
                if (currentRequest === requestId.current) {
                    setPreviewLoading(false);
                }
            }
        }, 250);

        return () => window.clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [...previewFields, offline]);

    function handleCurrencyChange(currency: string) {
        if (taxTypeTouched) {
            form.setData('moneda', currency);
            return;
        }
        form.setData((data) => ({
            ...data,
            moneda: currency,
            tipo_impuesto: currency === 'USD' ? 'exterior' : 'local',
        }));
    }

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (offline) {
            return;
        }
        if (paymentId) {
            form.put(`/pagos/${paymentId}`, { preserveScroll: true });
        } else {
            form.post('/pagos', { preserveScroll: true });
        }
    }

    return (
        <form
            className={[styles.talon, 'flex flex-col gap-5 px-5 pt-7 pb-6 sm:px-7 sm:pt-8 sm:pb-7'].join(' ')}
            onSubmit={handleSubmit}
            noValidate
        >
            <p className={styles.stubCode}>
                {paymentId ? `HORNERO / PAGO #${String(paymentId).padStart(3, '0')}` : 'HORNERO / NUEVO TALÓN'}
            </p>
            <Field
                label="Nombre"
                name="nombre"
                placeholder="Alquiler, Spotify…"
                value={form.data.nombre}
                onChange={(event) => form.setData('nombre', event.target.value)}
                error={form.errors.nombre}
                maxLength={80}
                required
            />

            <Field
                label="Monto"
                name="monto"
                inputMode="decimal"
                placeholder="600.000"
                hint="Acepta 600.000, 600000, 2,99 o 2.99."
                value={form.data.monto}
                onChange={(event) => form.setData('monto', event.target.value)}
                error={form.errors.monto}
                required
            />

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Select
                    label="Moneda"
                    name="moneda"
                    value={form.data.moneda}
                    onChange={(event) => handleCurrencyChange(event.target.value)}
                    error={form.errors.moneda}
                    required
                >
                    <option value="ARS">Pesos (ARS)</option>
                    <option value="USD">Dólares (USD)</option>
                </Select>

                <Field
                    label="Próxima fecha"
                    name="proxima_fecha"
                    type="date"
                    min={today}
                    value={form.data.proxima_fecha}
                    onChange={(event) => form.setData('proxima_fecha', event.target.value)}
                    error={form.errors.proxima_fecha}
                    hint="Hoy o una fecha futura."
                    required
                />
            </div>

            <section
                aria-label="Precio final"
                aria-live="polite"
                className={[styles.preview, '-mx-5 flex flex-col gap-1.5 px-5 py-3.5 sm:-mx-7 sm:px-7'].join(' ')}
            >
                <p className="text-sm font-semibold text-tinta-suave">Precio final</p>
                {preview?.status === 'missing_quote' ? (
                    <p className="text-xl font-bold text-tinta">Sin cotización</p>
                ) : preview?.status === 'ok' ? (
                    <div className="flex flex-wrap items-baseline gap-2">
                        <p className="text-2xl font-bold tracking-tight text-tinta [overflow-wrap:anywhere]">
                            {preview.total}
                        </p>
                        {preview.estimated ? (
                            <span className="rounded-full bg-tinta/8 px-2.5 py-0.5 text-xs font-semibold text-tinta">
                                Estimado
                            </span>
                        ) : null}
                    </div>
                ) : previewError ? (
                    <p className="text-sm text-tinta-suave">Revisá el monto para ver el precio final.</p>
                ) : (
                    <p className="text-sm text-tinta-suave">Completá el monto para ver el precio final.</p>
                )}
                {previewLoading ? <p className="text-xs text-tinta-suave">Actualizando…</p> : null}
            </section>

            <details className={['group pt-1', styles.details].join(' ')}>
                <summary className="flex min-h-11 cursor-pointer list-none items-center justify-between gap-3 py-2 text-base font-semibold text-tinta">
                    Más opciones
                    <span aria-hidden="true" className="text-sm text-tinta-suave group-open:hidden">
                        Abrir
                    </span>
                    <span aria-hidden="true" className="hidden text-sm text-tinta-suave group-open:inline">
                        Cerrar
                    </span>
                </summary>
                <div className="flex flex-col gap-4 pt-3">
                    <Select
                        label="Frecuencia"
                        name="frecuencia"
                        value={form.data.frecuencia}
                        onChange={(event) => form.setData('frecuencia', event.target.value)}
                        error={form.errors.frecuencia}
                    >
                        <option value="1">Mensual</option>
                        <option value="2">Bimestral</option>
                        <option value="3">Trimestral</option>
                        <option value="6">Semestral</option>
                        <option value="12">Anual</option>
                    </Select>

                    <Select
                        label="Medio de pago"
                        name="medio"
                        value={form.data.medio}
                        onChange={(event) => form.setData('medio', event.target.value)}
                        error={form.errors.medio}
                        hint="Con qué lo pagás. Si no sabés, queda como estimado."
                    >
                        <option value="">No sé</option>
                        {paymentMethods.map((method) => (
                            <option key={method.id} value={String(method.id)}>
                                {method.archived_at ? `${method.name} (archivado)` : method.name}
                            </option>
                        ))}
                    </Select>

                    <Select
                        label="Tipo de impuesto"
                        name="tipo_impuesto"
                        value={form.data.tipo_impuesto}
                        onChange={(event) => {
                            setTaxTypeTouched(true);
                            form.setData('tipo_impuesto', event.target.value);
                        }}
                        error={form.errors.tipo_impuesto}
                        hint="En pesos arranca local y en dólares, digital del exterior."
                    >
                        <option value="local">Local</option>
                        <option value="exterior">Digital del exterior</option>
                        <option value="personalizado">Personalizado</option>
                    </Select>

                    <Checkbox
                        label="Monto variable"
                        hint="Usa el último importe confirmado y lo marca como estimado."
                        checked={form.data.variable}
                        onChange={(checked) => form.setData('variable', checked)}
                    />

                    {form.data.tipo_impuesto === 'exterior' ? (
                        <div className="flex flex-col gap-3">
                            <Checkbox
                                label="Acepta tarjeta global"
                                checked={form.data.acepta_tarjeta_global}
                                onChange={(checked) => form.setData('acepta_tarjeta_global', checked)}
                            />
                            <Checkbox
                                label="Cobra IVA con tarjeta global"
                                checked={form.data.cobra_iva_tarjeta_global}
                                onChange={(checked) => form.setData('cobra_iva_tarjeta_global', checked)}
                            />
                        </div>
                    ) : null}

                    <Field
                        label="Fin de prueba"
                        name="fin_prueba"
                        type="date"
                        value={form.data.fin_prueba}
                        onChange={(event) => form.setData('fin_prueba', event.target.value)}
                        error={form.errors.fin_prueba}
                        hint="Opcional."
                    />

                    <Field
                        label="Fecha de fin"
                        name="fecha_fin"
                        type="date"
                        value={form.data.fecha_fin}
                        onChange={(event) => form.setData('fecha_fin', event.target.value)}
                        error={form.errors.fecha_fin}
                        hint="Opcional. Último cobro incluido."
                    />

                    <Select
                        label="Avisos"
                        name="aviso"
                        value={form.data.aviso ?? 'default'}
                        onChange={(event) => form.setData('aviso', event.target.value)}
                        error={form.errors.aviso}
                        hint="Por defecto usa los días y la hora de Ajustes."
                    >
                        <option value="default">Lo general de Ajustes</option>
                        <option value="custom">Otra anticipación</option>
                        <option value="none">No avisar</option>
                    </Select>

                    {form.data.aviso === 'custom' ? (
                        <Field
                            label="Días de anticipación"
                            name="dias_aviso"
                            inputMode="numeric"
                            placeholder="3"
                            value={form.data.dias_aviso ?? ''}
                            onChange={(event) => form.setData('dias_aviso', event.target.value)}
                            error={form.errors.dias_aviso}
                            hint="Del 0 al 14. También avisa el mismo día."
                            required
                        />
                    ) : null}

                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                        <Field
                            label="Dividido entre N"
                            name="partes"
                            inputMode="numeric"
                            value={form.data.partes}
                            onChange={(event) => form.setData('partes', event.target.value)}
                            error={form.errors.partes}
                            hint="1 si no es compartido."
                        />
                        <Field
                            label="Cuántas partes son propias"
                            name="propias"
                            inputMode="numeric"
                            value={form.data.propias}
                            onChange={(event) => form.setData('propias', event.target.value)}
                            error={form.errors.propias}
                            hint="Del 1 al total de partes."
                        />
                    </div>
                </div>
            </details>

            {form.hasErrors ? (
                <Notice tone="error">
                    <span className="flex items-start gap-1.5">
                        <AlertCircleIcon className="mt-0.5 size-4 shrink-0" />
                        <span>Revisá los campos marcados y volvé a intentar.</span>
                    </span>
                </Notice>
            ) : null}

            <Button type="submit" className="mt-1" disabled={form.processing || offline}>
                {form.processing ? 'Guardando…' : 'Guardar pago'}
            </Button>
            {offline ? (
                <p className="text-sm text-tinta-suave">Sin conexión. Para guardar, volvé a conectarte.</p>
            ) : null}
        </form>
    );
}
