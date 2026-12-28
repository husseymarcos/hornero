import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import Button from '../components/Button';
import Notice from '../components/Notice';
import { clearOfflineCopies } from '../offline';
import { enterWithPasskey, errorMessage } from '../passkeys';
import styles from './Login.module.css';

export default function Login() {
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

    useEffect(() => {
        clearOfflineCopies();
    }, []);

    async function handleLogin() {
        setBusy(true);
        setError('');
        try {
            const result = await enterWithPasskey();
            window.location.assign(result.redirect ?? '/');
        } catch (caught) {
            setError(errorMessage(caught));
        } finally {
            setBusy(false);
        }
    }

    return (
        <main className={styles.sello}>
            <section className={styles.selloYellow}>
                <header className="flex items-center justify-between">
                    <span className="text-lg font-bold tracking-tight">Hornero</span>
                    <span className="font-mono text-xs font-semibold tracking-widest text-tinta/70 uppercase">
                        PASSKEY
                    </span>
                </header>

                <div className="max-w-md space-y-2.5">
                    <h1 className="text-4xl leading-[1.01] font-bold tracking-tight text-tinta sm:text-6xl">
                        Tu mes, en orden.
                    </h1>
                    <p className="text-base text-tinta/80">
                        Vencimientos en pesos, impuestos argentinos y confirmación manual.
                    </p>
                </div>

                <p className="hidden text-sm font-medium text-tinta/75 md:block">Un solo usuario · Sin contraseñas</p>
            </section>

            <section className={styles.selloPaper}>
                <div className={styles.seamMedallion} aria-hidden="true">
                    <img src="/icon-192.png" alt="" width={48} height={48} />
                </div>

                <div className={styles.authCol}>
                    <div className="space-y-5">
                        <div className="space-y-1.5">
                            <p className="font-mono text-xs font-semibold tracking-widest text-tinta-suave uppercase">
                                IDENTIFICACIÓN
                            </p>
                            <h2 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Entrar</h2>
                            <p className="text-base text-tinta-suave">
                                Usá Face ID, Touch ID o tu llave de seguridad. No hay contraseña.
                            </p>
                        </div>

                        {error ? <Notice tone="error">{error}</Notice> : null}

                        <Button size="lg" className="w-full" onClick={handleLogin} disabled={busy}>
                            {busy ? 'Esperando…' : 'Entrar con passkey'}
                        </Button>
                    </div>

                    <footer className={styles.footerRow}>
                        <span className="text-tinta-suave">¿Perdiste tus passkeys?</span>
                        <Link
                            href="/recuperar"
                            className="shrink-0 font-semibold whitespace-nowrap text-tinta underline underline-offset-4"
                        >
                            Recuperar acceso
                        </Link>
                    </footer>
                </div>
            </section>
        </main>
    );
}
