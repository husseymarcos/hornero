import type { ReactNode } from 'react';

import { AlertTriangleIcon, CheckCircleIcon, InfoIcon, XCircleIcon } from './icons';

export type NoticeTone = 'info' | 'success' | 'warning' | 'error';

interface ToneStyle {
    label: string;
    icon: typeof InfoIcon;
    container: string;
    iconClass: string;
}

const tones: Record<NoticeTone, ToneStyle> = {
    info: {
        label: 'Aviso',
        icon: InfoIcon,
        container: 'border-tinta/30 bg-tinta/5',
        iconClass: 'text-tinta',
    },
    success: {
        label: 'Listo',
        icon: CheckCircleIcon,
        container: 'border-exito/40 bg-exito/10',
        iconClass: 'text-exito',
    },
    warning: {
        label: 'Atención',
        icon: AlertTriangleIcon,
        container: 'border-alerta/40 bg-alerta/10',
        iconClass: 'text-alerta',
    },
    error: {
        label: 'Error',
        icon: XCircleIcon,
        container: 'border-error/40 bg-error/10',
        iconClass: 'text-error',
    },
};

interface NoticeProps {
    tone?: NoticeTone;
    title?: ReactNode;
    children: ReactNode;
    className?: string;
}

export default function Notice({ tone = 'info', title, children, className }: NoticeProps) {
    const style = tones[tone];
    const Icon = style.icon;

    return (
        <div
            role={tone === 'error' ? 'alert' : 'status'}
            className={['flex items-start gap-3 rounded-xl border-2 px-3.5 py-3 text-tinta', style.container, className]
                .filter(Boolean)
                .join(' ')}
        >
            <Icon className={['mt-0.5 size-5 shrink-0', style.iconClass].join(' ')} />
            <div className="min-w-0 text-sm">
                <p className="font-semibold">{title ?? style.label}</p>
                <div className="mt-0.5">{children}</div>
            </div>
        </div>
    );
}
