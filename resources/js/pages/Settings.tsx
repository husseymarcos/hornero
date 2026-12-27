import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Button, { buttonClassName } from '../components/Button';
import Field from '../components/Field';
import Notice from '../components/Notice';
import AppLayout from '../layouts/AppLayout';
import { createPasskey, deletePasskey, errorMessage } from '../passkeys';

interface Passkey {
    id: number;
    name: string;
    last_used_at?: string | null;
    created_at?: string;
}

interface Props {
    passkeys?: Passkey[];
    hasRecoveryCode?: boolean;
    recoveryCode?: string | null;
}

export default function Settings({ passkeys = [], hasRecoveryCode = false, recoveryCode = null }: Props) {
    const [passkeyName, setPasskeyName] = useState('');
    const [error, setError] = useState('');
    const [notice, setNotice] = useState('');
    const [busy, setBusy] = useState<'add' | 'delete' | null>(null);

    async function handleAddPasskey() {
        setBusy('add');
        setError('');
        setNotice('');
        try {
            await createPasskey({
                optionsUrl: '/ajustes/passkeys/opciones',
                finishUrl: '/ajustes/passkeys',
                name: passkeyName,
            });
            setPasskeyName('');
            setNotice('Passkey agregada.');
            router.reload();
        } catch (caught) {
            setError(errorMessage(caught));
        } finally {
            setBusy(null);
        }
    }

    async function handleDeletePasskey(id: number) {
        setBusy('delete');
        setError('');
        setNotice('');
        try {
            await deletePasskey(id);
            setNotice('Passkey borrada.');
            router.reload();
        } catch (caught) {
            setError(errorMessage(caught));
        } finally {
            setBusy(null);
        }
    }

    const canDelete = passkeys.length > 1;

    return (
        <AppLayout active="ajustes">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Ajustes</h1>
                    <p className="text-base text-tinta-suave">
                        Tu acceso, impuestos, medios de pago, avisos y copia de tus datos.
                    </p>
                </header>

                {recoveryCode ? (
                    <Notice tone="warning" title="Guardá este código de recuperación">
                        <p>Se muestra una sola vez. Lo vas a necesitar si perdés tus passkeys.</p>
                        <p className="mt-2 rounded-lg border border-borde bg-papel px-3 py-2 font-mono text-base font-semibold break-all select-all">
                            {recoveryCode}
                        </p>
                    </Notice>
                ) : null}
                {error ? <Notice tone="error">{error}</Notice> : null}
                {notice ? <Notice tone="success">{notice}</Notice> : null}

                <section className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5">
                    <div className="flex flex-col gap-1">
                        <h2 className="text-lg font-bold text-tinta">Acceso</h2>
                        <p className="text-sm text-tinta-suave">
                            Entrás solo con passkeys. Podés tener varias y borrar las que ya no uses.
                        </p>
                    </div>

                    <div className="flex flex-col gap-3">
                        <h3 className="text-sm font-semibold text-tinta">Tus passkeys</h3>
                        {passkeys.length === 0 ? (
                            <p className="text-sm text-tinta-suave">Todavía no hay passkeys.</p>
                        ) : (
                            <ul className="flex flex-col divide-y divide-borde/50 rounded-xl border-2 border-borde">
                                {passkeys.map((passkey) => (
                                    <li
                                        key={passkey.id}
                                        className="flex items-center justify-between gap-3 px-3.5 py-2.5"
                                    >
                                        <div className="min-w-0">
                                            <p className="truncate font-semibold text-tinta">{passkey.name}</p>
                                            {passkey.last_used_at ? (
                                                <p className="text-sm text-tinta-suave">
                                                    Último uso:{' '}
                                                    {new Date(passkey.last_used_at).toLocaleDateString('es-AR')}
                                                </p>
                                            ) : null}
                                        </div>
                                        <Button
                                            variant="danger"
                                            onClick={() => handleDeletePasskey(passkey.id)}
                                            disabled={!canDelete || busy !== null}
                                            aria-label={`Borrar ${passkey.name}`}
                                        >
                                            Borrar
                                        </Button>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {!canDelete && passkeys.length > 0 ? (
                            <p className="text-sm text-tinta-suave">Tiene que quedar al menos una passkey.</p>
                        ) : null}
                    </div>

                    <div className="flex flex-col gap-3">
                        <Field
                            label="Nombre"
                            name="passkey-name"
                            placeholder="iPhone, computadora…"
                            value={passkeyName}
                            onChange={(event) => setPasskeyName(event.target.value)}
                            maxLength={60}
                            hint="Opcional. Te ayuda a reconocer la passkey."
                        />
                        <Button variant="secondary" onClick={handleAddPasskey} disabled={busy !== null}>
                            {busy === 'add' ? 'Agregando…' : 'Agregar passkey'}
                        </Button>
                    </div>

                    <div className="flex flex-col gap-2 border-t border-borde/50 pt-4">
                        <h3 className="text-sm font-semibold text-tinta">Código de recuperación</h3>
                        <p className="text-sm text-tinta-suave">
                            {hasRecoveryCode
                                ? 'Tenés un código de recuperación configurado. Si generás otro, el anterior deja de funcionar.'
                                : 'Todavía no tenés un código de recuperación. Generá uno para poder recuperar el acceso.'}
                        </p>
                        <Form action="/ajustes/recuperacion" method="post">
                            {({ processing }) => (
                                <Button type="submit" variant="secondary" disabled={processing || busy !== null}>
                                    {processing ? 'Generando…' : 'Generar código nuevo'}
                                </Button>
                            )}
                        </Form>
                    </div>

                    <div className="border-t border-borde/50 pt-4">
                        <Link
                            href="/salir"
                            method="post"
                            as="button"
                            className={buttonClassName({ variant: 'secondary' })}
                        >
                            Cerrar sesión
                        </Link>
                    </div>
                </section>

                <Notice tone="warning">
                    Por ahora se usan los porcentajes de referencia: IVA 21 %, Ingresos Brutos 2 % y Ganancias 30 %.
                    Comparalos siempre con tu resumen.
                </Notice>
            </div>
        </AppLayout>
    );
}
