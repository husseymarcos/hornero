/**
 * Adapted from Curve UI's Payment calendar (https://curveui.com/components/payment-calendar).
 * Copyright (c) 2026 Curve UI. MIT licence: see ../LICENSE.md.
 *
 * Hornero changes: charges and states come from the server, prices are final
 * ARS amounts in es-AR, the week starts on Monday, copy and screen-reader text
 * are Spanish, and "today" is the Buenos Aires date sent by the server.
 */
'use client';

import { Link } from '@inertiajs/react';
import { Check, ChevronLeft, ChevronRight, Clock, Minus, TriangleAlert } from 'lucide-react';
import { animate } from 'motion/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import type { HTMLAttributes, KeyboardEvent, PointerEvent as ReactPointerEvent, ReactNode } from 'react';

import { SlotText } from '../slot-text/slot-text';
import { addDays, addMonths, firstOfMonth, monthOf, sameDay, show, weeksOf } from './dates';
import { mountSheet, pull, type Sheet } from './peel';
import styles from './payment-calendar.module.css';

export type CalendarState = 'upcoming' | 'due_today' | 'overdue' | 'paid' | 'omitted';

export interface CalendarPrice {
    status: 'ok' | 'missing_quote';
    total_cents: number;
    total: string;
    estimated: boolean;
    missing_quote?: string;
}

export interface CalendarCharge {
    id: string;
    payment_id: number;
    charge_id?: number;
    name: string;
    due_date: string;
    state: CalendarState;
    state_label: string;
    status: string;
    price: CalendarPrice;
    logo?: ReactNode;
}

export interface PaymentCalendarProps extends Omit<HTMLAttributes<HTMLDivElement>, 'onChange'> {
    charges: CalendarCharge[];
    /** "2026-12". Controlled by the server. */
    month: string;
    /** "2026-12-27" from the server, in America/Argentina/Buenos_Aires. */
    today: string;
    onMonthChange: (month: string) => void;
    navigating?: boolean;
    locale?: string;
}

const LEAN_START = 0.24;
const ENOUGH = 0.1;

function formatARS(cents: number) {
    const negative = cents < 0;
    const value = Math.abs(Math.trunc(cents));
    const whole = Math.floor(value / 100);
    const fraction = String(value % 100).padStart(2, '0');
    const grouped = String(whole).replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    return `${negative ? '-' : ''}$${grouped},${fraction}`;
}

function priceText(charge: CalendarCharge) {
    return charge.price.status === 'ok' ? charge.price.total : 'Sin cotización';
}

function reducedMotion() {
    return typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

function dominantState(charges: CalendarCharge[]): CalendarState {
    for (const state of ['overdue', 'due_today', 'upcoming', 'paid', 'omitted'] as const) {
        if (charges.some((charge) => charge.state === state)) {
            return state;
        }
    }
    return 'upcoming';
}

const Tile = ({ charge, className }: { charge: CalendarCharge; className?: string }) => (
    <span className={[styles.tile, className].filter(Boolean).join(' ')} aria-hidden="true">
        {charge.logo ?? (charge.name.trim().slice(0, 1).toUpperCase() || '•')}
    </span>
);

export function PaymentCalendar({
    charges,
    month,
    today,
    onMonthChange,
    navigating = false,
    locale = 'es-AR',
    className,
    ...rest
}: PaymentCalendarProps) {
    const [selectedDay, setSelectedDay] = useState<string | null>(null);
    const [cursor, setCursor] = useState(() => (monthOf(today) === month ? today : firstOfMonth(month)));
    const [moving, setMoving] = useState(false);
    const page = useRef<HTMLDivElement>(null);
    const stage = useRef<HTMLDivElement>(null);
    const under = useRef<HTMLDivElement>(null);
    const sheet = useRef<Sheet | null>(null);
    const run = useRef<{ stop: () => void; done: () => void } | null>(null);
    const hold = useRef<{
        x: number;
        y: number;
        id: number;
        p: number;
        lean: number;
        moved: boolean;
        taken: boolean;
    } | null>(null);
    const pendingFocus = useRef<string | null>(null);

    const byDay = useMemo(() => {
        const map = new Map<string, CalendarCharge[]>();
        for (const charge of charges) {
            const list = map.get(charge.due_date) ?? [];
            list.push(charge);
            map.set(charge.due_date, list);
        }
        return map;
    }, [charges]);
    const weeks = useMemo(() => weeksOf(month, 1), [month]);
    const monthName = useMemo(() => show(`${month}-01`, locale, { month: 'long' }), [locale, month]);
    const year = month.slice(0, 4);
    const focusableDay = monthOf(cursor) === month ? cursor : monthOf(today) === month ? today : firstOfMonth(month);

    useEffect(() => {
        setSelectedDay(null);
        setCursor((previous) =>
            monthOf(previous) === month || pendingFocus.current
                ? previous
                : monthOf(today) === month
                  ? today
                  : firstOfMonth(month),
        );
    }, [month, today]);

    useEffect(() => {
        const target = pendingFocus.current;
        if (!target || monthOf(target) !== month) {
            return;
        }
        pendingFocus.current = null;
        setCursor(target);
        page.current?.querySelector<HTMLButtonElement>(`[data-day="${target}"]`)?.focus({ preventScroll: true });
    }, [month]);

    const clear = () => {
        sheet.current?.dispose();
        sheet.current = null;
        run.current = null;
        setMoving(false);
    };
    const settle = () => {
        if (run.current) {
            run.current.stop();
            run.current.done();
        }
    };
    const play = (ms: number, ease: [number, number, number, number], step: (q: number) => void, done: () => void) => {
        const animation = animate(0, 1, {
            duration: ms / 1000,
            ease,
            onUpdate: step,
            onComplete: () => run.current?.done(),
        });
        run.current = { stop: () => animation.stop(), done };
    };
    const lift = (): Sheet | null => {
        if (!stage.current || !under.current || !page.current) {
            return null;
        }
        sheet.current = mountSheet(stage.current, under.current, page.current, styles.sheet!, styles.behind!);
        return sheet.current;
    };
    const ready = (): Sheet | null => {
        if (sheet.current) return sheet.current;
        if (reducedMotion()) return null;
        const lifted = lift();
        lifted?.draw(0, -LEAN_START, 0);
        return lifted;
    };
    const tearOff = (p: number, lean: number) => {
        const h = page.current?.offsetHeight ?? 0;
        const end = h * 1.12;
        play(
            p ? 560 : 620,
            p ? [0.3, 0.15, 0.3, 1] : [0.36, 0.1, 0.3, 1],
            (q) => {
                const at = p + (end - p) * q;
                sheet.current?.draw(at, lean + (-0.07 - lean) * q, Math.min(1, Math.max(0, (at / h - 0.72) / 0.4)));
            },
            () => {
                hold.current = null;
                clear();
            },
        );
    };
    const turnTo = (next: string, animatePeel: boolean) => {
        if (navigating || next === month) return;
        settle();
        if (!animatePeel || reducedMotion() || !page.current || !stage.current) {
            onMonthChange(next);
            return;
        }
        clear();
        const lifted = ready();
        if (!lifted) {
            onMonthChange(next);
            return;
        }
        setMoving(true);
        onMonthChange(next);
        tearOff(0, -LEAN_START);
    };

    useEffect(
        () => () => {
            run.current?.stop();
            sheet.current?.dispose();
            sheet.current = null;
            run.current = null;
        },
        [],
    );

    const grab = (e: ReactPointerEvent<HTMLButtonElement>) => {
        if (e.button || reducedMotion() || navigating) return;
        settle();
        e.currentTarget.setPointerCapture(e.pointerId);
        hold.current = {
            x: e.clientX,
            y: e.clientY,
            id: e.pointerId,
            p: 0,
            lean: -LEAN_START,
            moved: false,
            taken: false,
        };
        ready();
    };
    const drag = (e: ReactPointerEvent<HTMLButtonElement>) => {
        const h = hold.current;
        if (!h || h.id !== e.pointerId || h.taken || !page.current) return;
        const zoom = page.current.getBoundingClientRect().width / page.current.offsetWidth || 1;
        const dx = (e.clientX - h.x) / zoom;
        const dy = (e.clientY - h.y) / zoom;
        if (!h.moved) {
            if (Math.hypot(dx, dy) < 4) return;
            h.moved = true;
            ready();
            setMoving(true);
        }
        const tall = page.current.offsetHeight;
        const next = pull(dx, dy, tall);
        h.p = next.p;
        h.lean = next.lean;
        sheet.current?.draw(h.p, h.lean, 0);
        if (Math.hypot(Math.min(0, dx), Math.min(0, dy)) < tall * ENOUGH) return;
        h.taken = true;
        const nextMonth = addMonths(month, 1);
        if (onMonthChange && nextMonth !== month) {
            onMonthChange(nextMonth);
        }
        tearOff(h.p, h.lean);
    };
    const drop = (e: ReactPointerEvent<HTMLButtonElement>) => {
        const h = hold.current;
        if (!h || h.id !== e.pointerId || h.taken) return;
        if (!h.moved) {
            hold.current = null;
            return;
        }
        const { p, lean } = h;
        play(
            260,
            [0.22, 1, 0.36, 1],
            (q) => sheet.current?.draw(p * (1 - q), lean, 0),
            () => {
                hold.current = null;
                clear();
            },
        );
    };
    const press = () => {
        if (hold.current?.moved) {
            hold.current = null;
            return;
        }
        hold.current = null;
        turnTo(addMonths(month, 1), true);
    };

    const selectDay = (day: string) => {
        setCursor(day);
        setSelectedDay(day);
    };

    const keys = (e: KeyboardEvent<HTMLDivElement>) => {
        if (e.key === 'Escape' && selectedDay) {
            e.preventDefault();
            setSelectedDay(null);
            return;
        }
        const targetDay = (e.target as HTMLElement).dataset.day;
        const here = targetDay ?? focusableDay;
        const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[e.key];
        let next: string | null = null;
        let monthStep: -1 | 1 | 0 = 0;
        if (step !== undefined) {
            next = addDays(here, step);
        } else if (e.key === 'Home') {
            next = firstOfMonth(month);
        } else if (e.key === 'End') {
            next = addDays(firstOfMonth(addMonths(month, 1)), -1);
        } else if (e.key === 'PageUp') {
            next = sameDay(here, addMonths(month, -1));
            monthStep = -1;
        } else if (e.key === 'PageDown') {
            next = sameDay(here, addMonths(month, 1));
            monthStep = 1;
        }
        if (!next) return;
        e.preventDefault();
        setCursor(next);
        if (monthOf(next) !== month) {
            pendingFocus.current = next;
            const by = monthStep || (next < firstOfMonth(month) ? -1 : 1);
            turnTo(addMonths(month, by), true);
            return;
        }
        page.current?.querySelector<HTMLButtonElement>(`[data-day="${next}"]`)?.focus({ preventScroll: true });
    };

    const pendingMonth = charges.filter((charge) => charge.state !== 'paid' && charge.state !== 'omitted');
    const selectedCharges = selectedDay ? (byDay.get(selectedDay) ?? []) : [];
    const listed = selectedDay ? selectedCharges : charges;
    const hasMissing = pendingMonth.some((charge) => charge.price.status !== 'ok');
    const totalCents = (selectedDay ? selectedCharges : pendingMonth).reduce(
        (sum, charge) => sum + (charge.price.status === 'ok' ? charge.price.total_cents : 0),
        0,
    );
    const caption = selectedDay
        ? `Cobros del ${show(selectedDay, locale, { weekday: 'long', day: 'numeric' })}`
        : hasMissing
          ? `Falta una cotización en ${monthName}`
          : pendingMonth.length
            ? `Pendiente en ${monthName}`
            : charges.length
              ? `Pagado en ${monthName}`
              : `Sin cobros en ${monthName}`;
    const listTitle = selectedDay
        ? `Cobros del ${show(selectedDay, locale, { weekday: 'long', day: 'numeric' })}`
        : `Cobros de ${monthName}`;
    const totalValue: number | string = hasMissing && totalCents === 0 ? 'Sin cotización' : totalCents;
    const spokenTotal = typeof totalValue === 'number' ? `${caption}: ${formatARS(totalValue)}` : caption;

    const dayLabel = (day: string, here: CalendarCharge[]) => {
        const dateText = show(day, locale, { weekday: 'long', month: 'long', day: 'numeric' });
        if (!here.length) return `${dateText}. Sin cobros.`;
        const countText = here.length === 1 ? '1 cobro' : `${here.length} cobros`;
        const parts = here.map((charge) => `${charge.name}: ${priceText(charge)}, ${charge.state_label}`);
        return `${dateText}. ${countText}. ${parts.join('. ')}.`;
    };

    const iconFor = (state: CalendarState): ReactNode => {
        if (state === 'overdue') return <TriangleAlert aria-hidden="true" />;
        if (state === 'paid') return <Check aria-hidden="true" />;
        if (state === 'due_today') return <Clock aria-hidden="true" />;
        if (state === 'omitted') return <Minus aria-hidden="true" />;
        return null;
    };

    return (
        <div className={[styles.root, className].filter(Boolean).join(' ')} {...rest}>
            <div className={styles.sum}>
                <SlotText
                    className={styles.total}
                    value={totalValue}
                    duration={0.22}
                    stagger={0.008}
                    spins={0}
                    format={(value) => formatARS(value)}
                    announce={false}
                />
                <p className={styles.caption}>{caption}</p>
                <p className={styles.spoken} aria-live="polite">
                    {spokenTotal}
                </p>
            </div>

            <div className={styles.pad} data-moving={moving || undefined}>
                <span className={styles.binding} aria-hidden="true" />
                <div ref={page} className={`${styles.sheet} ${styles.page}`}>
                    <div data-row="" className={styles.head}>
                        <h3 aria-live="off">
                            {monthName} <span>{year}</span>
                        </h3>
                        <button
                            type="button"
                            aria-label="Mes anterior"
                            onClick={() => turnTo(addMonths(month, -1), true)}
                            disabled={navigating}
                        >
                            <ChevronLeft aria-hidden="true" />
                        </button>
                        <button
                            type="button"
                            aria-label="Mes siguiente"
                            onPointerDown={() => {
                                if (!run.current && !reducedMotion()) ready();
                            }}
                            onPointerLeave={() => {
                                if (sheet.current && !run.current && !hold.current) clear();
                            }}
                            onPointerCancel={() => {
                                if (sheet.current && !run.current && !hold.current) clear();
                            }}
                            onClick={() => turnTo(addMonths(month, 1), true)}
                            disabled={navigating}
                        >
                            <ChevronRight aria-hidden="true" />
                        </button>
                    </div>
                    <div
                        role="grid"
                        aria-label={`Calendario de cobros de ${monthName} de ${year}`}
                        className={styles.grid}
                        onKeyDown={keys}
                    >
                        <div role="row" className={styles.names}>
                            {weeks[0]!.map((day) => (
                                <span key={day} role="columnheader" aria-label={show(day, locale, { weekday: 'long' })}>
                                    {show(day, locale, { weekday: 'short' })}
                                </span>
                            ))}
                        </div>
                        {weeks.map((week) => (
                            <div key={week[0]} role="row" data-row="" className={styles.week}>
                                {week.map((day) => {
                                    if (monthOf(day) !== month) {
                                        return (
                                            <span key={day} role="gridcell" aria-hidden="true" className={styles.other}>
                                                {Number(day.slice(8))}
                                            </span>
                                        );
                                    }
                                    const here = byDay.get(day) ?? [];
                                    const selected = selectedDay === day;
                                    const state = dominantState(here);
                                    return (
                                        <span
                                            key={day}
                                            role="gridcell"
                                            aria-selected={selected}
                                            className={styles.cell}
                                            data-on={selected || undefined}
                                        >
                                            <button
                                                type="button"
                                                data-day={day}
                                                tabIndex={day === focusableDay ? 0 : -1}
                                                aria-current={day === today ? 'date' : undefined}
                                                className={styles.day}
                                                onClick={() => selectDay(day)}
                                                aria-label={dayLabel(day, here)}
                                            >
                                                {here.length ? (
                                                    <span
                                                        className={styles.stickers}
                                                        data-many={here.length > 1 || undefined}
                                                    >
                                                        {here.slice(0, 2).map((charge) => (
                                                            <span
                                                                key={charge.id}
                                                                className={styles.sticker}
                                                                data-state={charge.state}
                                                            >
                                                                <Tile charge={charge} />
                                                            </span>
                                                        ))}
                                                        <span
                                                            className={styles.tag}
                                                            data-state={state}
                                                            aria-hidden="true"
                                                        >
                                                            {iconFor(state)}
                                                            {Number(day.slice(8))}
                                                        </span>
                                                        {here.length > 1 ? (
                                                            <span className={styles.count} aria-hidden="true">
                                                                {here.length}
                                                            </span>
                                                        ) : null}
                                                    </span>
                                                ) : (
                                                    <span className={styles.number}>{Number(day.slice(8))}</span>
                                                )}
                                            </button>
                                        </span>
                                    );
                                })}
                            </div>
                        ))}
                    </div>
                </div>
                <div ref={under} className={styles.under} aria-hidden="true" />
                <button
                    type="button"
                    tabIndex={-1}
                    className={styles.corner}
                    aria-label="Pelar la hoja para ir al mes siguiente"
                    onPointerDown={grab}
                    onPointerMove={drag}
                    onPointerUp={drop}
                    onPointerCancel={drop}
                    onClick={press}
                />
                <div ref={stage} className={styles.stage} aria-hidden="true" />
            </div>

            <div className={styles.list}>
                <p className={styles.listHead}>
                    <span>{listTitle}</span>
                    {selectedDay ? (
                        <button type="button" onClick={() => setSelectedDay(null)}>
                            Ver el mes
                        </button>
                    ) : null}
                </p>
                {listed.length ? (
                    <ul key={`${month}-${selectedDay ?? 'mes'}`}>
                        {listed.map((charge) => (
                            <li key={charge.id}>
                                <Link
                                    href={`/pagos/${charge.payment_id}`}
                                    className={styles.item}
                                    aria-label={`${charge.name}. ${charge.state_label}. ${priceText(charge)}. Abrir detalle.`}
                                >
                                    <Tile charge={charge} className={styles.small} />
                                    <span className={styles.who}>
                                        <span>{charge.name}</span>
                                        <span data-state={charge.state}>
                                            {charge.state_label} ·{' '}
                                            {show(charge.due_date, locale, {
                                                weekday: 'short',
                                                month: 'short',
                                                day: 'numeric',
                                            })}
                                        </span>
                                    </span>
                                    <span className={styles.amount}>
                                        {priceText(charge)}
                                        {charge.price.status === 'ok' && charge.price.estimated ? (
                                            <span className={styles.estimated}>Estimado</span>
                                        ) : null}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <p className={styles.none}>{selectedDay ? 'No hay cobros este día.' : 'No hay cobros este mes.'}</p>
                )}
            </div>
        </div>
    );
}

export default PaymentCalendar;
