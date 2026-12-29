const VERSION = __HORNERO_VERSION__;
const PRECACHE = __HORNERO_PRECACHE__;

const CACHE_PREFIX = 'hornero-';
const STATIC_CACHE = `${CACHE_PREFIX}static-${VERSION}`;
const DATA_CACHE = `${CACHE_PREFIX}data-${VERSION}`;

const OFFLINE_HTML = `<!doctype html>
<html lang="es-AR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>Sin conexión · Hornero</title>
<style>
html, body { height: 100%; margin: 0; }
body { display: grid; place-items: center; background: #FBF9F0; color: #1B1A16; font-family: system-ui, -apple-system, sans-serif; padding: 24px; box-sizing: border-box; }
main { max-width: 22rem; text-align: center; }
img { width: 48px; height: 48px; border-radius: 12px; }
h1 { margin: 16px 0 8px; font-size: 1.5rem; }
p { margin: 8px 0 0; color: #57534A; line-height: 1.5; }
</style>
</head>
<body>
<main>
<img src="/favicon.svg" alt="" width="48" height="48">
<h1>Sin conexión</h1>
<p>Esta página no está guardada para consultar sin internet.</p>
<p>Volvé a conectarte para abrirla.</p>
</main>
</body>
</html>`;

function pathnameOf(input) {
    try {
        return new URL(typeof input === 'string' ? input : input.url, self.location.origin).pathname;
    } catch {
        return '/';
    }
}

function isPersonalCopyPath(path) {
    return path === '/' || /^\/pagos\/\d+$/.test(path);
}

function isAccessPath(path) {
    return (
        path === '/entrar' ||
        path === '/salir' ||
        path.startsWith('/entrar/') ||
        path.startsWith('/invitacion') ||
        path.startsWith('/recuperar')
    );
}

function isStaticAsset(url) {
    return PRECACHE.includes(url.pathname);
}

function dataKey(path) {
    return new URL(path, self.location.origin).href;
}

function offlineHTML() {
    return new Response(OFFLINE_HTML, {
        status: 200,
        headers: {
            'Content-Type': 'text/html; charset=utf-8',
            'Cache-Control': 'no-store',
        },
    });
}

function stampHTML(html, iso) {
    const meta = `<meta name="hornero-cached-at" content="${iso}">`;
    if (/<meta\s+name=["']hornero-cached-at["'][^>]*>/i.test(html)) {
        return html.replace(/<meta\s+name=["']hornero-cached-at["'][^>]*>/i, meta);
    }
    if (/<\/head>/i.test(html)) {
        return html.replace(/<\/head>/i, `${meta}</head>`);
    }
    return meta + html;
}

async function clearPersonal() {
    const keys = await caches.keys();
    await Promise.all(keys.filter((key) => key.startsWith(`${CACHE_PREFIX}data-`)).map((key) => caches.delete(key)));
}

async function storeHTML(path, html, sourceHeaders) {
    try {
        const headers = new Headers(sourceHeaders);
        headers.delete('content-length');
        headers.delete('content-encoding');
        headers.delete('etag');
        headers.delete('set-cookie');
        headers.set('Content-Type', 'text/html; charset=utf-8');
        const stamped = stampHTML(html, new Date().toISOString());
        const cache = await caches.open(DATA_CACHE);
        await cache.put(dataKey(path), new Response(stamped, { status: 200, statusText: 'OK', headers }));
    } catch {
        // Storage can be full or blocked: the online page still works.
    }
}

async function matchPersonalCopy(path) {
    try {
        const cache = await caches.open(DATA_CACHE);
        return (await cache.match(dataKey(path))) || null;
    } catch {
        return null;
    }
}

async function cachePage(path) {
    if (!isPersonalCopyPath(path)) {
        return;
    }

    let response;
    try {
        response = await fetch(
            new Request(new URL(path, self.location.origin), {
                credentials: 'same-origin',
                cache: 'no-store',
                headers: { Accept: 'text/html,application/xhtml+xml' },
            }),
        );
    } catch {
        return;
    }

    const finalPath = pathnameOf(response.url);
    if (response.status === 401 || isAccessPath(finalPath) || finalPath !== path) {
        await clearPersonal();
        return;
    }
    if (!response.ok) {
        return;
    }
    const type = (response.headers.get('Content-Type') || '').toLowerCase();
    if (!type.includes('text/html')) {
        return;
    }

    const html = await response.text();
    if (!/<html[\s>]/i.test(html)) {
        return;
    }
    await storeHTML(path, html, response.headers);
}

async function handlePageRequest(request) {
    const url = new URL(request.url);
    const path = url.pathname;
    const personal = isPersonalCopyPath(path);

    let response;
    try {
        response = await fetch(
            new Request(url.href, {
                method: 'GET',
                credentials: 'same-origin',
                redirect: 'follow',
                headers: { Accept: 'text/html,application/xhtml+xml' },
            }),
        );
    } catch {
        if (personal) {
            const cached = await matchPersonalCopy(path);
            if (cached) {
                return cached;
            }
        }
        return offlineHTML();
    }

    const finalUrl = new URL(response.url || url.href);
    const finalPath = finalUrl.pathname;
    if (response.status === 401 || isAccessPath(finalPath) || isAccessPath(path)) {
        await clearPersonal();
    }
    if (response.redirected && finalPath !== path) {
        // Chromium fails a navigation whose respondWith response was itself
        // redirected (ERR_FAILED), so answer with a redirect instead.
        return Response.redirect(finalUrl.href, 302);
    }
    if (personal && response.ok) {
        const type = (response.headers.get('Content-Type') || '').toLowerCase();
        if (type.includes('text/html')) {
            const copy = response.clone();
            try {
                const html = await copy.text();
                if (/<html[\s>]/i.test(html)) {
                    await storeHTML(path, html, response.headers);
                }
            } catch {
                // Leave the network response untouched.
            }
        }
    }

    return response;
}

self.addEventListener('install', (event) => {
    event.waitUntil(
        (async () => {
            const cache = await caches.open(STATIC_CACHE);
            await cache.addAll(PRECACHE.map((url) => new Request(url, { cache: 'reload' })));
        })(),
    );
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        (async () => {
            const keys = await caches.keys();
            await Promise.all(
                keys
                    .filter((key) => key.startsWith(CACHE_PREFIX) && key !== STATIC_CACHE && key !== DATA_CACHE)
                    .map((key) => caches.delete(key)),
            );
            await self.clients.claim();
        })(),
    );
});

self.addEventListener('message', (event) => {
    const data = event.data || {};
    if (data.type === 'cache-page' && typeof data.url === 'string') {
        event.waitUntil(cachePage(pathnameOf(data.url)));
    } else if (data.type === 'clear-personal') {
        event.waitUntil(clearPersonal());
    }
});

self.addEventListener('fetch', (event) => {
    const request = event.request;
    const url = new URL(request.url);
    if (url.origin !== self.location.origin) {
        return;
    }

    // Exports are downloads handled by the browser, never cached or rewritten.
    if (url.pathname === '/ajustes/datos') {
        return;
    }

    if (request.method !== 'GET') {
        if (request.mode === 'navigate') {
            return;
        }
        event.respondWith(
            fetch(request)
                .then(async (response) => {
                    if (
                        response.status === 401 ||
                        isAccessPath(pathnameOf(request.url)) ||
                        isAccessPath(pathnameOf(response.url))
                    ) {
                        await clearPersonal();
                    }
                    return response;
                })
                .catch((error) => {
                    throw error;
                }),
        );
        return;
    }

    if (isStaticAsset(url)) {
        event.respondWith(
            (async () => {
                const cache = await caches.open(STATIC_CACHE);
                const cached = await cache.match(url.pathname);
                if (cached) {
                    return cached;
                }
                try {
                    const response = await fetch(request);
                    if (response.status === 401) {
                        await clearPersonal();
                    }
                    return response;
                } catch {
                    return new Response('', { status: 504 });
                }
            })(),
        );
        return;
    }

    if (request.mode === 'navigate') {
        event.respondWith(handlePageRequest(request));
        return;
    }

    event.respondWith(
        fetch(request)
            .then(async (response) => {
                if (
                    response.status === 401 ||
                    isAccessPath(pathnameOf(request.url)) ||
                    isAccessPath(pathnameOf(response.url))
                ) {
                    await clearPersonal();
                }
                return response;
            })
            .catch((error) => {
                throw error;
            }),
    );
});

function pushNotification(event) {
    const fallback = {
        title: 'Hornero',
        body: 'Tenés un aviso nuevo.',
        url: '/',
    };
    let data = {};
    try {
        const raw = event.data ? event.data.text() : '';
        if (raw) {
            try {
                const parsed = JSON.parse(raw);
                if (parsed && typeof parsed === 'object') {
                    data = parsed;
                }
            } catch {
                data = { body: raw };
            }
        }
    } catch {
        data = {};
    }

    const title = typeof data.title === 'string' && data.title.trim() ? data.title.trim() : fallback.title;
    const body = typeof data.body === 'string' && data.body.trim() ? data.body.trim() : fallback.body;
    let url = fallback.url;
    if (typeof data.url === 'string' && data.url.startsWith('/') && !data.url.startsWith('//')) {
        url = data.url;
    }
    return {
        title,
        options: {
            body,
            icon: '/icon-192.png',
            badge: '/favicon-32x32.png',
            data: { url },
        },
    };
}

// iOS requires every push event to show a notification, even when the payload
// is empty or cannot be parsed.
self.addEventListener('push', (event) => {
    const { title, options } = pushNotification(event);
    event.waitUntil(self.registration.showNotification(title, options));
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();
    const rawUrl = event.notification.data && event.notification.data.url;
    const url = typeof rawUrl === 'string' && rawUrl.startsWith('/') && !rawUrl.startsWith('//') ? rawUrl : '/';
    const target = new URL(url, self.location.origin).href;
    event.waitUntil(
        (async () => {
            const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
            for (const client of windows) {
                if ('focus' in client) {
                    try {
                        const focused = await client.focus();
                        if (focused && 'navigate' in focused && focused.url !== target) {
                            await focused.navigate(target);
                        }
                        return;
                    } catch {
                        // Try another window or open a new one.
                    }
                }
            }
            if (self.clients.openWindow) {
                await self.clients.openWindow(target);
            }
        })(),
    );
});
