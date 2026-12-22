import type { PeriodStatus } from './periods';

export interface DashboardPeriod {
    id: number;
    year_month: string;
    label: string;
    status: PeriodStatus;
    closed_at: string | null;
    net_payout_cents: number;
}

export interface DashboardTotals {
    net_payout_cents: number;
    commission_cents: number;
    adjustments_cents: number;
    gross_cents: number;
    rep_count: number;
    transaction_count: number;
    previous_label: string | null;
    previous_commission_cents: number | null;
    commission_change_bps: number | null;
    gross_change_bps: number | null;
    same_days: boolean;
}

export interface DashboardPacing {
    through_day: number;
    days_in_month: number;
    projected_commission_cents: number;
    commission_change_bps: number | null;
}

export interface DashboardSale {
    line_id: number;
    client: string;
    rate_bps: number;
    commission_cents: number;
}

export interface DashboardCategory {
    name: string;
    commission_cents: number;
    share_bps: number;
    sale_count: number;
    top_sales: DashboardSale[];
}

export interface DashboardDay {
    commission_cents: number;
    sale_count: number;
}

export interface DashboardRep {
    id: number;
    code: string;
    name: string;
    commission_cents: number;
    net_payout_cents: number;
    share_bps: number;
    category_cents: Record<string, number>;
}

export interface DashboardChecks {
    has_statements: boolean;
    balanced: boolean;
    stale: boolean;
    unclassified_count: number;
    warnings: { code: string; message: string; count?: number }[];
}

export interface DashboardActivity {
    kind: 'import' | 'close';
    title: string;
    detail: string;
    amount_cents: number | null;
    period_id: number;
    at: string;
}

export interface Dashboard {
    periods: DashboardPeriod[];
    period: DashboardPeriod | null;
    totals: DashboardTotals;
    pacing: DashboardPacing | null;
    categories: DashboardCategory[];
    reps: DashboardRep[];
    daily: { current: DashboardDay[]; previous: DashboardDay[] };
    checks: DashboardChecks;
    activity: DashboardActivity[];
}
