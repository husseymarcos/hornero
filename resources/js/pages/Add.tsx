import Notice from '../components/Notice';
import PaymentForm from '../components/PaymentForm';
import type { PaymentMethodOption } from '../components/PaymentForm';
import AppLayout from '../layouts/AppLayout';

interface Props {
    paymentMethods?: PaymentMethodOption[];
    today?: string;
    status?: string | null;
}

export default function Add({ paymentMethods = [], today, status = null }: Props) {
    return (
        <AppLayout active="agregar">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Agregar pago</h1>
                    <p className="text-base text-tinta-suave">
                        Cargá un pago fijo y mirá su precio final antes de guardar.
                    </p>
                </header>

                {status ? <Notice tone="success">{status}</Notice> : null}

                <PaymentForm paymentMethods={paymentMethods} today={today} />
            </div>
        </AppLayout>
    );
}
