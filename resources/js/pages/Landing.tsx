import { useState } from 'react';
import type { ReactNode } from 'react';

import { ButtonLink } from '../components/Button';
import { PaymentCalendar } from '../components/curve/payment-calendar/payment-calendar';
import type { CalendarCharge, CalendarState } from '../components/curve/payment-calendar/payment-calendar';
import { CheckCircleIcon, ReceiptIcon, SettingsIcon } from '../components/icons';
import styles from './Landing.module.css';

function formatArs(cents: number) {
    return '$' + Math.floor(cents / 100).toLocaleString('es-AR') + ',' + String(cents % 100).padStart(2, '0');
}

function SpotifyLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#1DB954" />
            <path d="M10.5 14.3c4.7-1.4 10.6-1.1 14.8 1.2" stroke="#0F1F14" strokeWidth="2.4" strokeLinecap="round" />
            <path d="M11.6 18.8c3.9-1.1 8.8-.8 12.2 1.1" stroke="#0F1F14" strokeWidth="2.1" strokeLinecap="round" />
            <path d="M12.7 23c3-.8 6.8-.6 9.6.9" stroke="#0F1F14" strokeWidth="1.9" strokeLinecap="round" />
        </svg>
    );
}

function NetflixLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#141414" />
            <path d="M11.5 27.5V8.5h3.4v19h-3.4Z" fill="#B20710" />
            <path d="M21.1 27.5V8.5h3.4v19h-3.4Z" fill="#B20710" />
            <path d="M11.5 8.5h3.5l9.5 19H21l-9.5-19Z" fill="#E50914" />
        </svg>
    );
}

function YouTubeLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#FF0000" />
            <path d="M15 12.5v11l9.5-5.5L15 12.5Z" fill="#FFFFFF" />
        </svg>
    );
}

function ICloudLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#3B82F6" />
            <path d="M12.5 24h11.3a4.2 4.2 0 0 0 .7-8.3A5.8 5.8 0 0 0 13.3 14a4.5 4.5 0 0 0-.8 10Z" fill="#FFFFFF" />
        </svg>
    );
}

function ChatGPTLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#10A37F" />
            <circle cx="18" cy="18" r="7.5" stroke="#FFFFFF" strokeWidth="2.1" />
            <path
                d="M18 10.5v15M11.5 14.3l13 7.4M24.5 14.3l-13 7.4"
                stroke="#FFFFFF"
                strokeWidth="1.9"
                strokeLinecap="round"
            />
        </svg>
    );
}

function ClaudeLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#D97757" />
            <path
                d="M18 9v18M9 18h18M11.6 11.6l12.8 12.8M24.4 11.6L11.6 24.4"
                stroke="#FFFDF8"
                strokeWidth="2.3"
                strokeLinecap="round"
            />
        </svg>
    );
}

function DisneyLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#0B2E6B" />
            <path d="M10.5 17.5c3.5-5 11.5-5 15 0" stroke="#60A5FA" strokeWidth="2.1" strokeLinecap="round" />
            <path
                d="M13 24.5v-8h3.6a4 4 0 0 1 0 8H13Zm9.5-4h4m-2-2v4"
                stroke="#FFFFFF"
                strokeWidth="2.1"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function PrimeLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#00A8E1" />
            <path d="M10 19.5c4.8 3.6 11.2 3.6 16 0" stroke="#FFFFFF" strokeWidth="2.4" strokeLinecap="round" />
            <path
                d="M23 19.2h3.4v3.4"
                stroke="#FFFFFF"
                strokeWidth="2.1"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function GitHubLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#181717" />
            <circle cx="18" cy="17.5" r="7.5" fill="#FFFFFF" />
            <circle cx="15.2" cy="17" r="1.3" fill="#181717" />
            <circle cx="20.8" cy="17" r="1.3" fill="#181717" />
            <path d="M13 11.5 15 13M23 11.5 21 13" stroke="#FFFFFF" strokeWidth="2" strokeLinecap="round" />
        </svg>
    );
}

function FigmaLogo() {
    return (
        <svg viewBox="0 0 36 36" fill="none">
            <rect width="36" height="36" fill="#1E1E1E" />
            <circle cx="15" cy="12" r="3.2" fill="#F24E1E" />
            <circle cx="21" cy="12" r="3.2" fill="#FF7262" />
            <circle cx="15" cy="18" r="3.2" fill="#A259FF" />
            <circle cx="21" cy="18" r="3.2" fill="#1ABCFE" />
            <circle cx="15" cy="24" r="3.2" fill="#0ACF83" />
        </svg>
    );
}

interface DemoCharge extends CalendarCharge {
    currency: 'ARS' | 'USD';
    logo: ReactNode;
}

interface SubTemplate {
    id: string;
    paymentId: number;
    day: number;
    name: string;
    cents: number;
    currency: 'ARS' | 'USD';
    estimated: boolean;
    logo: ReactNode;
}

const monthlyRecurring: SubTemplate[] = [
    {
        id: 'spotify',
        paymentId: 1,
        day: 5,
        name: 'Spotify',
        cents: 429900,
        currency: 'ARS',
        estimated: false,
        logo: <SpotifyLogo />,
    },
    {
        id: 'netflix',
        paymentId: 2,
        day: 10,
        name: 'Netflix',
        cents: 1649000,
        currency: 'USD',
        estimated: false,
        logo: <NetflixLogo />,
    },
    {
        id: 'chatgpt',
        paymentId: 3,
        day: 15,
        name: 'ChatGPT Plus',
        cents: 3624000,
        currency: 'USD',
        estimated: true,
        logo: <ChatGPTLogo />,
    },
    {
        id: 'icloud',
        paymentId: 4,
        day: 15,
        name: 'iCloud+',
        cents: 542000,
        currency: 'USD',
        estimated: true,
        logo: <ICloudLogo />,
    },
    {
        id: 'youtube',
        paymentId: 5,
        day: 21,
        name: 'YouTube Premium',
        cents: 389900,
        currency: 'ARS',
        estimated: false,
        logo: <YouTubeLogo />,
    },
    {
        id: 'claude',
        paymentId: 6,
        day: 26,
        name: 'Claude Pro',
        cents: 3624000,
        currency: 'USD',
        estimated: true,
        logo: <ClaudeLogo />,
    },
];

const seasonalExtras: Record<number, SubTemplate[]> = {
    1: [
        {
            id: 'disney',
            paymentId: 7,
            day: 8,
            name: 'Disney+ (Anual)',
            cents: 8490000,
            currency: 'ARS',
            estimated: false,
            logo: <DisneyLogo />,
        },
        {
            id: 'github',
            paymentId: 9,
            day: 18,
            name: 'GitHub Copilot',
            cents: 1812000,
            currency: 'USD',
            estimated: true,
            logo: <GitHubLogo />,
        },
    ],
    2: [
        {
            id: 'prime',
            paymentId: 8,
            day: 12,
            name: 'Prime Video',
            cents: 649000,
            currency: 'ARS',
            estimated: false,
            logo: <PrimeLogo />,
        },
        {
            id: 'figma',
            paymentId: 10,
            day: 24,
            name: 'Figma Pro',
            cents: 2718000,
            currency: 'USD',
            estimated: true,
            logo: <FigmaLogo />,
        },
    ],
    11: [
        {
            id: 'figma',
            paymentId: 10,
            day: 19,
            name: 'Figma Pro',
            cents: 2718000,
            currency: 'USD',
            estimated: true,
            logo: <FigmaLogo />,
        },
        {
            id: 'prime',
            paymentId: 8,
            day: 27,
            name: 'Prime Video',
            cents: 649000,
            currency: 'ARS',
            estimated: false,
            logo: <PrimeLogo />,
        },
    ],
};

const TODAY = '2026-12-15';

function chargesForMonth(month: string): DemoCharge[] {
    const monthNumber = Number(month.slice(5, 7));
    const extra = seasonalExtras[monthNumber] ?? [
        {
            id: 'github',
            paymentId: 9,
            day: 18,
            name: 'GitHub Copilot',
            cents: 1812000,
            currency: 'USD',
            estimated: true,
            logo: <GitHubLogo />,
        },
    ];

    return [...monthlyRecurring, ...extra]
        .sort((a, b) => a.day - b.day)
        .map((sub) => {
            const dueDate = `${month}-${String(sub.day).padStart(2, '0')}`;
            let state: CalendarState = 'upcoming';
            let stateLabel = 'Próximo';
            let status = 'pending';

            if (dueDate < TODAY) {
                state = 'paid';
                stateLabel = 'Pagado';
                status = 'paid';
            } else if (dueDate === TODAY) {
                state = 'due_today';
                stateLabel = 'Vence hoy';
                status = 'pending';
            }

            return {
                id: `${month}-${sub.id}`,
                payment_id: sub.paymentId,
                name: sub.name,
                due_date: dueDate,
                state,
                state_label: stateLabel,
                status,
                currency: sub.currency,
                logo: sub.logo,
                price: {
                    total_cents: sub.cents,
                    total: formatArs(sub.cents),
                    status: 'ok',
                    estimated: sub.estimated && state !== 'paid',
                },
            };
        });
}

const comparePresets = [
    { name: 'ChatGPT Plus', usdCents: 2000 },
    { name: 'Claude Pro', usdCents: 2000 },
    { name: 'Netflix', usdCents: 1200 },
    { name: 'iCloud+', usdCents: 299 },
] as const;

export default function Landing() {
    const [month, setMonth] = useState('2026-12');
    const [filter, setFilter] = useState<'all' | 'USD' | 'ARS'>('all');
    const [presetIndex, setPresetIndex] = useState(0);

    const allCharges = chargesForMonth(month);
    const visibleCharges = filter === 'all' ? allCharges : allCharges.filter((charge) => charge.currency === filter);

    const preset = comparePresets[presetIndex]!;
    const officialRate = 1200; // ARS/USD (ejemplo ilustrativo)
    const mepRate = 1220; // ARS/USD (ejemplo ilustrativo)

    const localBase = preset.usdCents * officialRate;
    const localIva = Math.round(localBase * 0.21);
    const localPercepcion = Math.round(localBase * 0.3);
    const localTotal = localBase + localIva + localPercepcion;

    const mepBase = preset.usdCents * mepRate;
    const mepIva = Math.round(mepBase * 0.21);
    const mepTotal = mepBase + mepIva;
    const savings = localTotal - mepTotal;

    return (
        <main className={styles.page}>
            <div className={styles.inner}>
                <header className={styles.topbar}>
                    <div className="flex items-center gap-2.5">
                        <img src="/icon-192.png" alt="" width={30} height={30} className="size-7.5 rounded-lg" />
                        <span className="text-lg font-bold tracking-tight">Hornero</span>
                    </div>
                    <ButtonLink href="/entrar" variant="secondary">
                        Entrar
                    </ButtonLink>
                </header>

                <section className={styles.hero}>
                    <span className="rounded-full bg-acento px-3 py-1 font-mono text-xs font-semibold tracking-wider text-tinta uppercase">
                        Pagos fijos · Argentina
                    </span>
                    <h1 className="text-4xl leading-[1.03] font-bold tracking-tight text-tinta sm:text-5xl">
                        Tus suscripciones y fijos, en un solo calendario.
                    </h1>
                    <p className="max-w-lg text-base leading-relaxed text-tinta-suave sm:text-lg">
                        Mirá qué vence cada día con impuestos argentinos incluidos y confirmá cada cobro cuando de
                        verdad lo pagás.
                    </p>
                    <div className="flex w-full flex-col gap-2.5 pt-1 sm:w-auto sm:flex-row sm:items-center sm:gap-3">
                        <ButtonLink href="/entrar" size="lg" className="w-full sm:w-auto">
                            Entrar con passkey
                        </ButtonLink>
                        <span className="text-sm text-tinta-suave">Celular primero · También en escritorio</span>
                    </div>
                </section>

                <section className={styles.stageFrame} aria-labelledby="calendario-ejemplo-titulo">
                    <h2 id="calendario-ejemplo-titulo" className="sr-only">
                        Calendario de ejemplo
                    </h2>
                    <div className={styles.filterRow} role="group" aria-label="Filtrar suscripciones de ejemplo">
                        {(
                            [
                                ['all', 'Todo el mes'],
                                ['USD', 'En dólares'],
                                ['ARS', 'En pesos'],
                            ] as const
                        ).map(([key, label]) => (
                            <button
                                key={key}
                                type="button"
                                className={styles.filterChip}
                                aria-pressed={filter === key}
                                onClick={() => setFilter(key)}
                            >
                                {label}
                            </button>
                        ))}
                    </div>

                    <div
                        onClickCapture={(e) => {
                            if (e.target instanceof Element && e.target.closest('a')) {
                                e.preventDefault();
                                e.stopPropagation();
                            }
                        }}
                    >
                        <PaymentCalendar
                            today={TODAY}
                            month={month}
                            onMonthChange={setMonth}
                            charges={visibleCharges}
                        />
                    </div>

                    <p className={styles.stageHint}>
                        Probá cambiar de mes o tocar cualquier día para ver los vencimientos.
                    </p>
                </section>

                <section className={styles.section} aria-labelledby="comparador-titulo">
                    <div className={styles.sectionHead}>
                        <p className="font-mono text-xs font-semibold tracking-widest text-tinta-suave uppercase">
                            IMPUESTOS ARGENTINOS
                        </p>
                        <h2 id="comparador-titulo" className="mt-2 text-3xl font-bold tracking-tight sm:text-4xl">
                            Sabé si te conviene pagar en pesos o con tus dólares.
                        </h2>
                        <p className="mt-2.5 text-base text-tinta-suave">
                            Hornero compara cada suscripción en USD con cotizaciones del día y te muestra el precio
                            final antes de que cierre la tarjeta.
                        </p>
                    </div>

                    <article className={styles.compareCard}>
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <p className="font-mono text-[11px] font-semibold tracking-widest text-tinta-suave uppercase">
                                HORNERO / COMPARADOR · EJEMPLO
                            </p>
                            <span className="text-xs font-medium text-tinta-suave">
                                USD {(preset.usdCents / 100).toLocaleString('es-AR')}
                            </span>
                        </div>

                        <div className="mt-4 flex flex-wrap gap-2">
                            {comparePresets.map((item, i) => (
                                <button
                                    key={item.name}
                                    type="button"
                                    className={styles.filterChip}
                                    aria-pressed={presetIndex === i}
                                    onClick={() => setPresetIndex(i)}
                                >
                                    {item.name}
                                </button>
                            ))}
                        </div>

                        <div className={styles.compareGrid}>
                            <div className={styles.compareCol}>
                                <p className="text-sm font-bold text-tinta">Tarjeta local en pesos</p>
                                <div className={styles.compareRow}>
                                    <span>Base (Oficial)</span>
                                    <span className="tabular-nums">{formatArs(localBase)}</span>
                                </div>
                                <div className={styles.compareRow}>
                                    <span>IVA digital (21 %)</span>
                                    <span className="tabular-nums">{formatArs(localIva)}</span>
                                </div>
                                <div className={styles.compareRow}>
                                    <span>Percepción Ganancias (30 %)</span>
                                    <span className="tabular-nums">{formatArs(localPercepcion)}</span>
                                </div>
                                <p className="mt-auto pt-2 text-2xl font-bold tracking-tight tabular-nums">
                                    {formatArs(localTotal)}
                                </p>
                            </div>

                            <div className={[styles.compareCol, styles.compareColBest].join(' ')}>
                                <div className="flex items-center justify-between gap-2">
                                    <p className="text-sm font-bold text-tinta">Con tus dólares (MEP)</p>
                                    <span className="rounded-full bg-tinta px-2.5 py-0.5 text-[11px] font-semibold text-papel">
                                        Más barata
                                    </span>
                                </div>
                                <div className={styles.compareRow}>
                                    <span>Base (MEP)</span>
                                    <span className="tabular-nums">{formatArs(mepBase)}</span>
                                </div>
                                <div className={styles.compareRow}>
                                    <span>IVA digital (21 %)</span>
                                    <span className="tabular-nums">{formatArs(mepIva)}</span>
                                </div>
                                <div className={styles.compareRow}>
                                    <span>Percepción Ganancias</span>
                                    <span className="tabular-nums">$0,00</span>
                                </div>
                                <p className="mt-auto pt-2 text-2xl font-bold tracking-tight tabular-nums">
                                    {formatArs(mepTotal)}
                                </p>
                            </div>
                        </div>

                        <div className={styles.savingsBar}>
                            <p className="text-sm font-semibold text-tinta">
                                Ahorrás{' '}
                                <span className="rounded-md bg-acento px-1.5 py-0.5 tabular-nums">
                                    {formatArs(savings)}
                                </span>{' '}
                                en {preset.name} pagando con tus dólares.
                            </p>
                            <span className="text-xs text-tinta-suave">
                                Cotizaciones de ejemplo · No incluye comisiones
                            </span>
                        </div>
                    </article>
                </section>

                <section className={styles.section} aria-label="Cómo trabaja Hornero">
                    <div className={styles.principlesGrid}>
                        <article className={styles.principleCard}>
                            <div className={styles.principleTop}>
                                <span className={styles.principleIcon}>
                                    <ReceiptIcon width={20} height={20} />
                                </span>
                                <span className="font-mono text-xs font-semibold text-tinta-suave">01</span>
                            </div>
                            <h3 className="text-lg font-bold tracking-tight">Pesos, dólares y compartidos</h3>
                            <p className="text-sm leading-relaxed text-tinta-suave">
                                Cargá alquiler, internet o suscripciones divididas entre amigos y mirá solo tu parte en
                                pesos reales.
                            </p>
                        </article>

                        <article className={styles.principleCard}>
                            <div className={styles.principleTop}>
                                <span className={styles.principleIcon}>
                                    <CheckCircleIcon width={20} height={20} />
                                </span>
                                <span className="font-mono text-xs font-semibold text-tinta-suave">02</span>
                            </div>
                            <h3 className="text-lg font-bold tracking-tight">Nada pasa a pagado solo</h3>
                            <p className="text-sm leading-relaxed text-tinta-suave">
                                Cada vencimiento espera tu toque. Una vez confirmado, el importe real queda congelado en
                                tu historial para siempre.
                            </p>
                        </article>

                        <article className={styles.principleCard}>
                            <div className={styles.principleTop}>
                                <span className={styles.principleIcon}>
                                    <SettingsIcon width={20} height={20} />
                                </span>
                                <span className="font-mono text-xs font-semibold text-tinta-suave">03</span>
                            </div>
                            <h3 className="text-lg font-bold tracking-tight">Listo en el celu y en la compu</h3>
                            <p className="text-sm leading-relaxed text-tinta-suave">
                                Instalalo como app en tu iPhone, activá avisos antes de cada cierre y entrá con Face ID
                                sin contraseñas.
                            </p>
                        </article>
                    </div>
                </section>

                <section className={styles.ctaBand} aria-label="Empezar">
                    <div className="max-w-lg space-y-2">
                        <p className="font-mono text-xs font-semibold tracking-widest text-tinta/75 uppercase">
                            UN SOLO USUARIO · SIN BANCOS CONECTADOS
                        </p>
                        <h2 className="text-3xl leading-[1.05] font-bold tracking-tight text-tinta sm:text-4xl">
                            Llegá a fin de mes sin sorpresas.
                        </h2>
                        <p className="text-base text-tinta/80">
                            Abrí Hornero con tu passkey desde el celular o el navegador.
                        </p>
                    </div>
                    <ButtonLink href="/entrar" variant="danger" size="lg" className="w-full shrink-0 sm:w-auto">
                        Entrar con passkey
                    </ButtonLink>
                </section>

                <footer className={styles.footer}>
                    <div className="flex items-center gap-2">
                        <img src="/icon-192.png" alt="" width={22} height={22} className="size-5.5 rounded-md" />
                        <span className="font-semibold text-tinta">Hornero</span>
                    </div>
                    <span>Calendario personal de pagos fijos · Hecho en Argentina</span>
                </footer>
            </div>
        </main>
    );
}
