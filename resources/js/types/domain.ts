export interface WorkspaceProp {
    id: number;
    name: string;
    slug: string;
}

export interface RepProp {
    id: number;
    code: string;
    name: string;
    email: string | null;
    active: boolean;
    portal_url: string;
}

export interface RepOption {
    id: number;
    code: string;
    name: string;
    active: boolean;
}

export type IvaMode = 'included' | 'excluded' | 'none';

export interface RateRuleInput {
    payment_method: string;
    category: string;
    rate_bps: number;
    split_bps: number | null;
}

export interface PromoInput {
    payment_method: string;
    category: string;
    extra_bps: number;
    start_date: string;
    end_date: string;
}

export interface PlanProp {
    id: number;
    name: string;
    rep_id: number | null;
    rep_name: string | null;
    valid_from: string;
    iva_mode: IvaMode;
    iva_rate_bps: number;
    split_bps: number;
    default_rate_bps: number;
    rate_rules: RateRuleInput[];
    promos: PromoInput[];
}

export type MatchType = 'exact' | 'contains' | 'regex';

export interface CategoryRuleProp {
    id: number;
    workspace_id: number;
    match_type: MatchType;
    pattern: string;
    category_name: string;
    priority: number;
    created_at: string;
    updated_at: string;
}

export interface RepFormData {
    code: string;
    name: string;
    email: string;
    active: boolean;
}

export interface PlanFormData {
    name: string;
    rep_id: number | null;
    valid_from: string;
    iva_mode: IvaMode;
    iva_rate_bps: number;
    split_bps: number;
    default_rate_bps: number;
    rate_rules: RateRuleInput[];
    promos: PromoInput[];
}

export interface CategoryRuleFormData {
    match_type: MatchType;
    pattern: string;
    category_name: string;
    priority: number;
}
