import EmptyState from '../components/EmptyState';
import { SettingsIcon } from '../components/icons';
import Notice from '../components/Notice';
import AppLayout from '../layouts/AppLayout';

export default function Settings() {
    return (
        <AppLayout active="ajustes">
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <h1 className="text-2xl font-bold tracking-tight text-tinta sm:text-3xl">Ajustes</h1>
                    <p className="text-base text-tinta-suave">
                        Impuestos, medios de pago, avisos y copia de tus datos.
                    </p>
                </header>

                <EmptyState
                    icon={<SettingsIcon className="size-7" />}
                    title="Ajustes en preparación"
                    description="Acá vas a poder editar los porcentajes de impuestos, tus medios de pago y los avisos."
                />

                <Notice tone="warning">
                    Por ahora se usan los porcentajes de referencia: IVA 21 %, Ingresos Brutos 2 % y Ganancias 30 %.
                    Comparalos siempre con tu resumen.
                </Notice>
            </div>
        </AppLayout>
    );
}
