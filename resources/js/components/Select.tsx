import { useId } from 'react';
import type { ReactNode, SelectHTMLAttributes } from 'react';

import { fieldControlClassName } from './Field';
import { AlertCircleIcon, ChevronDownIcon } from './icons';

interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
    label: string;
    hint?: ReactNode;
    error?: string;
}

export default function Select({ label, hint, error, id, className, required, children, ...props }: SelectProps) {
    const generatedId = useId();
    const selectId = id ?? generatedId;
    const hintId = hint ? `${selectId}-hint` : undefined;
    const errorId = error ? `${selectId}-error` : undefined;
    const describedBy = [props['aria-describedby'], hintId, errorId].filter(Boolean).join(' ') || undefined;

    return (
        <div className={['flex flex-col gap-1.5', className].filter(Boolean).join(' ')}>
            <label htmlFor={selectId} className="text-sm font-semibold text-tinta">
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
            <div className="relative">
                <select
                    id={selectId}
                    required={required}
                    aria-invalid={error ? true : undefined}
                    aria-describedby={describedBy}
                    className={[fieldControlClassName(Boolean(error)), 'appearance-none pr-11'].join(' ')}
                    {...props}
                >
                    {children}
                </select>
                <ChevronDownIcon className="pointer-events-none absolute top-1/2 right-3.5 size-5 -translate-y-1/2 text-tinta-suave" />
            </div>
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
