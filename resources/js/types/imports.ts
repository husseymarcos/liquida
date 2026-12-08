export interface WorkspaceSummary {
    id: number;
    name: string;
    slug: string;
}

export interface ColumnMapping {
    date: string;
    rep_code: string;
    client_name: string;
    category: string;
    payment_method: string;
    gross_amount: string;
    status: string;
    external_ref?: string;
}

export type ExclusionOperator = 'eq' | 'neq' | 'contains' | 'not_contains';

export interface ExclusionRule {
    field: string;
    operator: ExclusionOperator;
    value: string;
}

export interface FilterRules {
    exclude: ExclusionRule[];
}

export interface ImportTemplateRecord {
    id: number;
    workspace_id: number;
    name: string;
    source_kind: string;
    created_at?: string;
}

export interface ImportRecord {
    id: number;
    workspace_id: number;
    period_id: number;
    template_id: number | null;
    source_kind: string;
    original_filename: string;
    row_count: number;
    min_date: string | null;
    max_date: string | null;
    status: string;
    error_message: string | null;
    created_at?: string;
}

export interface TransactionRecord {
    id: number;
    occurred_on: string;
    client_name: string;
    raw_category: string | null;
    payment_method: string | null;
    gross_cents: number;
    external_ref: string | null;
    rep_id: number | null;
    source_kind: string;
}

export interface PreviewData {
    headers: string[];
    rows: string[][];
    storage_path: string;
    file_name: string;
}

export const LOGICAL_FIELDS: {
    key: keyof ColumnMapping;
    label: string;
    required: boolean;
}[] = [
    { key: 'date', label: 'Fecha', required: true },
    { key: 'rep_code', label: 'Código de vendedor', required: false },
    { key: 'client_name', label: 'Cliente', required: true },
    { key: 'category', label: 'Categoría', required: false },
    { key: 'payment_method', label: 'Método de pago', required: false },
    { key: 'gross_amount', label: 'Monto bruto', required: true },
    { key: 'status', label: 'Estado', required: false },
    { key: 'external_ref', label: 'Referencia externa', required: false },
];

export const OPERATORS: { value: ExclusionOperator; label: string }[] = [
    { value: 'eq', label: 'es igual a' },
    { value: 'neq', label: 'no es igual a' },
    { value: 'contains', label: 'contiene' },
    { value: 'not_contains', label: 'no contiene' },
];

export function sourceKindLabel(kind: string): string {
    return kind === 'secondary_transfers' ? 'Transferencias / cobranzas' : 'Ventas principales';
}

export const STATUS_LABELS: Record<string, string> = {
    pending: 'En cola',
    processing: 'Procesando',
    completed: 'Completada',
    failed: 'Falló',
};

/** Formats integer cents as LATAM money without floating-point math. */
export function formatCents(cents: number): string {
    const sign = cents < 0 ? '-' : '';
    const digits = String(Math.abs(cents)).padStart(3, '0');
    const intPart = digits.slice(0, -2).replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    const fracPart = digits.slice(-2);
    return `${sign}$ ${intPart},${fracPart}`;
}

export function currentYearMonth(): string {
    const now = new Date();
    const month = String(now.getMonth() + 1).padStart(2, '0');
    return `${now.getFullYear()}-${month}`;
}
