import { useId } from 'react';
import type { InputHTMLAttributes, ReactNode } from 'react';

import { AlertCircleIcon } from './icons';

export function fieldControlClassName(hasError?: boolean) {
    return [
        'min-h-11 w-full min-w-0 rounded-xl border-2 bg-papel px-3.5 text-base text-tinta',
        'placeholder:text-tinta-suave',
        'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-tinta',
        hasError ? 'border-error' : 'border-borde',
    ].join(' ');
}

interface FieldProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size'> {
    label: string;
    hint?: ReactNode;
    error?: string;
}

export default function Field({ label, hint, error, id, className, required, ...props }: FieldProps) {
    const generatedId = useId();
    const inputId = id ?? generatedId;
    const hintId = hint ? `${inputId}-hint` : undefined;
    const errorId = error ? `${inputId}-error` : undefined;
    const describedBy = [props['aria-describedby'], hintId, errorId].filter(Boolean).join(' ') || undefined;

    return (
        <div className={['flex flex-col gap-1.5', className].filter(Boolean).join(' ')}>
            <label htmlFor={inputId} className="text-sm font-semibold text-tinta">
                {label}
                {required ? (
                    <>
                        <span aria-hidden="true" className="text-error">
                            {' '}
                            *
                        </span>
                        <span className="sr-only"> (obligatorio)</span>
                    </>
                ) : null}
            </label>
            <input
                id={inputId}
                required={required}
                aria-invalid={error ? true : undefined}
                aria-describedby={describedBy}
                className={fieldControlClassName(Boolean(error))}
                {...props}
            />
            {hint ? (
                <p id={hintId} className="text-sm text-tinta-suave">
                    {hint}
                </p>
            ) : null}
            {error ? (
                <p id={errorId} className="flex items-start gap-1.5 text-sm font-medium text-error">
                    <AlertCircleIcon className="mt-0.5 size-4 shrink-0" />
                    <span>{error}</span>
                </p>
            ) : null}
        </div>
    );
}
