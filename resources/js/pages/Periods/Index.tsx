import { Link, router } from '@inertiajs/react';

import { EmptyState, StatusPill, dangerButtonClass, ghostButtonClass, primaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { formatCents } from '../../types/imports';
import { PERIOD_STATUS_LABELS } from '../../types/periods';
import type { PeriodRow } from '../../types/periods';
import type { WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    periods: PeriodRow[];
    canWrite: boolean;
}

export default function Index({ workspace, periods, canWrite }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/periods`;

    function destroy(row: PeriodRow) {
        if (window.confirm(`¿Eliminar el período ${row.period.year_month}?`)) {
            router.delete(`${baseUrl}/${row.period.id}`);
        }
    }

    return (
        <AppLayout
            workspace={workspace}
            title="Períodos"
            actions={
                canWrite ? (
                    <Link href={`${baseUrl}/create`} className={primaryButtonClass}>
                        Nuevo período
                    </Link>
                ) : undefined
            }
        >
            {periods.length === 0 ? (
                <EmptyState title="Todavía no hay períodos.">
                    {canWrite && (
                        <Link href={`${baseUrl}/create`} className={primaryButtonClass}>
                            Crear el primero
                        </Link>
                    )}
                </EmptyState>
            ) : (
                <div className="overflow-x-auto rounded-2xl border border-gray-200 bg-white shadow-sm">
                    <table className="w-full min-w-[720px] text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-200 bg-brand-tint/60 text-xs tracking-wide text-gray-600 uppercase">
                                <th className="px-4 py-3 font-semibold">Mes</th>
                                <th className="px-4 py-3 font-semibold">Estado</th>
                                <th className="px-4 py-3 text-right font-semibold">Importaciones</th>
                                <th className="px-4 py-3 text-right font-semibold">Movimientos</th>
                                <th className="px-4 py-3 text-right font-semibold">A pagar</th>
                                <th className="px-4 py-3 text-right font-semibold">Acciones</th>
                            </tr>
                        </thead>
                        <tbody>
                            {periods.map((row) => (
                                <tr key={row.period.id} className="border-b border-gray-100 last:border-0">
                                    <td className="px-4 py-3">
                                        <Link
                                            href={`${baseUrl}/${row.period.id}`}
                                            className="font-mono font-medium text-brand-deep underline-offset-2 hover:underline"
                                        >
                                            {row.period.year_month}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-3">
                                        <StatusPill
                                            tone={
                                                row.period.status === 'closed'
                                                    ? 'ok'
                                                    : row.period.status === 'review'
                                                      ? 'warn'
                                                      : 'neutral'
                                            }
                                        >
                                            {PERIOD_STATUS_LABELS[row.period.status]}
                                        </StatusPill>
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums text-gray-600">
                                        {row.import_count}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums text-gray-600">
                                        {row.transaction_count}
                                    </td>
                                    <td className="px-4 py-3 text-right font-mono text-ink">
                                        {formatCents(row.net_payout_cents)}
                                    </td>
                                    <td className="px-4 py-3">
                                        <div className="flex items-center justify-end gap-1">
                                            <Link href={`${baseUrl}/${row.period.id}`} className={ghostButtonClass}>
                                                Abrir
                                            </Link>
                                            {canWrite && row.period.status !== 'closed' && (
                                                <button
                                                    type="button"
                                                    onClick={() => destroy(row)}
                                                    className={dangerButtonClass}
                                                >
                                                    Eliminar
                                                </button>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
