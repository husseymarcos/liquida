import type { ReactNode } from 'react';

import dolphinWave from '../../images/dolphin-wave.webp';
import { Badge, buttonClass } from './system';

export const inputClass = 'ds-input';

export const labelClass = 'block text-sm font-medium text-fg';

export const primaryButtonClass = buttonClass('primary');

export const secondaryButtonClass = buttonClass('secondary');

export const ghostButtonClass = buttonClass('ghost', 'sm');

export const dangerButtonClass = `${buttonClass('ghost', 'sm')} text-red-700 hover:bg-red-50`;

interface FieldProps {
    label: string;
    htmlFor?: string;
    error?: string;
    hint?: string;
    children: ReactNode;
}

export function Field({ label, htmlFor, error, hint, children }: FieldProps) {
    return (
        <div className="flex flex-col gap-1.5">
            <label htmlFor={htmlFor} className={labelClass}>
                {label}
            </label>
            {children}
            {error ? (
                <p className="text-sm text-red-700">{error}</p>
            ) : hint ? (
                <p className="text-xs text-muted">{hint}</p>
            ) : null}
        </div>
    );
}

export function ErrorSummary({ errors }: { errors: Record<string, string> }) {
    const messages = Object.values(errors);
    if (messages.length === 0) {
        return null;
    }

    return (
        <div className="rounded-2xl bg-red-50 px-4 py-3 text-sm text-red-800 shadow-[0_0_0_1px_rgb(240_85_90/0.25)]">
            <ul className="list-inside list-disc">
                {messages.map((message, index) => (
                    <li key={index}>{message}</li>
                ))}
            </ul>
        </div>
    );
}

interface StatusPillProps {
    tone: 'ok' | 'warn' | 'neutral';
    children: ReactNode;
}

export function StatusPill({ tone, children }: StatusPillProps) {
    return <Badge tone={tone}>{children}</Badge>;
}

/** Formats basis points as a percentage label (550 → "5,5 %"). Display only. */
export function formatBps(bps: number): string {
    return `${(bps / 100).toLocaleString('es-AR')}%`;
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="ds-card flex flex-col items-center gap-3 px-6 py-12 text-center">
            <img src={dolphinWave} alt="" aria-hidden="true" className="h-24 w-24 object-contain" />
            <p className="text-base font-medium text-fg">{title}</p>
            {children}
        </div>
    );
}
