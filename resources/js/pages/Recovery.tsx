import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import Button from '../components/Button';
import Field from '../components/Field';
import PublicLayout from '../layouts/PublicLayout';

export default function Recovery() {
    const { data, setData, post, processing, errors } = useForm({ code: '' });

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        post('/recuperar');
    }

    return (
        <PublicLayout
            title="Recuperar acceso"
            description="Ingresá un código de recuperación para registrar una passkey nueva. El código sirve una sola vez."
        >
            <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                <Field
                    label="Código de recuperación"
                    name="code"
                    value={data.code}
                    onChange={(event) => setData('code', event.target.value)}
                    placeholder="XXXX-XXXX-XXXX-XXXX-XXXX-XX"
                    autoComplete="off"
                    error={errors.code}
                    required
                />
                <Button type="submit" size="lg" disabled={processing}>
                    {processing ? 'Revisando…' : 'Continuar'}
                </Button>
            </form>
        </PublicLayout>
    );
}
