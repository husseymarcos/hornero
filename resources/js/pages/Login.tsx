import { Link } from '@inertiajs/react';
import { useState } from 'react';

import Button from '../components/Button';
import Notice from '../components/Notice';
import PublicLayout from '../layouts/PublicLayout';
import { enterWithPasskey, errorMessage } from '../passkeys';

export default function Login() {
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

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
        <PublicLayout title="Entrar" description="Usá Face ID, Touch ID o tu llave de seguridad. No hay contraseña.">
            {error ? <Notice tone="error">{error}</Notice> : null}
            <Button size="lg" onClick={handleLogin} disabled={busy}>
                {busy ? 'Esperando…' : 'Entrar con passkey'}
            </Button>
            <p className="text-center text-base text-tinta-suave">
                ¿Perdiste tus passkeys?{' '}
                <Link href="/recuperar" className="font-semibold text-tinta underline underline-offset-4">
                    Recuperar acceso
                </Link>
            </p>
        </PublicLayout>
    );
}
