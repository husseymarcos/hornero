import { Link } from '@inertiajs/react';
import type { ButtonHTMLAttributes, ReactNode } from 'react';

export type ButtonVariant = 'primary' | 'secondary' | 'danger';
export type ButtonSize = 'md' | 'lg';

interface StyleOptions {
    variant?: ButtonVariant;
    size?: ButtonSize;
    className?: string;
}

const base =
    'inline-flex items-center justify-center gap-2 rounded-xl font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-tinta disabled:cursor-not-allowed disabled:opacity-50';

const variants: Record<ButtonVariant, string> = {
    primary: 'border-2 border-tinta bg-acento text-tinta hover:bg-acento/90 active:bg-acento/80',
    secondary: 'border-2 border-tinta bg-papel text-tinta hover:bg-tinta/5 active:bg-tinta/10',
    danger: 'border-2 border-error bg-error text-white hover:bg-error/90 active:bg-error/80',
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
