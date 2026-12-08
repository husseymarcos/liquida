import type { ReactNode } from 'react';

import dolphinWave from '../../images/dolphin-wave.webp';

export const inputClass =
    'w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm text-ink shadow-sm outline-none transition focus:border-brand-deep focus:ring-2 focus:ring-brand/40 disabled:bg-gray-50 disabled:text-gray-400';

export const labelClass = 'block text-sm font-medium text-ink';

export const primaryButtonClass =
    'inline-flex items-center gap-2 rounded-full bg-brand-deep px-4 py-2 text-sm font-semibold text-white shadow-sm transition hover:bg-brand-mid disabled:cursor-not-allowed disabled:opacity-60';

export const secondaryButtonClass =
    'inline-flex items-center gap-2 rounded-full border border-gray-300 bg-white px-4 py-2 text-sm font-semibold text-ink shadow-sm transition hover:bg-brand-tint disabled:cursor-not-allowed disabled:opacity-60';

export const ghostButtonClass =
    'inline-flex items-center gap-1 rounded-full px-3 py-1.5 text-sm font-medium text-gray-600 transition hover:bg-brand-tint hover:text-ink disabled:cursor-not-allowed disabled:opacity-60';

export const dangerButtonClass =
    'inline-flex items-center gap-1 rounded-full px-3 py-1.5 text-sm font-medium text-red-700 transition hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-60';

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
                <p className="text-xs text-gray-500">{hint}</p>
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
        <div className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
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
    const classes =
        tone === 'ok' ? 'bg-ok-bg text-ok' : tone === 'warn' ? 'bg-warn-bg text-warn' : 'bg-brand-tint text-ink';

    return (
        <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold ${classes}`}>
            {children}
        </span>
    );
}

/** Formats basis points as a percentage label (550 → "5,5 %"). Display only. */
export function formatBps(bps: number): string {
    return `${(bps / 100).toLocaleString('es-AR')}%`;
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-gray-300 bg-white px-6 py-12 text-center">
            <img src={dolphinWave} alt="" aria-hidden="true" className="h-24 w-24 object-contain" />
            <p className="text-base font-semibold text-ink">{title}</p>
            {children}
        </div>
    );
}
