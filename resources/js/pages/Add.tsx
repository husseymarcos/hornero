import { useState } from 'react';
import type { FormEvent } from 'react';

import Button from '../components/Button';
import Field from '../components/Field';
import Notice from '../components/Notice';
import Select from '../components/Select';
import AppLayout from '../layouts/AppLayout';

interface PaymentMethodOption {
    id: number;
    name: string;
}

interface Props {
    paymentMethods?: PaymentMethodOption[];
}

export default function Add({ paymentMethods = [] }: Props) {
    const [submitted, setSubmitted] = useState(false);

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSubmitted(true);
    }

    return (
        <AppLayout active="agregar">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Agregar pago</h1>
                    <p className="text-base text-tinta-suave">Cargá un pago fijo para ver su precio final.</p>
                </header>

                <Notice tone="info">Todavía no se guardan pagos: probá los campos del formulario.</Notice>

                <form
                    className="flex flex-col gap-4 rounded-2xl border-2 border-borde bg-papel p-4 sm:p-5"
                    onSubmit={handleSubmit}
                >
                    <Field label="Nombre" name="nombre" placeholder="Alquiler, Spotify…" required />
                    <Field
                        label="Monto"
                        name="monto"
                        inputMode="decimal"
                        placeholder="0,00"
                        hint="En la moneda que elijas."
                        required
                    />
                    <Select label="Moneda" name="moneda" defaultValue="ARS">
                        <option value="ARS">Pesos (ARS)</option>
                        <option value="USD">Dólares (USD)</option>
                    </Select>
                    <Select label="Medio de pago" name="medio" defaultValue="">
                        <option value="">No sé</option>
                        {paymentMethods.map((method) => (
                            <option key={method.id} value={method.id}>
                                {method.name}
                            </option>
                        ))}
                    </Select>

                    {submitted ? (
                        <Notice tone="success">El formulario funciona; guardar pagos llega más adelante.</Notice>
                    ) : null}

                    <Button type="submit" className="mt-1">
                        Guardar pago
                    </Button>
                </form>
            </div>
        </AppLayout>
    );
}
