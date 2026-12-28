import { useState } from 'react';

import Button from '../components/Button';
import { PaymentCalendar } from '../components/curve/payment-calendar/payment-calendar';
import { HomeIcon, PlusIcon, ReceiptIcon, SettingsIcon } from '../components/icons';
import Notice from '../components/Notice';
import type { NoticeTone } from '../components/Notice';
import styles from './DesignSystem.module.css';

const colors = ['papel', 'tinta', 'acento'] as const;

const navIcons = [
    { name: 'Inicio', Icon: HomeIcon },
    { name: 'Pagos', Icon: ReceiptIcon },
    { name: 'Agregar', Icon: PlusIcon },
    { name: 'Ajustes', Icon: SettingsIcon },
] as const;

const noticeSamples: { tone: NoticeTone; label: string }[] = [
    { tone: 'info', label: 'La cotización es estimada.' },
    { tone: 'success', label: 'Guardaste los cambios.' },
    { tone: 'warning', label: 'Tu prueba termina mañana.' },
    { tone: 'error', label: 'Ingresá un importe mayor a cero.' },
];

function formatMoney(cents: number) {
    return '$' + Math.floor(cents / 100).toLocaleString('es-AR') + ',' + String(cents % 100).padStart(2, '0');
}

export default function DesignSystem() {
    const [activeIcon, setActiveIcon] = useState(0);
    const [actionMessage, setActionMessage] = useState('Elegí una acción de prueba.');
    const [hiddenNotices, setHiddenNotices] = useState<number[]>([]);

    const [month, setMonth] = useState('2026-12');
    const [name, setName] = useState('Club del barrio');
    const [amount, setAmount] = useState('12500');
    const [method, setMethod] = useState('Débito');
    const [saved, setSaved] = useState<{ name: string; cents: number; method: string } | null>(null);
    const [error, setError] = useState('');

    const cents =
        Number(amount.replace(',', '.').split('.')[0]) * 100 + Number((amount.split(/[.,]/)[1] ?? '').padEnd(2, '0'));
    const item = saved ?? { name: 'Club del barrio', cents: 1250000, method: 'Débito' };

    function save() {
        if (!name.trim()) {
            setError('Escribí un nombre.');
            return;
        }
        if (!/^\d{1,8}([.,]\d{1,2})?$/.test(amount) || !cents) {
            setError('Ingresá un importe mayor a cero.');
            return;
        }
        setError('');
        setSaved({ name: name.trim(), cents, method });
    }

    function reset() {
        setName('Club del barrio');
        setAmount('12500');
        setMethod('Débito');
        setSaved(null);
        setError('');
    }

    return (
        <main className={styles.page}>
            <header className={styles.header}>
                <img src="/icon-192.png" width={32} height={32} alt="" />
                Hornero
            </header>

            <h1 className="text-3xl font-bold tracking-tight sm:text-5xl">Sistema de diseño</h1>

            <div className="my-5 grid grid-cols-3 gap-3">
                {colors.map((color) => (
                    <div key={color}>
                        <div
                            className="mb-1 h-12 rounded-lg border border-tinta/20"
                            style={{ backgroundColor: `var(--color-${color})` }}
                        />
                        <code className="text-sm">{color}</code>
                    </div>
                ))}
            </div>

            <div className={styles.lab}>
                <section>
                    <h2>
                        Botones <small>Luz</small>
                    </h2>
                    <div className={styles.actions}>
                        <Button onClick={() => setActionMessage('Guardaste los cambios.')}>Guardar</Button>
                        <Button variant="secondary" onClick={() => setActionMessage('Cancelaste la edición.')}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={() => setActionMessage('Eliminaste el ejemplo.')}>
                            Eliminar
                        </Button>
                        <Button disabled>Guardando…</Button>
                    </div>
                    <Notice key={actionMessage} className="mt-5">
                        {actionMessage}
                    </Notice>
                </section>

                <section>
                    <h2>
                        Mensajes <small>Burbuja</small>
                    </h2>
                    <div className="space-y-3">
                        {noticeSamples.map(({ tone, label }, i) =>
                            hiddenNotices.includes(i) ? null : (
                                <Notice key={label} tone={tone}>
                                    <div className="flex items-center gap-2">
                                        {label}
                                        <button
                                            type="button"
                                            className="min-w-7 cursor-pointer text-xl"
                                            aria-label={`Cerrar · ${label}`}
                                            onClick={() => setHiddenNotices([...hiddenNotices, i])}
                                        >
                                            ×
                                        </button>
                                    </div>
                                </Notice>
                            ),
                        )}
                        {hiddenNotices.length > 0 && (
                            <button
                                type="button"
                                className="cursor-pointer underline"
                                onClick={() => setHiddenNotices([])}
                            >
                                Restaurar mensajes
                            </button>
                        )}
                    </div>
                </section>

                <section>
                    <h2>
                        Íconos <small>Sello</small>
                    </h2>
                    <div className={styles.glyphs}>
                        {navIcons.map(({ name: iconName, Icon }, i) => (
                            <button
                                key={iconName}
                                type="button"
                                aria-pressed={i === activeIcon}
                                onClick={() => setActiveIcon(i)}
                            >
                                <Icon width={28} height={28} />
                                {iconName}
                            </button>
                        ))}
                    </div>
                </section>
            </div>

            <h2 className="mb-4 text-xl font-semibold">Talón y calendario</h2>

            <div className={styles.spread}>
                <section
                    onClickCapture={(e) => {
                        if (e.target instanceof Element && e.target.closest('a')) {
                            e.preventDefault();
                            e.stopPropagation();
                            document.querySelector('input')?.focus();
                        }
                    }}
                >
                    <PaymentCalendar
                        today="2026-12-15"
                        month={month}
                        onMonthChange={setMonth}
                        charges={
                            month === '2026-12'
                                ? [
                                      {
                                          id: '1',
                                          payment_id: 1,
                                          name: item.name,
                                          due_date: '2026-12-15',
                                          state: 'due_today',
                                          state_label: 'Vence hoy',
                                          status: 'pending',
                                          price: {
                                              total_cents: item.cents,
                                              total: formatMoney(item.cents),
                                              status: 'ok',
                                              estimated: false,
                                          },
                                      },
                                  ]
                                : []
                        }
                    />
                </section>

                <form
                    className={styles.formWrap}
                    onChange={() => {
                        setError('');
                        setSaved(null);
                    }}
                    onSubmit={(e) => {
                        e.preventDefault();
                        save();
                    }}
                >
                    <article className={styles.talon}>
                        <small>HORNERO / 015 · DIC</small>
                        <h2>Editar pago</h2>

                        <label>
                            Concepto
                            <input aria-label="Nombre" value={name} onChange={(e) => setName(e.target.value)} />
                        </label>

                        <label>
                            Importe en pesos
                            <input
                                aria-label="Importe"
                                inputMode="decimal"
                                value={amount}
                                onChange={(e) => setAmount(e.target.value)}
                            />
                        </label>

                        <label>
                            Medio de pago
                            <select
                                aria-label="Medio de pago"
                                value={method}
                                onChange={(e) => setMethod(e.target.value)}
                            >
                                {['Débito', 'Crédito', 'Transferencia'].map((m) => (
                                    <option key={m}>{m}</option>
                                ))}
                            </select>
                        </label>

                        <Notice
                            className="my-4"
                            key={error || JSON.stringify(saved)}
                            tone={error ? 'error' : saved ? 'success' : 'info'}
                        >
                            {error ||
                                (saved
                                    ? `Guardado · ${formatMoney(saved.cents)} · ${saved.method}`
                                    : 'Vence el 15 de diciembre. Sigue pendiente.')}
                        </Notice>

                        <footer>
                            <Button variant="secondary" onClick={reset}>
                                Restablecer
                            </Button>
                            <Button type="submit">Guardar</Button>
                        </footer>
                    </article>
                </form>
            </div>
        </main>
    );
}
