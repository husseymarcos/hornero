import type { ReactNode } from 'react';

import { InboxIcon } from './icons';

interface EmptyStateProps {
    icon?: ReactNode;
    title: string;
    description?: ReactNode;
    action?: ReactNode;
    className?: string;
}

export default function EmptyState({ icon, title, description, action, className }: EmptyStateProps) {
    return (
        <section
            className={[
                'flex flex-col items-center justify-center rounded-2xl border-2 border-dashed border-borde bg-papel px-5 py-10 text-center',
                className,
            ]
                .filter(Boolean)
                .join(' ')}
        >
            <div
                aria-hidden="true"
                className="mb-3 flex size-14 items-center justify-center rounded-2xl bg-acento text-tinta"
            >
                {icon ?? <InboxIcon className="size-7" />}
            </div>
            <h2 className="text-lg font-bold text-tinta">{title}</h2>
            {description ? <p className="mt-1 max-w-sm text-base text-tinta-suave">{description}</p> : null}
            {action ? <div className="mt-5">{action}</div> : null}
        </section>
    );
}
