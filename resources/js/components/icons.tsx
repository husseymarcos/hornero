import type { ReactNode, SVGProps } from 'react';

type IconProps = SVGProps<SVGSVGElement>;

function Icon({ children, ...props }: IconProps & { children: ReactNode }) {
    return (
        <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={2}
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
            focusable="false"
            {...props}
        >
            {children}
        </svg>
    );
}

export function HomeIcon(props: IconProps) {
    return (
        <Icon stroke="none" fill="currentColor" {...props}>
            <path fillRule="evenodd" d="M2 10 12 2l10 8v11H14v-7h-4v7H2Z" />
        </Icon>
    );
}

export function PlusIcon(props: IconProps) {
    return (
        <Icon stroke="none" fill="currentColor" {...props}>
            <path fillRule="evenodd" d="M12 1a11 11 0 1 0 .01 0ZM11 6v5H6v2h5v5h2v-5h5v-2h-5V6Z" />
        </Icon>
    );
}

export function SettingsIcon(props: IconProps) {
    return (
        <Icon stroke="none" fill="currentColor" {...props}>
            <path fillRule="evenodd" d="M2 4h20v7H2Zm4 1.5a2 2 0 1 0 .01 0ZM2 13h20v7H2Zm16 1.5a2 2 0 1 0 .01 0Z" />
        </Icon>
    );
}

export function ReceiptIcon(props: IconProps) {
    return (
        <Icon stroke="none" fill="currentColor" {...props}>
            <path fillRule="evenodd" d="M4 2h16v20l-4-2-4 2-4-2-4 2ZM8 7v2h8V7Zm0 5v2h6v-2Z" />
        </Icon>
    );
}

export function InboxIcon(props: IconProps) {
    return (
        <Icon {...props}>
            <path d="M4 13h4l2 3h4l2-3h4" />
            <path d="M5.5 5h13L21 13v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-5l2.5-8Z" />
        </Icon>
    );
}

export function InfoIcon(props: IconProps) {
    return (
        <Icon {...props}>
            <circle cx="12" cy="12" r="9" />
            <path d="M12 11v5" />
            <path d="M12 8h.01" />
        </Icon>
    );
}

export function CheckCircleIcon(props: IconProps) {
    return (
        <Icon {...props}>
            <circle cx="12" cy="12" r="9" />
            <path d="m8.5 12.5 2.5 2.5 4.5-5" />
        </Icon>
    );
}

export function AlertTriangleIcon(props: IconProps) {
    return (
        <Icon {...props}>
            <path d="M10.3 4.2 2.6 17.5A1.5 1.5 0 0 0 3.9 20h16.2a1.5 1.5 0 0 0 1.3-2.5L13.7 4.2a2 2 0 0 0-3.4 0Z" />
            <path d="M12 9v4" />
            <path d="M12 16.5h.01" />
        </Icon>
    );
}

export function XCircleIcon(props: IconProps) {
    return (
        <Icon {...props}>
            <circle cx="12" cy="12" r="9" />
            <path d="m9 9 6 6" />
            <path d="m15 9-6 6" />
        </Icon>
    );
}

export function AlertCircleIcon(props: IconProps) {
    return (
        <Icon {...props}>
            <circle cx="12" cy="12" r="9" />
            <path d="M12 8v5" />
            <path d="M12 16h.01" />
        </Icon>
    );
}

export function ChevronDownIcon(props: IconProps) {
    return (
        <Icon {...props}>
            <path d="m6 9 6 6 6-6" />
        </Icon>
    );
}
