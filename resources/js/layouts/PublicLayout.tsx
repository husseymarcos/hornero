import { useEffect } from 'react';
import type { ReactNode } from 'react';

import { clearOfflineCopies } from '../offline';

interface PublicLayoutProps {
    title: string;
    description?: ReactNode;
    children: ReactNode;
}

export default function PublicLayout({ title, description, children }: PublicLayoutProps) {
    useEffect(() => {
        clearOfflineCopies();
    }, []);

    return (
        <main className="flex min-h-dvh flex-col items-center justify-center bg-papel px-4 py-10 text-tinta">
            <div className="flex w-full max-w-sm flex-col gap-6">
                <header className="flex flex-col items-center gap-3 text-center">
                    <img src="/favicon.svg" alt="" width={48} height={48} className="size-12 rounded-2xl" />
                    <div className="flex flex-col gap-1">
                        <p className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">Hornero</p>
                        <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">{title}</h1>
                    </div>
                    {description ? <p className="text-base text-tinta-suave">{description}</p> : null}
                </header>
                {children}
            </div>
        </main>
    );
}
