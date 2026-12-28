import styles from './Notice.module.css';
import type { ReactNode } from 'react';

import { AlertTriangleIcon, CheckCircleIcon, InfoIcon, XCircleIcon } from './icons';

export type NoticeTone = 'info' | 'success' | 'warning' | 'error';

interface ToneStyle {
    label: string;
    icon: typeof InfoIcon;
}

const tones: Record<NoticeTone, ToneStyle> = {
    info: {
        label: 'Aviso',
        icon: InfoIcon,
    },
    success: {
        label: 'Listo',
        icon: CheckCircleIcon,
    },
    warning: {
        label: 'Atención',
        icon: AlertTriangleIcon,
    },
    error: {
        label: 'Error',
        icon: XCircleIcon,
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
            data-tone={tone}
            className={[styles.bubble, className].filter(Boolean).join(' ')}
        >
            <Icon className="size-[30px] shrink-0 rounded-full bg-acento p-1.5" />
            <div className="min-w-0 text-sm">
                <span className={title == null ? 'sr-only' : 'font-semibold'}>{title ?? style.label}</span>
                <div>{children}</div>
            </div>
        </div>
    );
}
