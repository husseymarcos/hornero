import { useState } from 'react';

import Button from '../components/Button';
import Field from '../components/Field';
import Notice from '../components/Notice';
import PublicLayout from '../layouts/PublicLayout';
import { createPasskey, errorMessage } from '../passkeys';

interface Props {
    token: string;
}

export default function Invitation({ token }: Props) {
    const [name, setName] = useState('');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

    async function handleCreate() {
        setBusy(true);
        setError('');
        try {
            const result = await createPasskey({
                optionsUrl: `/invitacion/${encodeURIComponent(token)}/opciones`,
                finishUrl: `/invitacion/${encodeURIComponent(token)}`,
                name,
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
            title="Crear tu acceso"
            description="Registrá una passkey en este dispositivo. Es la única forma de entrar y el enlace sirve una sola vez."
        >
            {error ? <Notice tone="error">{error}</Notice> : null}
            <Field
                label="Nombre"
                name="name"
                placeholder="iPhone, computadora…"
                value={name}
                onChange={(event) => setName(event.target.value)}
                maxLength={60}
                hint="Opcional. Te ayuda a reconocerla en Ajustes."
            />
            <Button size="lg" onClick={handleCreate} disabled={busy}>
                {busy ? 'Creando…' : 'Crear passkey'}
            </Button>
        </PublicLayout>
    );
}
