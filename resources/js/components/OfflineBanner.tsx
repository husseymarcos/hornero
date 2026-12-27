import { useOffline } from '../offline';
import { AlertTriangleIcon } from './icons';

export default function OfflineBanner() {
    const { offline, cachedLabel } = useOffline();
    if (!offline) {
        return null;
    }

    const detail = cachedLabel
        ? `Datos del ${cachedLabel}. Solo consulta: no se pueden guardar cambios.`
        : 'Solo consulta: no se pueden guardar cambios.';

    return (
        <div
            role="status"
            className="mb-4 flex items-start gap-3 rounded-xl border-2 border-alerta/40 bg-alerta/10 px-3.5 py-3 text-tinta"
        >
            <AlertTriangleIcon className="mt-0.5 size-5 shrink-0 text-alerta" />
            <p className="min-w-0 text-sm">
                <span className="font-semibold">Sin conexión.</span> {detail}
            </p>
        </div>
    );
}
