import type { ReactNode } from 'react';

/** Inline field error text, matching the shared ui kit's Field errors. */
export function FieldError({ children }: { children?: ReactNode }) {
    if (!children) {
        return null;
    }
    return <p className="mt-1 text-sm text-red-700">{children}</p>;
}

/** Import run status pill (pending/processing/completed/failed). */
export function ImportStatusPill({ status }: { status: string }) {
    const styles: Record<string, string> = {
        completed: 'bg-ok-bg text-ok',
        failed: 'bg-red-50 text-red-700',
        pending: 'bg-warn-bg text-warn',
        processing: 'bg-brand-tint text-ink',
    };
    const labels: Record<string, string> = {
        pending: 'En cola',
        processing: 'Procesando',
        completed: 'Completada',
        failed: 'Falló',
    };
    return (
        <span
            className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold ${styles[status] ?? styles.processing}`}
        >
            {labels[status] ?? status}
        </span>
    );
}
