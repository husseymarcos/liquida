import type { IvaMode } from './domain';

export type PeriodStatus = 'draft' | 'review' | 'closed';

export interface PeriodWarning {
    code: string;
    message: string;
}

export interface PeriodProp {
    id: number;
    year_month: string;
    status: PeriodStatus;
    closed_at: string | null;
    warnings: PeriodWarning[];
}

export interface PeriodRow {
    period: PeriodProp;
    import_count: number;
    transaction_count: number;
    net_payout_cents: number;
}

export interface GuardrailWarning {
    code: string;
    message: string;
    count?: number;
    subjects?: string[];
    lag_days?: number;
    primary_max_date?: string;
    secondary_max_date?: string;
}

export interface UnclassifiedSubject {
    subject: string;
    client_name: string;
    transaction_count: number;
    gross_cents: number;
    last_occurred_on: string;
    rep_ids: number[];
}

export interface Guardrails {
    balanced: boolean;
    has_statements: boolean;
    stale: boolean;
    line_total_cents: number;
    group_total_cents: number;
    commission_total_cents: number;
    adjustments_total_cents: number;
    net_payout_total_cents: number;
    unclassified_count: number;
    unassigned_count: number;
    missing_plan_rep_ids: number[];
    primary_max_date?: string;
    secondary_max_date?: string;
    has_primary: boolean;
    has_secondary: boolean;
    warnings: GuardrailWarning[];
    unclassified: UnclassifiedSubject[];
}

export interface PeriodImport {
    id: number;
    source_kind: string;
    original_filename: string;
    status: string;
    row_count: number;
    min_date: string | null;
    max_date: string | null;
    error_message: string | null;
}

export interface TemplateOption {
    id: number;
    name: string;
    source_kind: string;
}

export interface PeriodRepOption {
    id: number;
    code: string;
    name: string;
    active: boolean;
}

export interface SummaryGroup {
    category: string;
    payment_method: string;
    line_count: number;
    gross_cents: number;
    base_cents: number;
    commission_cents: number;
}

export interface StatementLineProp {
    id: number;
    transaction_id: number | null;
    description: string;
    base_cents: number;
    rate_bps: number;
    split_bps: number;
    iva_adjusted: boolean;
    commission_cents: number;
}

export interface StatementProp {
    id: number;
    rep_id: number;
    rep_name: string;
    rep_code: string;
    plan_id: number | null;
    gross_volume_cents: number;
    commission_cents: number;
    adjustments_cents: number;
    net_payout_cents: number;
    iva_mode: IvaMode;
    status: string;
    status_label: string;
    has_pdf: boolean;
    groups: SummaryGroup[];
    lines: StatementLineProp[];
}

export interface CompanyRow {
    statement_id: number;
    rep_id: number;
    rep_name: string;
    rep_code: string;
    gross_volume_cents: number;
    commission_cents: number;
    adjustments_cents: number;
    net_payout_cents: number;
    has_pdf: boolean;
}

export interface CompanySection {
    iva_mode: IvaMode;
    label: string;
    note: string;
    rows: CompanyRow[];
    gross_volume_cents: number;
    commission_cents: number;
    adjustments_cents: number;
    net_payout_cents: number;
    rep_count: number;
}

export interface AdjustmentProp {
    id: number;
    rep_id: number;
    rep_name: string;
    rep_code: string;
    amount_cents: number;
    reason: string;
    created_at: string;
}

export const PERIOD_STATUS_LABELS: Record<PeriodStatus, string> = {
    draft: 'Borrador',
    review: 'En revisión',
    closed: 'Cerrado',
};

/** Parses a pesos amount typed by the admin (e.g. "1234,56") into integer cents without floating-point math. Returns null when invalid. */
export function parsePesosToCents(value: string): number | null {
    const trimmed = value.trim().replace(/\$/g, '').trim();
    if (!trimmed) {
        return null;
    }
    const negative = trimmed.startsWith('-');
    const unsigned = negative ? trimmed.slice(1) : trimmed;
    if (!/^\d+([.,]\d{0,2})?$/.test(unsigned)) {
        return null;
    }
    const normalized = unsigned.replace(',', '.');
    const [intPart, fracPart = ''] = normalized.split('.');
    const cents = Number(intPart) * 100 + Number(fracPart.padEnd(2, '0') || '0');
    if (!Number.isSafeInteger(cents)) {
        return null;
    }
    return negative ? -cents : cents;
}
