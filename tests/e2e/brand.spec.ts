import { expect, test } from '@playwright/test';

const icons = [
    { path: '/favicon.svg', type: 'image/svg+xml' },
    { path: '/favicon-32x32.png', type: 'image/png', width: 32, height: 32 },
    { path: '/favicon.ico', type: 'image/' },
    { path: '/apple-touch-icon.png', type: 'image/png', width: 180, height: 180 },
    { path: '/icon-192.png', type: 'image/png', width: 192, height: 192 },
    { path: '/icon-512.png', type: 'image/png', width: 512, height: 512 },
    { path: '/icon-512-maskable.png', type: 'image/png', width: 512, height: 512 },
];

test('todos los íconos cargan y el head los declara', async ({ page }) => {
    await page.goto('/');

    for (const icon of icons) {
        const response = await page.request.get(icon.path);
        expect(response.status(), icon.path).toBe(200);
        expect(response.headers()['content-type'] ?? '', icon.path).toContain(icon.type);
        expect((await response.body()).length, icon.path).toBeGreaterThan(100);
    }

    const head = await page.evaluate(() => ({
        links: Array.from(document.querySelectorAll('link[rel="icon"], link[rel="apple-touch-icon"]')).map((link) => ({
            rel: link.getAttribute('rel'),
            href: link.getAttribute('href'),
        })),
        themeColor: document.querySelector('meta[name="theme-color"]')?.getAttribute('content'),
    }));

    expect(head.links).toEqual(
        expect.arrayContaining([
            { rel: 'icon', href: '/favicon.svg' },
            { rel: 'icon', href: '/favicon-32x32.png' },
            { rel: 'apple-touch-icon', href: '/apple-touch-icon.png' },
        ]),
    );
    expect(head.themeColor === '#FEE504' || head.themeColor === '#fee504').toBe(true);
});

test('los PNG tienen el tamaño exacto, son opacos y el maskable no corta el pico', async ({ page }) => {
    await page.goto('/');

    const results = await page.evaluate(
        async (pngs) => {
            const output: Record<
                string,
                { width: number; height: number; transparent: boolean; darkInside: number; darkOutside: number }
            > = {};

            for (const png of pngs) {
                const image = new Image();
                image.src = png;
                await image.decode();

                const canvas = document.createElement('canvas');
                canvas.width = image.naturalWidth;
                canvas.height = image.naturalHeight;
                const context = canvas.getContext('2d');
                if (!context) {
                    throw new Error('Sin canvas 2D');
                }
                context.drawImage(image, 0, 0);
                const pixels = context.getImageData(0, 0, canvas.width, canvas.height).data;
                const centerX = canvas.width / 2;
                const centerY = canvas.height / 2;
                const safeRadius = (Math.min(canvas.width, canvas.height) * 0.8) / 2;

                let transparent = false;
                let darkInside = 0;
                let darkOutside = 0;

                for (let y = 0; y < canvas.height; y++) {
                    for (let x = 0; x < canvas.width; x++) {
                        const index = (y * canvas.width + x) * 4;
                        const red = pixels[index];
                        const green = pixels[index + 1];
                        const blue = pixels[index + 2];
                        const alpha = pixels[index + 3];
                        if (alpha < 255) {
                            transparent = true;
                        }
                        const dark = red < 80 && green < 80 && blue < 80;
                        if (dark) {
                            const distance = Math.hypot(x + 0.5 - centerX, y + 0.5 - centerY);
                            if (distance <= safeRadius) {
                                darkInside++;
                            } else {
                                darkOutside++;
                            }
                        }
                    }
                }

                output[png] = {
                    width: canvas.width,
                    height: canvas.height,
                    transparent,
                    darkInside,
                    darkOutside,
                };
            }

            return output;
        },
        icons.filter((icon) => 'width' in icon).map((icon) => icon.path),
    );

    for (const icon of icons) {
        if (!('width' in icon)) {
            continue;
        }
        const result = results[icon.path];
        expect(result, icon.path).toBeDefined();
        expect(result.width, icon.path).toBe(icon.width);
        expect(result.height, icon.path).toBe(icon.height);
        expect(result.transparent, icon.path).toBe(false);
    }

    const maskable = results['/icon-512-maskable.png'];
    expect(maskable.darkInside).toBeGreaterThan(0);
    expect(maskable.darkOutside).toBe(0);
});
