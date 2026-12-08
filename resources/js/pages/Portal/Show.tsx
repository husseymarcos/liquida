import { Head } from '@inertiajs/react';

import dolphinWave from '../../../images/dolphin-wave.webp';
import liquidaIcon from '../../../images/liquida-icon.webp';
import { EmptyState, StatusPill, secondaryButtonClass } from '../../components/ui';
import type { IvaMode } from '../../types/domain';
import { formatCents } from '../../types/imports';

interface PortalGroup {
    category: string;
    payment_method: string;
    line_count: number;
    gross_cents: number;
    base_cents: number;
    commission_cents: number;
}

interface PortalAdjustment {
    amount_cents: number;
    reason: string;
}

interface PortalStatementProp {
    statement_id: number;
    year_month: string;
    period_label: string;
    period_status: string;
    gross_volume_cents: number;
    commission_cents: number;
    adjustments_cents: number;
    net_payout_cents: number;
    iva_mode: IvaMode;
    iva_label: string;
    groups: PortalGroup[];
    adjustments: PortalAdjustment[];
    has_pdf: boolean;
    audit_url: string;
    pdf_url: string;
}

interface PortalPacingProp {
    current_year_month: string;
    previous_year_month: string | null;
    through_day: number;
    days_in_month: number;
    current_gross_cents: number;
    previous_gross_cents: number;
    current_commission_cents: number;
    previous_commission_cents: number;
    projected_gross_cents: number;
    projected_commission_cents: number;
    gross_change_bps: number | null;
    commission_change_bps: number | null;
}

interface PortalHistoryProp {
    statement_id: number;
    year_month: string;
    period_label: string;
    net_payout_cents: number;
    audit_url: string;
    pdf_url: string;
}

interface Props {
    workspace_name: string;
    rep_name: string;
    rep_code: string;
    latest_closed: PortalStatementProp | null;
    in_progress: PortalStatementProp | null;
    pacing: PortalPacingProp | null;
    history: PortalHistoryProp[];
}

const MONTHS_ES = [
    '',
    'enero',
    'febrero',
    'marzo',
    'abril',
    'mayo',
    'junio',
    'julio',
    'agosto',
    'septiembre',
    'octubre',
    'noviembre',
    'diciembre',
];

function monthLabel(yearMonth: string): string {
    const [year, month] = yearMonth.split('-');
    const name = MONTHS_ES[Number(month)];
    return name ? `${name} de ${year}` : yearMonth;
}

/** Formats a change in basis points as a signed percent. Display only. */
function formatChangeBps(bps: number | null): string {
    if (bps === null) {
        return '—';
    }
    const value = `${(bps / 100).toLocaleString('es-AR')}%`;
    return bps > 0 ? `+${value}` : value;
}

function firstName(fullName: string): string {
    return fullName.trim().split(/\s+/)[0] ?? fullName;
}

export default function Show({
    workspace_name: workspaceName,
    rep_name: repName,
    latest_closed: latestClosed,
    in_progress: inProgress,
    pacing,
    history,
}: Props) {
    return (
        <>
            <Head title="Tu liquidación · liquida." />
            <div className="min-h-screen bg-gray-50">
                <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 px-4 py-6 sm:px-6">
                    <header className="flex items-center justify-between gap-3">
                        <div className="flex items-center gap-2.5">
                            <img
                                src={liquidaIcon}
                                alt=""
                                aria-hidden="true"
                                className="h-8 w-8 shrink-0 drop-shadow-sm"
                            />
                            <p className="text-2xl font-extrabold tracking-tight text-ink">
                                liquida<span className="text-brand-deep">.</span>
                            </p>
                        </div>
                        <p className="truncate text-sm font-medium text-gray-600" title={workspaceName}>
                            {workspaceName}
                        </p>
                    </header>

                    <div className="flex items-center gap-4">
                        <img
                            src={dolphinWave}
                            alt=""
                            aria-hidden="true"
                            className="h-16 w-16 shrink-0 object-contain"
                        />
                        <div>
                            <h1 className="text-2xl font-bold tracking-tight text-ink">¡Hola, {firstName(repName)}!</h1>
                            <p className="mt-1 text-sm text-gray-600">
                                Acá está tu liquidación, verificada al centavo. Cada número sale de tus movimientos:
                                abrilo en el detalle de auditoría y comprobalo línea por línea.
                            </p>
                        </div>
                    </div>

                    {latestClosed ? <StatementCard statement={latestClosed} /> : null}
                    {inProgress ? <StatementCard statement={inProgress} /> : null}
                    {!latestClosed && !inProgress ? (
                        <EmptyState title="Todavía no hay liquidaciones para mostrar." />
                    ) : null}

                    {inProgress && pacing ? <PacingCard pacing={pacing} /> : null}

                    {history.length > 0 ? <HistoryCard history={history} /> : null}

                    <p className="text-center text-xs text-gray-400">
                        Este enlace es personal e intransferible. Si lo compartís, cualquiera que lo tenga puede ver tu
                        liquidación.
                    </p>
                </div>
            </div>
        </>
    );
}

function DownloadButtons({ statement }: { statement: PortalStatementProp }) {
    return (
        <div className="flex flex-wrap items-center gap-2">
            <a href={statement.pdf_url} className={secondaryButtonClass}>
                {statement.has_pdf ? 'Descargar PDF' : 'Ver PDF'}
            </a>
            <a href={statement.audit_url} className={secondaryButtonClass}>
                Auditoría CSV
            </a>
        </div>
    );
}

function StatementCard({ statement }: { statement: PortalStatementProp }) {
    const closed = statement.period_status === 'closed';
    return (
        <section className="overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm">
            <div className="bg-gradient-to-br from-brand-mid to-brand-deep px-6 py-6 text-white">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <p className="text-sm font-medium text-white/85">
                        {closed ? 'Tu liquidación de' : 'A pagar hasta ahora ·'} {statement.period_label}
                    </p>
                    <StatusPill tone={closed ? 'ok' : 'warn'}>
                        {closed ? 'Cerrada · verificada al centavo' : 'En curso'}
                    </StatusPill>
                </div>
                <p className="mt-3 text-4xl font-bold tracking-tight tabular-nums sm:text-5xl">
                    {formatCents(statement.net_payout_cents)}
                </p>
                <p className="mt-1 text-sm text-white/85">
                    {closed
                        ? 'Esto es lo que tenés para cobrar por este período.'
                        : 'Provisorio: el monto final se confirma cuando cierre el período.'}
                </p>
                <dl className="mt-5 grid grid-cols-3 gap-3 text-sm">
                    <div>
                        <dt className="text-xs tracking-wide text-white/75 uppercase">Ventas</dt>
                        <dd className="mt-0.5 font-semibold tabular-nums">
                            {formatCents(statement.gross_volume_cents)}
                        </dd>
                    </div>
                    <div>
                        <dt className="text-xs tracking-wide text-white/75 uppercase">Comisión</dt>
                        <dd className="mt-0.5 font-semibold tabular-nums">{formatCents(statement.commission_cents)}</dd>
                    </div>
                    <div>
                        <dt className="text-xs tracking-wide text-white/75 uppercase">Ajustes</dt>
                        <dd className="mt-0.5 font-semibold tabular-nums">
                            {formatCents(statement.adjustments_cents)}
                        </dd>
                    </div>
                </dl>
                <div className="mt-5">
                    <DownloadButtons statement={statement} />
                </div>
            </div>

            {statement.groups.length > 0 ? (
                <div className="overflow-x-auto px-6 py-5">
                    <h2 className="text-sm font-semibold text-ink">De dónde sale</h2>
                    <p className="mt-0.5 text-xs text-gray-500">
                        Subtotales por categoría y método de pago · {statement.iva_label}
                    </p>
                    <table className="mt-3 w-full min-w-[560px] text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-100 text-xs tracking-wide text-gray-400 uppercase">
                                <th className="py-2 pr-3 font-medium">Categoría</th>
                                <th className="py-2 pr-3 font-medium">Método de pago</th>
                                <th className="py-2 pr-3 text-right font-medium">Movimientos</th>
                                <th className="py-2 pr-3 text-right font-medium">Ventas</th>
                                <th className="py-2 text-right font-medium">Comisión</th>
                            </tr>
                        </thead>
                        <tbody>
                            {statement.groups.map((group) => (
                                <tr
                                    key={`${group.category}-${group.payment_method}`}
                                    className="border-b border-gray-50 last:border-0"
                                >
                                    <td className="py-2 pr-3 font-medium text-ink">{group.category}</td>
                                    <td className="py-2 pr-3 text-gray-600">{group.payment_method || '—'}</td>
                                    <td className="py-2 pr-3 text-right tabular-nums text-gray-600">
                                        {group.line_count}
                                    </td>
                                    <td className="py-2 pr-3 text-right tabular-nums text-gray-600">
                                        {formatCents(group.gross_cents)}
                                    </td>
                                    <td className="py-2 text-right font-medium tabular-nums text-ink">
                                        {formatCents(group.commission_cents)}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            ) : null}

            {statement.adjustments.length > 0 ? (
                <div className="border-t border-gray-100 px-6 py-5">
                    <h2 className="text-sm font-semibold text-ink">Ajustes</h2>
                    <ul className="mt-3 flex flex-col gap-2">
                        {statement.adjustments.map((adjustment) => (
                            <li
                                key={`${adjustment.reason}-${adjustment.amount_cents}`}
                                className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-gray-50 px-3 py-2 text-sm"
                            >
                                <span className="text-gray-700">{adjustment.reason}</span>
                                <span className="font-medium tabular-nums text-ink">
                                    {formatCents(adjustment.amount_cents)}
                                </span>
                            </li>
                        ))}
                    </ul>
                </div>
            ) : null}
        </section>
    );
}

function PacingCard({ pacing }: { pacing: PortalPacingProp }) {
    const previousLabel = pacing.previous_year_month ? monthLabel(pacing.previous_year_month) : null;
    return (
        <section className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 className="text-base font-semibold text-ink">Ritmo del mes</h2>
                <StatusPill tone="neutral">
                    hasta el día {pacing.through_day} de {pacing.days_in_month}
                </StatusPill>
            </div>
            <p className="mt-2 text-sm text-gray-600">
                Comparado contra los primeros {pacing.through_day} días de {previousLabel ?? 'tu período anterior'}: la
                comparación es día contra día, sin mezclar meses completos. La proyección estima el cierre si el ritmo
                sigue igual.
            </p>

            <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-[560px] text-left text-sm">
                    <thead>
                        <tr className="border-b border-gray-100 text-xs tracking-wide text-gray-400 uppercase">
                            <th className="py-2 pr-3 font-medium" />
                            <th className="py-2 pr-3 text-right font-medium">Este mes</th>
                            <th className="py-2 pr-3 text-right font-medium">Mes anterior</th>
                            <th className="py-2 pr-3 text-right font-medium">Cambio</th>
                            <th className="py-2 text-right font-medium">Proyección de cierre</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr className="border-b border-gray-50">
                            <td className="py-2 pr-3 font-medium text-ink">Ventas</td>
                            <td className="py-2 pr-3 text-right tabular-nums">
                                {formatCents(pacing.current_gross_cents)}
                            </td>
                            <td className="py-2 pr-3 text-right tabular-nums text-gray-600">
                                {formatCents(pacing.previous_gross_cents)}
                            </td>
                            <td className="py-2 pr-3 text-right font-medium tabular-nums text-ink">
                                {formatChangeBps(pacing.gross_change_bps)}
                            </td>
                            <td className="py-2 text-right font-medium tabular-nums text-ink">
                                {formatCents(pacing.projected_gross_cents)}
                            </td>
                        </tr>
                        <tr>
                            <td className="py-2 pr-3 font-medium text-ink">Comisión</td>
                            <td className="py-2 pr-3 text-right tabular-nums">
                                {formatCents(pacing.current_commission_cents)}
                            </td>
                            <td className="py-2 pr-3 text-right tabular-nums text-gray-600">
                                {formatCents(pacing.previous_commission_cents)}
                            </td>
                            <td className="py-2 pr-3 text-right font-medium tabular-nums text-ink">
                                {formatChangeBps(pacing.commission_change_bps)}
                            </td>
                            <td className="py-2 text-right font-medium tabular-nums text-ink">
                                {formatCents(pacing.projected_commission_cents)}
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
            <p className="mt-3 text-xs text-gray-500">
                Proyección de cierre: comisión del mes × {pacing.days_in_month} ÷ {pacing.through_day}. Es una
                estimación al ritmo actual, no un monto confirmado.
            </p>
        </section>
    );
}

function HistoryCard({ history }: { history: PortalHistoryProp[] }) {
    return (
        <section className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm">
            <h2 className="text-base font-semibold text-ink">Liquidaciones anteriores</h2>
            <ul className="mt-3 flex flex-col divide-y divide-gray-100">
                {history.map((item) => (
                    <li key={item.statement_id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                        <div>
                            <p className="text-sm font-medium capitalize text-ink">{item.period_label}</p>
                            <p className="text-sm tabular-nums text-gray-600">{formatCents(item.net_payout_cents)}</p>
                        </div>
                        <div className="flex gap-2">
                            <a href={item.pdf_url} className={secondaryButtonClass}>
                                PDF
                            </a>
                            <a href={item.audit_url} className={secondaryButtonClass}>
                                CSV
                            </a>
                        </div>
                    </li>
                ))}
            </ul>
        </section>
    );
}
