import { ButtonLink } from '../components/Button';
import EmptyState from '../components/EmptyState';
import { ReceiptIcon } from '../components/icons';
import AppLayout from '../layouts/AppLayout';

export default function Home() {
    return (
        <AppLayout active="inicio">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <p className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">
                        Tu calendario de pagos
                    </p>
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Inicio</h1>
                </header>

                <EmptyState
                    icon={<ReceiptIcon className="size-7" />}
                    title="Todavía no hay pagos"
                    description="Agregá tu primer pago fijo para ver cuánto falta este mes y cuánto sale con impuestos."
                    action={<ButtonLink href="/agregar">Agregar pago</ButtonLink>}
                />
            </div>
        </AppLayout>
    );
}
