export interface PushSubscriptionView {
    id: number;
    name: string;
    created_at: string;
}

function csrfToken() {
    return document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
}

async function requestJSON<T>(url: string, method: string, body?: unknown): Promise<T> {
    const response = await fetch(url, {
        method,
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-CSRF-TOKEN': csrfToken(),
        },
        body: body === undefined ? undefined : JSON.stringify(body),
    });
    let payload: unknown = null;
    try {
        payload = await response.json();
    } catch {
        payload = null;
    }
    if (!response.ok) {
        const message =
            payload &&
            typeof payload === 'object' &&
            'message' in payload &&
            typeof payload.message === 'string' &&
            payload.message
                ? payload.message
                : 'No se pudo completar la operación.';
        throw new Error(message);
    }
    return payload as T;
}

export function pushSupported(): boolean {
    if (typeof window === 'undefined' || typeof navigator === 'undefined') {
        return false;
    }
    return 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;
}

export function isIosDevice(): boolean {
    if (typeof navigator === 'undefined') {
        return false;
    }
    return /iPhone|iPad|iPod/i.test(navigator.userAgent);
}

export function iosVersion(): { major: number; minor: number } | null {
    if (typeof navigator === 'undefined') {
        return null;
    }
    const match = navigator.userAgent.match(/OS (\d+)[_.](\d+)/i);
    if (!match) {
        return null;
    }
    return { major: Number(match[1]), minor: Number(match[2]) };
}

export function isStandalone(): boolean {
    if (typeof window === 'undefined' || typeof navigator === 'undefined') {
        return false;
    }
    const standalone =
        window.matchMedia?.('(display-mode: standalone)').matches ||
        (navigator as Navigator & { standalone?: boolean }).standalone === true;
    return standalone;
}

export function iosPushHelp(): string | null {
    if (!isIosDevice()) {
        return null;
    }
    const messages: string[] = [];
    const version = iosVersion();
    if (version && (version.major < 16 || (version.major === 16 && version.minor < 4))) {
        messages.push('Los avisos en iPhone necesitan iOS 16.4 o posterior.');
    }
    if (!isStandalone()) {
        messages.push(
            'Para activarlos, tocá Compartir y después “Agregar a inicio” para instalar Hornero en la pantalla de inicio.',
        );
    }
    return messages.length > 0 ? messages.join(' ') : null;
}

function urlBase64ToArrayBuffer(value: string): ArrayBuffer {
    const base64 = value.replace(/-/g, '+').replace(/_/g, '/');
    const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, '=');
    const binary = atob(padded);
    const bytes = new Uint8Array(binary.length);
    for (let index = 0; index < binary.length; index++) {
        bytes[index] = binary.charCodeAt(index);
    }
    return bytes.buffer as ArrayBuffer;
}

export async function activatePush(vapidPublicKey: string): Promise<PushSubscriptionView> {
    if (!pushSupported()) {
        throw new Error(iosPushHelp() ?? 'Este navegador no permite avisos.');
    }
    const help = iosPushHelp();
    if (help) {
        throw new Error(help);
    }
    if (!vapidPublicKey) {
        throw new Error('Faltan las claves VAPID. Generá las con `go run . push:keys` y guardalas en .env.');
    }

    const permission = await Notification.requestPermission();
    if (permission !== 'granted') {
        throw new Error('No diste permiso para mostrar avisos.');
    }

    let registration = await navigator.serviceWorker.getRegistration('/');
    if (!registration) {
        registration = await navigator.serviceWorker.register('/sw.js', { scope: '/' });
    }
    await navigator.serviceWorker.ready;

    let subscription = await registration.pushManager.getSubscription();
    if (!subscription) {
        subscription = await registration.pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: urlBase64ToArrayBuffer(vapidPublicKey),
        });
    }

    const serialized = subscription.toJSON();
    const p256dh = serialized.keys?.p256dh;
    const auth = serialized.keys?.auth;
    if (!serialized.endpoint || !p256dh || !auth) {
        throw new Error('No se pudo preparar la suscripción del navegador.');
    }

    const result = await requestJSON<{ subscription: PushSubscriptionView }>('/ajustes/avisos', 'POST', {
        endpoint: serialized.endpoint,
        keys: { p256dh, auth },
    });
    return result.subscription;
}

export async function deletePushSubscription(id: number): Promise<void> {
    await requestJSON(`/ajustes/avisos/${id}`, 'DELETE');
}

export async function sendTestPush(): Promise<number> {
    const result = await requestJSON<{ sent: number }>('/ajustes/avisos/prueba', 'POST', {});
    return result.sent;
}
