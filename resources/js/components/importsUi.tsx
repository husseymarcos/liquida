import type { ReactNode } from 'react';

import { Badge } from './system';
import type { Tone } from './system';

/** Inline field error text, matching the shared ui kit's Field errors. */
export function FieldError({ children }: { children?: ReactNode }) {
    if (!children) {
        return null;
    }
    return <p className="mt-1 text-sm text-red-700">{children}</p>;
}

const importTones: Record<string, Tone> = {
    completed: 'ok',
    failed: 'alert',
    pending: 'warn',
    processing: 'accent',
};

const importLabels: Record<string, string> = {
    pending: 'En cola',
    processing: 'Procesando',
    completed: 'Completada',
    failed: 'Falló',
};

/** Import run status (pending/processing/completed/failed). */
export function ImportStatusPill({ status }: { status: string }) {
    return <Badge tone={importTones[status] ?? 'neutral'}>{importLabels[status] ?? status}</Badge>;
}
