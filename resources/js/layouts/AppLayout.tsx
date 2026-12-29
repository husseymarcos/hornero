import { Link } from '@inertiajs/react';
import { useEffect } from 'react';
import type { ReactNode } from 'react';

import OfflineBanner from '../components/OfflineBanner';
import { HomeIcon, PlusIcon, SettingsIcon } from '../components/icons';
import { requestOfflineCopy, useOffline } from '../offline';

type Section = 'inicio' | 'agregar' | 'ajustes';

const items = [
    { key: 'inicio', href: '/', label: 'Inicio', icon: HomeIcon },
    { key: 'agregar', href: '/agregar', label: 'Agregar', icon: PlusIcon },
    { key: 'ajustes', href: '/ajustes', label: 'Ajustes', icon: SettingsIcon },
] as const;

interface AppLayoutProps {
    active?: Section;
    children: ReactNode;
}

export default function AppLayout({ active, children }: AppLayoutProps) {
    const { offline } = useOffline();

    useEffect(() => {
        if (!offline) {
            requestOfflineCopy();
        }
    }, [offline]);

    return (
        <div className="flex min-h-dvh flex-col bg-papel text-tinta">
            <a
                href="#contenido"
                className="sr-only focus:not-sr-only focus:absolute focus:top-[calc(env(safe-area-inset-top)+0.75rem)] focus:left-4 focus:z-50 focus:rounded-xl focus:border-2 focus:border-tinta focus:bg-acento focus:px-4 focus:py-2 focus:text-base focus:font-semibold focus:text-tinta"
            >
                Saltar al contenido
            </a>

            <header className="sticky top-0 z-20 border-b border-borde/40 bg-papel/95 pt-[env(safe-area-inset-top)] backdrop-blur">
                <div className="mx-auto flex h-14 w-full max-w-2xl items-center gap-2.5 px-4 sm:px-6">
                    <img src="/favicon.svg" alt="" width={32} height={32} className="size-8 rounded-[10px]" />
                    <span className="text-lg font-bold tracking-tight">Hornero</span>
                </div>
            </header>

            <main
                id="contenido"
                tabIndex={-1}
                className="mx-auto w-full max-w-2xl flex-1 px-4 pt-5 pb-[calc(5.5rem+env(safe-area-inset-bottom))] focus:outline-none sm:px-6 sm:pt-8"
            >
                <OfflineBanner />
                {children}
            </main>

            <nav
                aria-label="Navegación principal"
                className="fixed inset-x-0 bottom-0 z-20 border-t border-borde/40 bg-papel/95 pb-[env(safe-area-inset-bottom)] backdrop-blur"
            >
                <ul className="mx-auto grid w-full max-w-md grid-cols-3 gap-1 px-3 py-1.5 sm:px-4">
                    {items.map((item) => {
                        const Icon = item.icon;
                        const isActive = item.key === active;

                        return (
                            <li key={item.key}>
                                <Link
                                    href={item.href}
                                    aria-current={isActive ? 'page' : undefined}
                                    className={[
                                        'flex min-h-12 flex-col items-center justify-center gap-0.5 rounded-xl text-sm font-medium transition-colors',
                                        isActive
                                            ? 'bg-acento text-tinta'
                                            : 'text-tinta-suave hover:bg-tinta/5 hover:text-tinta',
                                    ].join(' ')}
                                >
                                    <Icon className="size-6" />
                                    <span>{item.label}</span>
                                </Link>
                            </li>
                        );
                    })}
                </ul>
            </nav>
        </div>
    );
}
