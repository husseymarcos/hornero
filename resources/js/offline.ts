import { router } from '@inertiajs/react';
import { useSyncExternalStore } from 'react';

type Listener = () => void;

const listeners = new Set<Listener>();
let reconnected = false;

function emit() {
    for (const listener of listeners) {
        listener();
    }
}

function handleOnline() {
    reconnected = true;
    emit();
}

function handleOffline() {
    reconnected = false;
    emit();
}

if (typeof window !== 'undefined') {
    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);
}

function subscribe(listener: Listener) {
    listeners.add(listener);
    return () => {
        listeners.delete(listener);
    };
}

function cachedAtFromDocument(): string | null {
    if (typeof document === 'undefined') {
        return null;
    }
    return document.querySelector<HTMLMetaElement>('meta[name="hornero-cached-at"]')?.content ?? null;
}

function offlineSnapshot(): boolean {
    if (typeof navigator === 'undefined') {
        return false;
    }
    if (!navigator.onLine) {
        return true;
    }
    return cachedAtFromDocument() !== null && !reconnected;
}

export function isOfflineNow(): boolean {
    return offlineSnapshot();
}

const months = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'];

export function formatCachedAt(iso: string): string {
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return '';
    }
    const parts = new Intl.DateTimeFormat('en-CA', {
        timeZone: 'America/Argentina/Buenos_Aires',
        day: '2-digit',
        month: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        hourCycle: 'h23',
    }).formatToParts(date);
    const value = (type: Intl.DateTimeFormatPartTypes) => parts.find((part) => part.type === type)?.value ?? '';
    const month = months[Number(value('month')) - 1] ?? '';
    return `${Number(value('day'))} ${month}, ${value('hour')}:${value('minute')}`;
}

export function useOffline() {
    const offline = useSyncExternalStore(subscribe, offlineSnapshot, () => false);
    const cachedAt = cachedAtFromDocument();
    return {
        offline,
        cachedAt,
        cachedLabel: cachedAt ? formatCachedAt(cachedAt) : null,
    };
}

function registerServiceWorker() {
    if (typeof navigator === 'undefined' || !('serviceWorker' in navigator) || !import.meta.env.PROD) {
        return;
    }
    void navigator.serviceWorker.register('/sw.js', { scope: '/' }).catch(() => {
        // La app sigue funcionando en línea aunque el navegador no lo permita.
    });
}

function installFormGuard() {
    if (typeof document === 'undefined') {
        return;
    }
    document.addEventListener(
        'submit',
        (event) => {
            if (isOfflineNow()) {
                event.preventDefault();
                event.stopImmediatePropagation();
            }
        },
        true,
    );
}

function installNavigationGuard() {
    router.on('before', (event) => {
        if (!isOfflineNow()) {
            return;
        }
        const visit = event.detail.visit;
        const method = (visit.method ?? 'get').toLowerCase();
        if (visit.prefetch) {
            return false;
        }
        if (method !== 'get' && method !== 'query') {
            return false;
        }
        const target = visit.url;
        if (target && target.origin === window.location.origin) {
            window.location.assign(target.href);
        }
        return false;
    });
    router.on('navigate', () => {
        if (!isOfflineNow()) {
            requestOfflineCopy();
        }
    });
}

export function setupOffline() {
    registerServiceWorker();
    installFormGuard();
    installNavigationGuard();
}

function isCacheableCopyPath(path: string): boolean {
    return path === '/' || /^\/pagos\/\d+$/.test(path);
}

export function requestOfflineCopy() {
    if (typeof window === 'undefined' || typeof navigator === 'undefined' || !('serviceWorker' in navigator)) {
        return;
    }
    if (!navigator.onLine) {
        return;
    }
    const path = window.location.pathname;
    if (!isCacheableCopyPath(path)) {
        return;
    }
    void navigator.serviceWorker.ready
        .then((registration) => {
            const worker = navigator.serviceWorker.controller ?? registration.active;
            worker?.postMessage({ type: 'cache-page', url: path });
        })
        .catch(() => {
            // Sin service worker no hay copia sin conexión.
        });
}

export function clearOfflineCopies() {
    if (typeof navigator !== 'undefined' && 'serviceWorker' in navigator) {
        navigator.serviceWorker.controller?.postMessage({ type: 'clear-personal' });
        void navigator.serviceWorker
            .getRegistration()
            .then((registration) => registration?.active?.postMessage({ type: 'clear-personal' }))
            .catch(() => {});
    }
    if (typeof caches !== 'undefined') {
        void caches
            .keys()
            .then((keys) =>
                Promise.all(keys.filter((key) => key.startsWith('hornero-data-')).map((key) => caches.delete(key))),
            )
            .catch(() => {});
    }
}

export function shouldShowIosInstallHelp(): boolean {
    if (typeof window === 'undefined' || typeof navigator === 'undefined') {
        return false;
    }
    if (!/iPhone/i.test(navigator.userAgent)) {
        return false;
    }
    const standalone =
        window.matchMedia?.('(display-mode: standalone)').matches ||
        (navigator as Navigator & { standalone?: boolean }).standalone === true;
    return !standalone;
}
