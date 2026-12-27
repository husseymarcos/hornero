import { useState } from 'react';

import Button from '../components/Button';
import Notice from '../components/Notice';
import PublicLayout from '../layouts/PublicLayout';
import { createPasskey, errorMessage } from '../passkeys';

interface Props {
    recoveryCode?: string | null;
}

export default function RecoveryPasskey({ recoveryCode }: Props) {
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

    async function handleCreate() {
        setBusy(true);
        setError('');
        try {
            const result = await createPasskey({
                optionsUrl: '/recuperar/passkey/opciones',
                finishUrl: '/recuperar/passkey',
                name: '',
            });
            window.location.assign(result.redirect ?? '/ajustes');
        } catch (caught) {
            setError(errorMessage(caught));
        } finally {
            setBusy(false);
        }
    }

    return (
        <PublicLayout
            title="Nueva passkey"
            description="Registrá una passkey en este dispositivo para volver a entrar."
        >
            {recoveryCode ? (
                <Notice tone="warning" title="Guardá este código de recuperación">
                    <p>Se muestra una sola vez. Lo vas a necesitar si perdés tus passkeys.</p>
                    <p className="mt-2 rounded-lg border border-borde bg-papel px-3 py-2 font-mono text-base font-semibold break-all select-all">
                        {recoveryCode}
                    </p>
                </Notice>
            ) : (
                <Notice tone="warning" title="El código nuevo ya se mostró">
                    <p>
                        No se vuelve a mostrar. Si no lo guardaste, podés generar otro desde Ajustes después de entrar.
                    </p>
                </Notice>
            )}
            {error ? <Notice tone="error">{error}</Notice> : null}
            <Button size="lg" onClick={handleCreate} disabled={busy}>
                {busy ? 'Creando…' : 'Registrar passkey'}
            </Button>
        </PublicLayout>
    );
}
