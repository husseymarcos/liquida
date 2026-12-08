import { Link } from '@inertiajs/react';

import { EmptyState, ghostButtonClass, primaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { WorkspaceProp } from '../../types/domain';
import { formatCents } from '../../types/imports';
import { PERIOD_STATUS_LABELS } from '../../types/periods';
import type { CompanySection, PeriodProp } from '../../types/periods';

interface Props {
    workspace: WorkspaceProp;
    period: PeriodProp;
    sections: CompanySection[];
    canWrite: boolean;
}

export default function TotalCompany({ workspace, period, sections }: Props) {
    const base = `/workspaces/${workspace.id}/periods/${period.id}`;

    return (
        <AppLayout
            workspace={workspace}
            title="Total de la empresa"
            actions={
                <a href={`${base}/total-company.pdf`} className={primaryButtonClass}>
                    Descargar PDF
                </a>
            }
        >
            <Link
                href={`/workspaces/${workspace.id}/periods/${period.id}`}
                className="text-sm font-medium text-brand-deep hover:underline"
            >
                ← Período {period.year_month} ({PERIOD_STATUS_LABELS[period.status]})
            </Link>

            <p className="max-w-3xl text-sm text-gray-600">
                Resumen por vendedor según el tratamiento de IVA de su plan. Cada grupo muestra su propio subtotal: los
                montos con IVA incluido y los montos netos de IVA nunca se suman en un mismo total, para que el número
                que pagás sea siempre comparable.
            </p>

            {sections.length === 0 ? (
                <EmptyState title="Todavía no hay liquidaciones en este período">
                    Calculá el período para ver el total por vendedor, separado por tratamiento de IVA.
                </EmptyState>
            ) : (
                sections.map((section) => (
                    <section
                        key={section.iva_mode}
                        className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm"
                    >
                        <div className="flex flex-wrap items-baseline justify-between gap-2">
                            <h2 className="text-base font-semibold text-ink">{section.label}</h2>
                            <p className="text-xs text-gray-400">{section.rep_count} vendedor(es)</p>
                        </div>
                        <p className="mt-1 text-sm text-gray-500">{section.note}</p>
                        <div className="mt-4 overflow-x-auto">
                            <table className="w-full min-w-[640px] text-left text-sm">
                                <thead>
                                    <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
                                        <th className="py-2 pr-3 font-medium">Vendedor</th>
                                        <th className="py-2 pr-3 text-right font-medium">Volumen bruto</th>
                                        <th className="py-2 pr-3 text-right font-medium">Comisión</th>
                                        <th className="py-2 pr-3 text-right font-medium">Ajustes</th>
                                        <th className="py-2 pr-3 text-right font-medium">A pagar</th>
                                        <th className="py-2 font-medium">Archivos</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {section.rows.map((row) => (
                                        <tr key={row.statement_id} className="border-b border-gray-50">
                                            <td className="py-2 pr-3 font-medium text-ink">
                                                {row.rep_name}{' '}
                                                <span className="font-mono text-xs text-gray-500">
                                                    ({row.rep_code})
                                                </span>
                                            </td>
                                            <td className="py-2 pr-3 text-right font-mono">
                                                {formatCents(row.gross_volume_cents)}
                                            </td>
                                            <td className="py-2 pr-3 text-right font-mono">
                                                {formatCents(row.commission_cents)}
                                            </td>
                                            <td className="py-2 pr-3 text-right font-mono">
                                                {formatCents(row.adjustments_cents)}
                                            </td>
                                            <td className="py-2 pr-3 text-right font-mono font-semibold">
                                                {formatCents(row.net_payout_cents)}
                                            </td>
                                            <td className="py-2 whitespace-nowrap">
                                                <a
                                                    href={`${base}/statements/${row.statement_id}/audit.csv`}
                                                    className={ghostButtonClass}
                                                >
                                                    CSV
                                                </a>
                                                <a
                                                    href={`${base}/statements/${row.statement_id}/statement.pdf`}
                                                    className={ghostButtonClass}
                                                >
                                                    PDF
                                                </a>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                                <tfoot>
                                    <tr className="bg-brand-tint/60 font-semibold text-ink">
                                        <td className="py-2 pr-3">Subtotal {section.label}</td>
                                        <td className="py-2 pr-3 text-right font-mono">
                                            {formatCents(section.gross_volume_cents)}
                                        </td>
                                        <td className="py-2 pr-3 text-right font-mono">
                                            {formatCents(section.commission_cents)}
                                        </td>
                                        <td className="py-2 pr-3 text-right font-mono">
                                            {formatCents(section.adjustments_cents)}
                                        </td>
                                        <td className="py-2 pr-3 text-right font-mono">
                                            {formatCents(section.net_payout_cents)}
                                        </td>
                                        <td className="py-2" />
                                    </tr>
                                </tfoot>
                            </table>
                        </div>
                    </section>
                ))
            )}
        </AppLayout>
    );
}
