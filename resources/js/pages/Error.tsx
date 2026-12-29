import { Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const message = error.status === 404 ? 'Esta página no existe o ya no está disponible.' : error.message;

    return (
        <main className="flex min-h-dvh items-center justify-center bg-papel px-6 py-10 text-tinta">
            <div className="flex max-w-md flex-col items-center gap-4 text-center">
                <img src="/favicon.svg" alt="" width={48} height={48} className="size-12 rounded-2xl" />
                <p className="text-sm font-semibold tracking-wide text-tinta-suave uppercase">Error {error.status}</p>
                <h1 className="text-2xl font-bold tracking-tight">Algo no salió como esperábamos</h1>
                <p className="text-base text-tinta-suave">{message}</p>
                <Link
                    href="/"
                    className="mt-2 inline-flex min-h-11 items-center justify-center rounded-xl border-2 border-tinta bg-acento px-4 text-base font-semibold text-tinta"
                >
                    Ir al inicio
                </Link>
            </div>
        </main>
    );
}
