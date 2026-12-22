import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { formatBps, formatCents } from '../lib/format';
import type { Dashboard, DashboardChecks, DashboardPeriod } from '../types/dashboard';
import { DayBars, PaceLine, RankBar, ShareStack } from './charts';
import { buttonClass, Gem, Money } from './system';
import type { Tone } from './system';

export type TileId = 'total' | 'cierre' | 'vendedores' | 'ritmo' | 'rubros';

export const TILES: { id: TileId; title: string; surface: string; place: string }[] = [
    { id: 'total', title: 'Total a liquidar', surface: 'ds-panel-sea', place: 'lg:col-span-5' },
    { id: 'cierre', title: 'Cierre', surface: 'ds-panel-dark', place: 'lg:col-span-3' },
    { id: 'vendedores', title: 'Vendedores', surface: 'ds-card', place: 'lg:col-span-4 lg:row-span-2' },
    { id: 'ritmo', title: 'Comisión por día', surface: 'ds-card', place: 'lg:col-span-5' },
    { id: 'rubros', title: 'Rubros', surface: 'ds-card', place: 'lg:col-span-3' },
];

const REPS_SHOWN = 7;

export interface TileProps {
    dashboard: Dashboard;
    period: DashboardPeriod;
    base: string;
    hidden: boolean;
}

function monthOf(label: string): string {
    return label.split(' ')[0] ?? label;
}

function capital(text: string): string {
    return text.charAt(0).toUpperCase() + text.slice(1);
}

function count(amount: number, one: string, many: string): string {
    return `${amount.toLocaleString('es-AR')} ${amount === 1 ? one : many}`;
}

function shortDate(iso: string): string {
    return new Date(iso).toLocaleDateString('es-AR', { day: '2-digit', month: '2-digit' });
}

function Amount({ cents, hidden, className = '' }: { cents: number; hidden: boolean; className?: string }) {
    return <Money cents={cents} hidden={hidden} className={`whitespace-nowrap ${className}`} />;
}

function lastDayOf({ pacing, daily }: Dashboard): number {
    return pacing ? pacing.through_day : daily.current.length;
}

function warningLabel({ code, message, count: amount = 0 }: DashboardChecks['warnings'][number]): string {
    switch (code) {
        case 'missing_plan':
            return 'Hay vendedores sin plan vigente';
        case 'unassigned_transactions':
            return `${count(amount, 'movimiento', 'movimientos')} sin vendedor`;
        case 'missing_secondary':
            return 'Sin archivo de cobranzas';
        case 'secondary_date_lag':
            return 'Faltan las últimas cobranzas';
        default:
            return message;
    }
}

function checksOf({ checks, period }: Dashboard): { tone: Tone; label: string }[] {
    const balance: { tone: Tone; label: string } = checks.balanced
        ? { tone: 'ok', label: 'Cuadra al centavo' }
        : { tone: 'alert', label: 'Las sumas no cuadran' };
    if (period?.status === 'closed') {
        return [
            { tone: 'ok', label: `Cerrado${period.closed_at ? ` el ${shortDate(period.closed_at)}` : ''}` },
            balance,
        ];
    }
    const list: { tone: Tone; label: string }[] = [];
    if (checks.unclassified_count > 0) {
        list.push({
            tone: 'alert',
            label: `${count(checks.unclassified_count, 'movimiento', 'movimientos')} sin rubro`,
        });
    }
    if (!checks.has_statements) list.push({ tone: 'warn', label: 'Falta calcular el período' });
    else if (checks.stale) list.push({ tone: 'warn', label: 'Hay cambios sin recalcular' });
    for (const warning of checks.warnings) {
        if (warning.code !== 'unclassified_items') {
            list.push({
                tone: warning.code === 'missing_secondary' ? 'neutral' : 'warn',
                label: warningLabel(warning),
            });
        }
    }
    if (checks.has_statements) list.push(balance);
    return list;
}

function actionOf({ checks, period }: Dashboard): string {
    if (period?.status === 'closed') return 'Ver liquidaciones';
    if (checks.unclassified_count > 0) return 'Asignar rubros';
    return checks.has_statements ? 'Revisar y cerrar' : 'Ir a calcular';
}

function CheckList({ dashboard }: { dashboard: Dashboard }) {
    return (
        <ul className="min-h-0 space-y-2 overflow-y-auto text-sm">
            {checksOf(dashboard).map((check) => (
                <li key={check.label} className="flex items-center gap-2.5">
                    <Gem tone={check.tone} />
                    {check.label}
                </li>
            ))}
        </ul>
    );
}

function PeriodLink({ dashboard, period, base }: TileProps) {
    return (
        <Link href={`${base}/periods/${period.id}`} className={buttonClass('accent')}>
            {actionOf(dashboard)}
        </Link>
    );
}

export function PeriodPicker({ dashboard, period, base }: Pick<TileProps, 'dashboard' | 'period' | 'base'>) {
    return (
        <nav aria-label="Período" className="ds-seg ds-nav max-w-full self-start overflow-x-auto">
            {dashboard.periods.map((item) => (
                <Link
                    key={item.id}
                    href={`${base}?period=${item.id}`}
                    only={['dashboard']}
                    preserveScroll
                    preserveState
                    aria-current={item.id === period.id ? 'page' : undefined}
                    title={item.label}
                    className="ds-seg__item shrink-0"
                >
                    <Gem tone={item.status === 'closed' ? 'ok' : 'accent'} />
                    {capital(monthOf(item.label)).slice(0, 3)}
                </Link>
            ))}
        </nav>
    );
}

function NotCalculated() {
    return <p className="my-auto py-10 text-center text-sm text-muted">Calculá el período para ver esto.</p>;
}

function changeOf({ totals }: Dashboard): string | null {
    if (totals.commission_change_bps === null || !totals.previous_label) return null;
    const before = monthOf(totals.previous_label);
    const sign = totals.commission_change_bps > 0 ? '+' : '';
    return `Comisión ${sign}${formatBps(Math.round(totals.commission_change_bps / 10) * 10)} vs ${totals.same_days ? `los mismos días de ${before}` : before}`;
}

function TotalTile(props: TileProps) {
    const { dashboard, hidden } = props;
    const { totals, pacing } = dashboard;
    return (
        <div className="flex min-h-0 flex-1 flex-col justify-between gap-6">
            <div>
                <p className="text-4xl font-medium tracking-tight xl:text-5xl">
                    <Amount cents={totals.net_payout_cents} hidden={hidden} />
                </p>
                <div className="mt-3 space-y-1 text-sm">
                    {pacing ? (
                        <p>
                            Va por el día {pacing.through_day}. A este ritmo la comisión cierra en{' '}
                            <Amount cents={pacing.projected_commission_cents} hidden={hidden} className="font-medium" />
                            .
                        </p>
                    ) : (
                        <p>{changeOf(dashboard)}</p>
                    )}
                    {totals.adjustments_cents !== 0 && (
                        <p>
                            Incluye <Amount cents={totals.adjustments_cents} hidden={hidden} /> en ajustes.
                        </p>
                    )}
                </div>
            </div>
            <PeriodPicker {...props} />
        </div>
    );
}

function TotalDetail({ dashboard, period, base, hidden }: TileProps) {
    const peak = Math.max(...dashboard.periods.map((item) => item.net_payout_cents), 1);
    const change = changeOf(dashboard);
    return (
        <>
            {change && <p className="text-sm">{change}</p>}
            <div className="grid flex-1 grid-cols-2 gap-3 sm:auto-cols-fr sm:grid-flow-col sm:grid-cols-none">
                {dashboard.periods.map((item) => (
                    <Link
                        key={item.id}
                        href={`${base}?period=${item.id}`}
                        only={['dashboard']}
                        preserveScroll
                        preserveState
                        aria-current={item.id === period.id ? 'page' : undefined}
                        className="ds-column flex min-h-60 min-w-0 flex-col gap-3 p-3"
                    >
                        <span className="flex min-h-0 flex-1 items-end">
                            <span
                                className={`block w-full rounded-2xl ${item.id === period.id ? 'bg-surface' : 'bg-white/45'}`}
                                style={{ height: `${Math.max((item.net_payout_cents / peak) * 100, 0)}%` }}
                            />
                        </span>
                        <span>
                            <span className="block text-sm">{capital(monthOf(item.label))}</span>
                            <Amount cents={item.net_payout_cents} hidden={hidden} className="font-medium xl:text-lg" />
                        </span>
                    </Link>
                ))}
            </div>
        </>
    );
}

function CloseTile(props: TileProps) {
    return (
        <div className="flex min-h-0 flex-1 flex-col justify-between gap-6">
            <CheckList dashboard={props.dashboard} />
            <div>
                <PeriodLink {...props} />
            </div>
        </div>
    );
}

function CloseDetail(props: TileProps) {
    const { dashboard, period, base, hidden } = props;
    const { totals } = dashboard;
    return (
        <div className="grid flex-1 content-start gap-10 md:grid-cols-2">
            <div>
                <h3 className="mb-4 font-medium">{capital(period.label)}</h3>
                <CheckList dashboard={dashboard} />
                <p className="mt-6 text-sm text-white/70">
                    {count(totals.transaction_count, 'movimiento', 'movimientos')} por{' '}
                    <Amount cents={totals.gross_cents} hidden={hidden} className="text-white" /> brutos
                </p>
                <div className="mt-6 flex flex-wrap gap-2">
                    <PeriodLink {...props} />
                    <Link href={`${base}/periods/${period.id}/total-company`} className={buttonClass('secondary')}>
                        Total compañía
                    </Link>
                </div>
            </div>
            <div>
                <h3 className="mb-4 font-medium">Actividad reciente</h3>
                <ul className="space-y-4 text-sm">
                    {dashboard.activity.map((item, at) => (
                        <li key={at} className="flex justify-between gap-4">
                            <Link
                                href={`${base}/periods/${item.period_id}`}
                                className="min-w-0 underline-offset-4 hover:underline"
                            >
                                <span className="block truncate">{item.title}</span>
                                <span className="block text-white/70">{item.detail}</span>
                            </Link>
                            <span className="shrink-0 text-right tabular-nums">
                                {shortDate(item.at)}
                                {item.amount_cents !== null && (
                                    <Amount cents={item.amount_cents} hidden={hidden} className="block text-white/70" />
                                )}
                            </span>
                        </li>
                    ))}
                </ul>
            </div>
        </div>
    );
}

function RepsTile({ dashboard: { reps }, hidden }: TileProps) {
    if (reps.length === 0) return <NotCalculated />;
    const shown = reps.slice(0, REPS_SHOWN);
    const peak = Math.max(shown[0].net_payout_cents, 1);
    return (
        <>
            <ul className={`flex flex-1 flex-col gap-4 ${shown.length > 4 ? 'justify-between' : ''}`}>
                {shown.map((rep) => (
                    <li key={rep.id}>
                        <RankBar
                            label={rep.name}
                            value={<Amount cents={rep.net_payout_cents} hidden={hidden} />}
                            share={rep.net_payout_cents / peak}
                        />
                    </li>
                ))}
            </ul>
            {reps.length > REPS_SHOWN && (
                <p className="text-sm text-muted">y {reps.length - REPS_SHOWN} más al ampliar</p>
            )}
        </>
    );
}

function RepsDetail({ dashboard: { reps, categories }, base, hidden }: TileProps) {
    if (reps.length === 0) return <NotCalculated />;
    return (
        <div className="overflow-x-auto">
            <table className="w-full text-sm whitespace-nowrap">
                <thead className="text-muted">
                    <tr>
                        <th className="py-3 pr-4 text-left font-medium">Vendedor</th>
                        {categories.map((category) => (
                            <th key={category.name} className="px-3 py-3 text-right font-medium">
                                {category.name}
                            </th>
                        ))}
                        <th className="py-3 pl-3 text-right font-medium">A cobrar</th>
                    </tr>
                </thead>
                <tbody>
                    {reps.map((rep) => (
                        <tr key={rep.id} className="border-t border-line">
                            <td className="py-4 pr-4 font-medium">
                                <Link
                                    href={`${base}/reps/${rep.id}/edit`}
                                    className="underline-offset-4 hover:underline"
                                >
                                    {rep.name}
                                </Link>
                            </td>
                            {categories.map((category) => (
                                <td key={category.name} className="px-3 py-4 text-right">
                                    <Amount cents={rep.category_cents[category.name] ?? 0} hidden={hidden} />
                                </td>
                            ))}
                            <td className="py-4 pl-3 text-right font-medium">
                                <Amount cents={rep.net_payout_cents} hidden={hidden} />
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

function PaceTile({ dashboard, period, hidden }: TileProps) {
    const days = dashboard.daily.current;
    if (!dashboard.checks.has_statements) return <NotCalculated />;
    return (
        <DayBars
            key={period.id}
            values={days.map((day) => day.commission_cents)}
            lastDay={lastDayOf(dashboard)}
            label={`Comisión por día de ${period.label}`}
            tooltip={(day) => (
                <>
                    Día {day + 1}: <Amount cents={days[day].commission_cents} hidden={hidden} className="font-medium" />
                    , {count(days[day].sale_count, 'venta', 'ventas')}
                </>
            )}
            describe={(day) =>
                `Día ${day + 1}: ${hidden ? 'monto oculto' : formatCents(days[day].commission_cents)}, ${count(days[day].sale_count, 'venta', 'ventas')}`
            }
            className="min-h-44 flex-1"
        />
    );
}

function PaceDetail({ dashboard, period, hidden }: TileProps) {
    const { daily, totals, pacing } = dashboard;
    if (!dashboard.checks.has_statements) return <NotCalculated />;
    return (
        <>
            <PaceLine
                current={daily.current.map((day) => day.commission_cents)}
                previous={daily.previous.map((day) => day.commission_cents)}
                lastDay={lastDayOf(dashboard)}
                projected={pacing?.projected_commission_cents ?? null}
                label={`Comisión acumulada de ${period.label}`}
            />
            <p className="flex flex-wrap gap-x-6 gap-y-1 text-sm text-muted">
                <span>
                    Negro, {monthOf(period.label)}:{' '}
                    <Amount cents={totals.commission_cents} hidden={hidden} className="text-fg" />
                </span>
                {totals.previous_label && totals.previous_commission_cents !== null && (
                    <span>
                        Gris, {monthOf(totals.previous_label)}:{' '}
                        <Amount cents={totals.previous_commission_cents} hidden={hidden} className="text-fg" />
                    </span>
                )}
                {pacing && (
                    <span>
                        Punteado, a este ritmo:{' '}
                        <Amount cents={pacing.projected_commission_cents} hidden={hidden} className="text-fg" />
                    </span>
                )}
            </p>
        </>
    );
}

function CategoriesTile({ dashboard: { categories } }: TileProps) {
    return categories.length === 0 ? <NotCalculated /> : <ShareStack shares={categories} className="min-h-48" />;
}

function CategoriesDetail({ dashboard: { categories }, hidden }: TileProps) {
    if (categories.length === 0) return <NotCalculated />;
    return (
        <div className="grid flex-1 content-start gap-8 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
            {categories.map((category) => (
                <div key={category.name} className="min-w-0">
                    <h3 className="font-medium">{category.name}</h3>
                    <Amount cents={category.commission_cents} hidden={hidden} className="text-lg font-medium" />
                    <p className="text-sm text-muted">{count(category.sale_count, 'venta', 'ventas')}</p>
                    <ul className="mt-4 space-y-3 border-t border-line pt-4 text-sm">
                        {category.top_sales.map((sale) => (
                            <li key={sale.line_id}>
                                <span className="block truncate">{sale.client || 'Sin cliente'}</span>
                                <span className="text-muted">
                                    <Amount cents={sale.commission_cents} hidden={hidden} />, al{' '}
                                    {formatBps(sale.rate_bps)}
                                </span>
                            </li>
                        ))}
                    </ul>
                    {category.sale_count > category.top_sales.length && (
                        <p className="mt-3 text-sm text-muted">Las {category.top_sales.length} de mayor comisión</p>
                    )}
                </div>
            ))}
        </div>
    );
}

export const SUMMARIES: Record<TileId, (props: TileProps) => ReactNode> = {
    total: TotalTile,
    cierre: CloseTile,
    vendedores: RepsTile,
    ritmo: PaceTile,
    rubros: CategoriesTile,
};

export const DETAILS: Record<TileId, (props: TileProps) => ReactNode> = {
    total: TotalDetail,
    cierre: CloseDetail,
    vendedores: RepsDetail,
    ritmo: PaceDetail,
    rubros: CategoriesDetail,
};
