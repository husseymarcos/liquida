import { Link } from '@inertiajs/react';
import { useState } from 'react';
import type { ReactNode } from 'react';

import {
    Alert,
    ArrowUpRight,
    Check,
    Eye,
    EyeOff,
    FileUp,
    Lock,
    More,
    PieChart,
    Receipt,
    Sparkle,
    Users,
    Wave,
} from '../../components/icons';
import { EmptyState, primaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type {
    Dashboard,
    DashboardActivity,
    DashboardCategory,
    DashboardChecks,
    DashboardPeriod,
    DashboardRep,
} from '../../types/dashboard';
import type { WorkspaceProp } from '../../types/domain';
import { formatCents } from '../../types/imports';
import { PERIOD_STATUS_LABELS } from '../../types/periods';

interface Props {
    workspace: WorkspaceProp;
    dashboard: Dashboard;
}

const CATEGORY_COLORS = ['#0b7db8', '#5bdcf0', '#a8dcf2', '#cbd5db'];

const cardClass = 'min-w-0 rounded-[28px] bg-white p-5 sm:p-6';

/** "diciembre de 2026" → "diciembre". */
function monthOf(label: string): string {
    return label.split(' ')[0] ?? label;
}

/** "diciembre de 2026" → "Dic". */
function shortMonth(label: string): string {
    const month = monthOf(label);
    return month.charAt(0).toUpperCase() + month.slice(1, 3);
}

/** Basis points as a signed percent label (2500 → "+25%"). Display only. */
function changeLabel(bps: number): string {
    const sign = bps > 0 ? '+' : bps < 0 ? '−' : '';
    return `${sign}${(Math.abs(bps) / 100).toLocaleString('es-AR', { maximumFractionDigits: 1 })}%`;
}

function shareLabel(bps: number): string {
    return `${Math.round(bps / 100)}%`;
}

function shortDate(iso: string): string {
    return new Date(iso).toLocaleDateString('es-AR', { day: '2-digit', month: '2-digit' });
}

function Money({ cents, hidden, className = '' }: { cents: number; hidden?: boolean; className?: string }) {
    if (hidden) {
        return <span className={`tabular-nums ${className}`}>$ ••••••</span>;
    }
    const formatted = formatCents(cents);
    const comma = formatted.lastIndexOf(',');
    return (
        <span className={`tabular-nums ${className}`}>
            {formatted.slice(0, comma)}
            <span className="opacity-45">{formatted.slice(comma)}</span>
        </span>
    );
}

function CardHeader({ icon, title, children }: { icon: ReactNode; title: string; children?: ReactNode }) {
    return (
        <div className="flex items-center justify-between gap-3">
            <div className="flex min-w-0 items-center gap-3">
                <span className="grid h-11 w-11 shrink-0 place-items-center rounded-full border border-gray-200 text-ink">
                    {icon}
                </span>
                <h2 className="truncate text-lg font-medium text-ink">{title}</h2>
            </div>
            {children}
        </div>
    );
}

export default function Show({ workspace, dashboard }: Props) {
    const [hidden, setHidden] = useState(false);
    const base = `/workspaces/${workspace.id}`;
    const period = dashboard.period;

    if (!period) {
        return (
            <AppLayout workspace={workspace} title="Inicio" hideTitle>
                <EmptyState title="Todavía no hay períodos para mostrar.">
                    <p className="max-w-sm text-sm text-gray-500">
                        Abrí el primer período, importá las ventas y calculá: acá vas a ver cuánto se liquida.
                    </p>
                    <Link href={`${base}/periods/create`} className={primaryButtonClass}>
                        Abrir período
                    </Link>
                </EmptyState>
            </AppLayout>
        );
    }

    const periodUrl = `${base}/periods/${period.id}`;

    return (
        <AppLayout workspace={workspace} title="Inicio" hideTitle>
            <h1 className="sr-only">Inicio</h1>
            <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
                <PayoutCard
                    className="lg:col-span-7"
                    dashboard={dashboard}
                    period={period}
                    periodUrl={periodUrl}
                    base={base}
                    hidden={hidden}
                    onToggleHidden={() => setHidden((value) => !value)}
                />
                <CommissionCard className="lg:col-span-5" dashboard={dashboard} periodUrl={periodUrl} hidden={hidden} />

                <CategoriesCard
                    className="lg:col-span-4"
                    categories={dashboard.categories}
                    commissionCents={dashboard.totals.commission_cents}
                    changeBps={dashboard.totals.commission_change_bps}
                    period={period}
                    hidden={hidden}
                />
                <RepsCard
                    className="lg:col-span-4"
                    reps={dashboard.reps}
                    grossCents={dashboard.totals.gross_cents}
                    changeBps={dashboard.totals.gross_change_bps}
                    previousLabel={dashboard.totals.previous_label}
                    sameDays={dashboard.totals.same_days}
                    repsUrl={`${base}/reps`}
                    hidden={hidden}
                />
                <ActivityCard
                    className="lg:col-span-4"
                    checks={dashboard.checks}
                    period={period}
                    periodUrl={periodUrl}
                    activity={dashboard.activity}
                    base={base}
                    hidden={hidden}
                />
            </div>
        </AppLayout>
    );
}

interface PayoutCardProps {
    className: string;
    dashboard: Dashboard;
    period: DashboardPeriod;
    periodUrl: string;
    base: string;
    hidden: boolean;
    onToggleHidden: () => void;
}

function PayoutCard({ className, dashboard, period, periodUrl, base, hidden, onToggleHidden }: PayoutCardProps) {
    const closed = period.status === 'closed';
    return (
        <section className={`${cardClass} flex flex-col gap-8 ${className}`} aria-label="Total a liquidar">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <nav aria-label="Período" className="flex gap-1 rounded-full bg-panel p-1">
                    {dashboard.periods.map((chip) => {
                        const active = chip.id === period.id;
                        return (
                            <Link
                                key={chip.id}
                                href={`${base}?period=${chip.id}`}
                                preserveScroll
                                aria-current={active ? 'true' : undefined}
                                title={chip.label}
                                className={`flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-sm transition ${
                                    active
                                        ? 'bg-white font-semibold text-ink shadow-sm'
                                        : 'font-medium text-gray-500 hover:text-ink'
                                }`}
                            >
                                <span
                                    aria-hidden="true"
                                    className={`h-2 w-2 rounded-full ${chip.status === 'closed' ? 'bg-ok' : 'bg-brand'}`}
                                />
                                {shortMonth(chip.label)}
                            </Link>
                        );
                    })}
                </nav>
                <div className="text-right">
                    <p className="text-xs text-gray-500">Estado del período</p>
                    <p className="mt-0.5 flex items-center justify-end gap-1.5 text-base font-semibold text-ink">
                        {closed ? <Lock className="h-4 w-4 text-ok" /> : <Wave className="h-4 w-4 text-brand-deep" />}
                        {closed && period.closed_at
                            ? `Cerrado el ${shortDate(period.closed_at)}`
                            : PERIOD_STATUS_LABELS[period.status]}
                    </p>
                </div>
            </div>

            <div>
                <p className="text-sm text-gray-500">Total a liquidar · {period.label}</p>
                <div className="mt-2 flex flex-wrap items-center gap-3">
                    <p className="text-4xl font-medium tracking-tight text-ink sm:text-6xl">
                        <Money cents={dashboard.totals.net_payout_cents} hidden={hidden} />
                    </p>
                    <button
                        type="button"
                        onClick={onToggleHidden}
                        aria-pressed={hidden}
                        aria-label={hidden ? 'Mostrar montos' : 'Ocultar montos'}
                        title={hidden ? 'Mostrar montos' : 'Ocultar montos'}
                        className="grid h-9 w-9 place-items-center rounded-full bg-panel text-gray-600 transition hover:text-ink"
                    >
                        {hidden ? <EyeOff className="h-[18px] w-[18px]" /> : <Eye className="h-[18px] w-[18px]" />}
                    </button>
                </div>
                {dashboard.totals.adjustments_cents !== 0 && (
                    <p className="mt-2 text-sm text-gray-500">
                        Incluye <Money cents={dashboard.totals.adjustments_cents} hidden={hidden} /> en ajustes
                    </p>
                )}
            </div>

            <div className="mt-auto flex items-end justify-between gap-4">
                <div className="flex flex-wrap items-center gap-2">
                    <Link
                        href={periodUrl}
                        className="inline-flex items-center gap-2 rounded-full bg-ink px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-[#124e64]"
                    >
                        <Receipt className="h-4 w-4" />
                        Ver liquidaciones
                    </Link>
                    <Link
                        href={`${periodUrl}/total-company`}
                        className="inline-flex items-center gap-2 rounded-full border border-ink/80 px-5 py-2.5 text-sm font-semibold text-ink transition hover:bg-brand-tint"
                    >
                        Total compañía
                    </Link>
                </div>
                <Link
                    href={`${base}/periods`}
                    aria-label="Todos los períodos"
                    title="Todos los períodos"
                    className="grid h-16 w-16 shrink-0 place-items-center rounded-full bg-brand text-ink transition hover:scale-105 hover:bg-[#4fd3e8] motion-reduce:hover:scale-100 sm:h-[72px] sm:w-[72px]"
                >
                    <ArrowUpRight className="h-7 w-7" />
                </Link>
            </div>
        </section>
    );
}

function CommissionCard({
    className,
    dashboard,
    periodUrl,
    hidden,
}: {
    className: string;
    dashboard: Dashboard;
    periodUrl: string;
    hidden: boolean;
}) {
    const { pacing, totals } = dashboard;
    const amount = pacing ? pacing.projected_commission_cents : totals.commission_cents;
    const change = pacing ? pacing.commission_change_bps : totals.commission_change_bps;
    const previousMonth = totals.previous_label ? monthOf(totals.previous_label) : null;

    return (
        <section
            className={`relative isolate flex min-w-0 flex-col gap-6 overflow-hidden rounded-[28px] bg-brand p-5 text-ink sm:p-6 ${className}`}
            aria-label="Comisión"
        >
            <Sparkle
                className="pointer-events-none absolute -top-6 -right-8 -z-10 h-56 w-56 text-white/30"
                fill="currentColor"
                stroke="none"
            />

            <div className="flex items-center justify-between gap-3">
                <span className="inline-flex items-center gap-2 rounded-full bg-ink py-1 pr-1 pl-4 text-xs font-semibold tracking-wider text-white uppercase">
                    {pacing ? `Día ${pacing.through_day} de ${pacing.days_in_month}` : 'Mes completo'}
                    <span className="grid h-7 w-7 place-items-center rounded-full bg-brand text-ink">
                        <Sparkle className="h-4 w-4" fill="currentColor" stroke="none" />
                    </span>
                </span>
                <Link
                    href={periodUrl}
                    aria-label="Ver período"
                    title="Ver período"
                    className="grid h-10 w-10 place-items-center rounded-full bg-white/45 transition hover:bg-white/70"
                >
                    <More className="h-5 w-5" />
                </Link>
            </div>

            <div>
                <p className="text-sm font-medium">{pacing ? 'Comisión proyectada al cierre' : 'Comisión del mes'}</p>
                <div className="mt-2 flex flex-wrap items-center gap-3">
                    <p className="text-[2rem] leading-tight font-medium tracking-tight sm:text-5xl">
                        <Money cents={amount} hidden={hidden} />
                    </p>
                    {change !== null && previousMonth && (
                        <span className="rounded-full bg-white px-3 py-1 text-xs font-semibold text-ok">
                            {changeLabel(change)} vs {previousMonth}
                            {pacing ? ` (días 1–${pacing.through_day})` : ''}
                        </span>
                    )}
                </div>
                {pacing && (
                    <p className="mt-2 text-sm">
                        Llevás <Money cents={totals.commission_cents} hidden={hidden} className="font-semibold" /> en{' '}
                        {pacing.through_day} {pacing.through_day === 1 ? 'día' : 'días'}.
                    </p>
                )}
            </div>

            <div className="mt-auto grid grid-cols-2 gap-3">
                <div className="rounded-2xl bg-white/45 px-4 py-3">
                    <p className="text-xs font-medium">Vendedores</p>
                    <p className="mt-1 flex items-center gap-2 text-xl font-semibold tabular-nums">
                        <Users className="h-5 w-5" />
                        {totals.rep_count}
                    </p>
                </div>
                <div className="rounded-2xl bg-white/45 px-4 py-3">
                    <p className="text-xs font-medium">Movimientos</p>
                    <p className="mt-1 flex items-center gap-2 text-xl font-semibold tabular-nums">
                        <Receipt className="h-5 w-5" />
                        {totals.transaction_count.toLocaleString('es-AR')}
                    </p>
                </div>
            </div>
        </section>
    );
}

/** Folds everything past the third category into "Otros" so the donut stays legible. */
function donutSlices(categories: DashboardCategory[]): DashboardCategory[] {
    if (categories.length <= 4) {
        return categories;
    }
    const rest = categories.slice(3);
    return [
        ...categories.slice(0, 3),
        {
            name: 'Otros',
            commission_cents: rest.reduce((sum, c) => sum + c.commission_cents, 0),
            share_bps: rest.reduce((sum, c) => sum + c.share_bps, 0),
        },
    ];
}

function Donut({ slices, children }: { slices: DashboardCategory[]; children: ReactNode }) {
    const radius = 80;
    const circumference = 2 * Math.PI * radius;
    const gap = slices.length > 1 ? 10 : 0;
    let offset = 0;

    return (
        <div className="relative mx-auto h-52 w-52">
            <svg viewBox="0 0 200 200" className="h-full w-full -rotate-90" aria-hidden="true">
                <circle cx="100" cy="100" r={radius} fill="none" stroke="#eef2f4" strokeWidth="16" />
                {slices.map((slice, index) => {
                    const length = Math.max((circumference * slice.share_bps) / 10_000 - gap, 0);
                    const dash = (
                        <circle
                            key={slice.name}
                            cx="100"
                            cy="100"
                            r={radius}
                            fill="none"
                            stroke={CATEGORY_COLORS[index % CATEGORY_COLORS.length]}
                            strokeWidth="16"
                            strokeLinecap="round"
                            strokeDasharray={`${length} ${circumference - length}`}
                            strokeDashoffset={-offset}
                        />
                    );
                    offset += (circumference * slice.share_bps) / 10_000;
                    return dash;
                })}
            </svg>
            <div className="absolute inset-0 flex flex-col items-center justify-center text-center">{children}</div>
        </div>
    );
}

function CategoriesCard({
    className,
    categories,
    commissionCents,
    changeBps,
    period,
    hidden,
}: {
    className: string;
    categories: DashboardCategory[];
    commissionCents: number;
    changeBps: number | null;
    period: DashboardPeriod;
    hidden: boolean;
}) {
    const slices = donutSlices(categories);
    const top = slices[0];

    return (
        <section className={`${cardClass} flex flex-col gap-5 ${className}`}>
            <CardHeader icon={<PieChart className="h-5 w-5" />} title="Comisión por rubro">
                <span className="rounded-full border border-gray-200 px-3.5 py-1.5 text-sm font-medium text-ink capitalize">
                    {monthOf(period.label)}
                </span>
            </CardHeader>

            {slices.length === 0 ? (
                <p className="py-10 text-center text-sm text-gray-500">
                    Calculá el período para ver la comisión por rubro.
                </p>
            ) : (
                <>
                    <Donut slices={slices}>
                        <p className="text-lg font-semibold tracking-tight text-ink">
                            <Money cents={commissionCents} hidden={hidden} />
                        </p>
                        {changeBps !== null && (
                            <p className={`text-sm font-semibold ${changeBps < 0 ? 'text-alert' : 'text-ok'}`}>
                                {changeLabel(changeBps)}
                            </p>
                        )}
                    </Donut>

                    {top && (
                        <p className="mx-auto inline-flex items-center gap-2 rounded-full border border-gray-200 px-4 py-1.5 text-sm text-ink">
                            <Sparkle className="h-4 w-4 text-brand-deep" />
                            {top.name} genera el{' '}
                            <span className="font-semibold text-brand-deep">{shareLabel(top.share_bps)}</span>
                        </p>
                    )}

                    <ul className="flex flex-col gap-2.5 text-sm">
                        {slices.map((slice, index) => (
                            <li key={slice.name} className="flex min-w-0 items-center gap-2">
                                <span
                                    aria-hidden="true"
                                    className="h-2.5 w-2.5 shrink-0 rounded-full"
                                    style={{ backgroundColor: CATEGORY_COLORS[index % CATEGORY_COLORS.length] }}
                                />
                                <span className={`truncate ${index === 0 ? 'font-medium text-ink' : 'text-gray-500'}`}>
                                    {slice.name}
                                </span>
                                <Money
                                    cents={slice.commission_cents}
                                    hidden={hidden}
                                    className={`ml-auto text-xs ${index === 0 ? 'text-ink' : 'text-gray-500'}`}
                                />
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </section>
    );
}

const REPS_SHOWN = 4;

function RepsCard({
    className,
    reps,
    grossCents,
    changeBps,
    previousLabel,
    sameDays,
    repsUrl,
    hidden,
}: {
    className: string;
    reps: DashboardRep[];
    grossCents: number;
    changeBps: number | null;
    previousLabel: string | null;
    sameDays: boolean;
    repsUrl: string;
    hidden: boolean;
}) {
    const shown = reps.slice(0, REPS_SHOWN);
    const topPayout = shown[0]?.net_payout_cents ?? 0;

    return (
        <section className={`${cardClass} flex flex-col gap-5 ${className}`}>
            <CardHeader icon={<Users className="h-5 w-5" />} title="Vendedores">
                <Link
                    href={repsUrl}
                    className="flex flex-col items-end gap-1 text-sm font-semibold text-ink hover:text-brand-deep"
                >
                    <span className="flex items-center gap-1.5">
                        <Users className="h-4 w-4" />
                        {reps.length} activos
                    </span>
                    <span aria-hidden="true" className="h-1 w-full rounded-full bg-brand" />
                </Link>
            </CardHeader>

            <div>
                <p className="text-[2rem] leading-tight font-medium tracking-tight text-ink sm:text-4xl">
                    <Money cents={grossCents} hidden={hidden} />
                </p>
                <p className="mt-1 text-xs text-gray-500">
                    Volumen bruto
                    {changeBps !== null && previousLabel && (
                        <>
                            {' · '}
                            <span className={`font-semibold ${changeBps < 0 ? 'text-alert' : 'text-ok'}`}>
                                {changeLabel(changeBps)}
                            </span>{' '}
                            vs {sameDays ? 'mismos días de ' : ''}
                            {monthOf(previousLabel)}
                        </>
                    )}
                </p>
            </div>

            {shown.length === 0 ? (
                <p className="text-sm text-gray-500">Todavía no hay liquidaciones calculadas.</p>
            ) : (
                <ul className="flex flex-col gap-4">
                    {shown.map((rep, index) => {
                        const width = topPayout > 0 ? Math.max((rep.net_payout_cents / topPayout) * 100, 4) : 0;
                        const leader = index === 0;
                        return (
                            <li key={rep.id}>
                                <div className="flex items-baseline justify-between gap-3 text-sm">
                                    <span className={`truncate ${leader ? 'font-medium text-ink' : 'text-gray-500'}`}>
                                        {rep.name}
                                    </span>
                                    <Money
                                        cents={rep.net_payout_cents}
                                        hidden={hidden}
                                        className={leader ? 'font-medium text-ink' : 'text-gray-500'}
                                    />
                                </div>
                                <div className="relative mt-2 h-2.5 rounded-full bg-gray-100">
                                    <div
                                        className={`h-full rounded-full ${leader ? 'bg-brand' : 'bg-gray-200'}`}
                                        style={{ width: `${width}%` }}
                                    />
                                    {leader && (
                                        <span
                                            className="absolute top-1/2 -translate-x-full -translate-y-1/2 rounded-full bg-ink px-2.5 py-0.5 text-[11px] font-semibold text-white"
                                            style={{ left: `${width}%` }}
                                        >
                                            {shareLabel(rep.share_bps)}
                                        </span>
                                    )}
                                </div>
                            </li>
                        );
                    })}
                </ul>
            )}
            {reps.length > REPS_SHOWN && (
                <p className="-mt-1 text-xs text-gray-500">y {reps.length - REPS_SHOWN} más</p>
            )}
        </section>
    );
}

function CheckItem({
    checks,
    period,
    periodUrl,
}: {
    checks: DashboardChecks;
    period: DashboardPeriod;
    periodUrl: string;
}) {
    if (period.status === 'closed') {
        return (
            <div className="flex items-center gap-3 rounded-2xl border border-ok/25 bg-ok-bg/50 p-3">
                <span className="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-white text-ok">
                    <Lock className="h-5 w-5" />
                </span>
                <div className="min-w-0">
                    <p className="text-sm font-medium text-ink">Período cerrado</p>
                    <p className="text-xs text-ok">Liquidaciones congeladas, cuadran al centavo</p>
                </div>
            </div>
        );
    }

    const issues =
        checks.warnings.length + (checks.stale ? 1 : 0) + (checks.has_statements && !checks.balanced ? 1 : 0);
    if (issues === 0 && checks.has_statements) {
        return (
            <div className="flex items-center gap-3 rounded-2xl border border-ok/25 bg-ok-bg/50 p-3">
                <span className="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-white text-ok">
                    <Check className="h-5 w-5" />
                </span>
                <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium text-ink">Cuadra al centavo</p>
                    <p className="text-xs text-ok">Sin alertas: listo para cerrar</p>
                </div>
                <Link
                    href={periodUrl}
                    className="rounded-full bg-ink px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-[#124e64]"
                >
                    Cerrar
                </Link>
            </div>
        );
    }

    const title = !checks.has_statements
        ? 'Falta calcular el período'
        : checks.unclassified_count > 0
          ? `${checks.unclassified_count} ${checks.unclassified_count === 1 ? 'movimiento' : 'movimientos'} sin rubro`
          : checks.stale
            ? 'Hay cambios sin recalcular'
            : `${issues} ${issues === 1 ? 'alerta' : 'alertas'} antes del cierre`;

    return (
        <div className="flex items-center gap-3 rounded-2xl border border-warn/30 bg-warn-bg/60 p-3">
            <span className="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-white text-warn">
                <Alert className="h-5 w-5" />
            </span>
            <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium text-ink">{title}</p>
                <p className="text-xs text-warn">Revisalo antes de cerrar</p>
            </div>
            <Link
                href={periodUrl}
                className="rounded-full bg-ink px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-[#124e64]"
            >
                Revisar
            </Link>
        </div>
    );
}

function ActivityCard({
    className,
    checks,
    period,
    periodUrl,
    activity,
    base,
    hidden,
}: {
    className: string;
    checks: DashboardChecks;
    period: DashboardPeriod;
    periodUrl: string;
    activity: DashboardActivity[];
    base: string;
    hidden: boolean;
}) {
    return (
        <section className={`${cardClass} flex flex-col gap-4 ${className}`}>
            <CardHeader icon={<Receipt className="h-5 w-5" />} title="Actividad">
                <Link
                    href={`${base}/imports`}
                    aria-label="Ver importaciones"
                    title="Ver importaciones"
                    className="grid h-11 w-11 place-items-center rounded-full border border-gray-200 text-ink transition hover:bg-brand-tint"
                >
                    <More className="h-5 w-5" />
                </Link>
            </CardHeader>

            <CheckItem checks={checks} period={period} periodUrl={periodUrl} />

            <ul className="flex flex-col divide-y divide-gray-100">
                {activity.map((item) => (
                    <li key={`${item.kind}-${item.period_id}-${item.at}`}>
                        <Link
                            href={`${base}/periods/${item.period_id}`}
                            className="-mx-2 flex items-center gap-3 rounded-xl px-2 py-3 transition hover:bg-panel"
                        >
                            <span className="grid h-10 w-10 shrink-0 place-items-center rounded-full border border-gray-200 text-ink">
                                {item.kind === 'close' ? (
                                    <Lock className="h-[18px] w-[18px]" />
                                ) : (
                                    <FileUp className="h-[18px] w-[18px]" />
                                )}
                            </span>
                            <div className="min-w-0 flex-1">
                                <p className="truncate text-sm font-medium text-ink">{item.title}</p>
                                <p className="truncate text-xs text-gray-500">
                                    {item.detail} · {shortDate(item.at)}
                                </p>
                            </div>
                            {item.amount_cents !== null && (
                                <Money
                                    cents={item.amount_cents}
                                    hidden={hidden}
                                    className="text-sm font-semibold text-ok"
                                />
                            )}
                        </Link>
                    </li>
                ))}
            </ul>
        </section>
    );
}
