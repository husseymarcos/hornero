import { Link } from '@inertiajs/react';
import type { ButtonHTMLAttributes, ReactNode } from 'react';

import styles from './Button.module.css';

export type ButtonVariant = 'primary' | 'secondary' | 'danger';
export type ButtonSize = 'md' | 'lg';

interface StyleOptions {
    variant?: ButtonVariant;
    size?: ButtonSize;
    className?: string;
}

const base = [
    styles.button,
    'relative inline-flex cursor-pointer items-center justify-center gap-2 overflow-hidden rounded-xl font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-tinta disabled:cursor-not-allowed disabled:opacity-45',
].join(' ');

const variants: Record<ButtonVariant, string> = {
    primary: [styles.primary, 'bg-acento text-tinta'].join(' '),
    secondary: 'bg-tinta/[0.04] text-tinta hover:bg-tinta/[0.08] active:bg-tinta/[0.12]',
    danger: 'bg-tinta text-papel hover:bg-tinta/90 active:bg-tinta/85',
};

const sizes: Record<ButtonSize, string> = {
    md: 'min-h-11 px-4 text-base',
    lg: 'min-h-12 px-5 text-base',
};

export function buttonClassName({ variant = 'primary', size = 'md', className }: StyleOptions = {}) {
    return [base, variants[variant], sizes[size], className].filter(Boolean).join(' ');
}

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
}

export default function Button({
    variant = 'primary',
    size = 'md',
    className,
    type = 'button',
    ...props
}: ButtonProps) {
    return <button type={type} className={buttonClassName({ variant, size, className })} {...props} />;
}

interface ButtonLinkProps {
    href: string;
    variant?: ButtonVariant;
    size?: ButtonSize;
    className?: string;
    disabled?: boolean;
    children: ReactNode;
}

export function ButtonLink({
    href,
    variant = 'primary',
    size = 'md',
    className,
    disabled = false,
    children,
}: ButtonLinkProps) {
    if (disabled) {
        return (
            <span
                aria-disabled="true"
                className={buttonClassName({
                    variant,
                    size,
                    className: ['pointer-events-none opacity-50', className].filter(Boolean).join(' '),
                })}
            >
                {children}
            </span>
        );
    }

    return (
        <Link href={href} className={buttonClassName({ variant, size, className })}>
            {children}
        </Link>
    );
}
