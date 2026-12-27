import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Button from '../components/Button';
import Notice from '../components/Notice';
import PaymentForm from '../components/PaymentForm';
import type { PaymentFormData, PaymentMethodOption, PaymentPreview } from '../components/PaymentForm';
import AppLayout from '../layouts/AppLayout';
import { useOffline } from '../offline';

interface Props {
    payment: PaymentFormData & { id: number };
    paymentMethods?: PaymentMethodOption[];
    today?: string;
    preview?: PaymentPreview | null;
    canDelete?: boolean;
    errors?: { pago?: string };
}

export default function EditPayment({
    payment,
    paymentMethods = [],
    today,
    preview = null,
    canDelete = false,
    errors,
}: Props) {
    const [deleting, setDeleting] = useState(false);
    const { offline } = useOffline();

    function handleDelete() {
        if (offline) {
            return;
        }
        setDeleting(true);
        router.delete(`/pagos/${payment.id}`, {
            preserveScroll: true,
            onFinish: () => setDeleting(false),
        });
    }

    return (
        <AppLayout active="agregar">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <Link href="/pagos" className="text-sm font-semibold text-tinta-suave underline">
                        Volver a pagos
                    </Link>
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Editar pago</h1>
                </header>

                {errors?.pago ? <Notice tone="error">{errors.pago}</Notice> : null}

                <PaymentForm
                    paymentMethods={paymentMethods}
                    initial={payment}
                    paymentId={payment.id}
                    today={today}
                    initialPreview={preview}
                />

                <section className="flex flex-col gap-3 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5">
                    <h2 className="text-lg font-bold text-tinta">Borrar</h2>
                    {canDelete ? (
                        <>
                            <p className="text-sm text-tinta-suave">
                                Se puede borrar porque todavía no tiene cobros confirmados ni pendientes.
                            </p>
                            <Button variant="danger" onClick={handleDelete} disabled={deleting || offline}>
                                {deleting ? 'Borrando…' : 'Borrar pago'}
                            </Button>
                            {offline ? (
                                <p className="text-sm text-tinta-suave">
                                    Sin conexión. Para borrar, volvé a conectarte.
                                </p>
                            ) : null}
                        </>
                    ) : (
                        <p className="text-sm text-tinta-suave">
                            No se puede borrar porque ya tiene cobros. Podés terminarlo para que no genere más.
                        </p>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}
