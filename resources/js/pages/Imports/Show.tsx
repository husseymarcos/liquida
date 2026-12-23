import { Link } from '@inertiajs/react';

import { ImportStatusPill } from '../../components/importsUi';
import AppLayout from '../../layouts/AppLayout';
import { formatCents } from '../../lib/format';
import { sourceKindLabel } from '../../types/imports';
import type { ImportRecord, TransactionRecord, WorkspaceSummary } from '../../types/imports';

interface Props {
    workspace: WorkspaceSummary;
    import: ImportRecord;
    templateName: string;
    transactions: TransactionRecord[];
    totalImported: number;
}

export default function Show({ workspace, import: imp, templateName, transactions, totalImported }: Props) {
    return (
        <AppLayout
            workspace={workspace}
            title={imp.original_filename}
            actions={<ImportStatusPill status={imp.status} />}
        >
            <Link href={`/workspaces/${workspace.id}/imports`} className="text-sm font-medium text-fg hover:underline">
                ← Importaciones
            </Link>
            <p className="text-sm text-muted">
                {sourceKindLabel(imp.source_kind)}
                {templateName ? ` · Plantilla: ${templateName}` : ''}
            </p>

            {imp.error_message ? (
                <div className="mt-4 rounded-2xl bg-red-50 px-4 py-3 text-sm text-red-700">
                    <strong>La importación falló.</strong> {imp.error_message} Corregí el archivo y volvé a importarlo
                    con la misma plantilla.
                </div>
            ) : null}

            {imp.out_of_month_count > 0 ? (
                <p className="mt-4 rounded-xl bg-warn-bg px-4 py-3 text-sm font-medium text-warn">
                    Dejamos afuera {imp.out_of_month_count}{' '}
                    {imp.out_of_month_count === 1 ? 'movimiento' : 'movimientos'} de otro mes. Si corresponde pagarlos
                    en este período, cargalos como ajuste.
                </p>
            ) : null}

            <div className="mt-6 grid gap-4 sm:grid-cols-3">
                <div className="ds-card p-5">
                    <p className="text-xs uppercase tracking-wide text-subtle">Filas</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums text-fg">{imp.row_count}</p>
                    <p className="text-sm text-muted">transacciones creadas</p>
                </div>
                <div className="ds-card p-5">
                    <p className="text-xs uppercase tracking-wide text-subtle">Desde</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums text-fg">{imp.min_date ?? '—'}</p>
                    <p className="text-sm text-muted">primera fecha del archivo</p>
                </div>
                <div className="ds-panel-dark p-5">
                    <p className="text-xs uppercase tracking-wide text-white/70">Hasta</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums">{imp.max_date ?? '—'}</p>
                    <p className="text-sm text-white/80">última fecha del archivo</p>
                </div>
            </div>

            <section className="mt-6 overflow-x-auto ds-card">
                <div className="flex items-center justify-between px-5 pt-4">
                    <h2 className="font-semibold text-fg">Transacciones importadas</h2>
                    {totalImported > transactions.length ? (
                        <span className="text-sm text-muted">
                            Mostrando {transactions.length} de {totalImported}
                        </span>
                    ) : null}
                </div>
                {transactions.length === 0 ? (
                    <p className="px-5 py-6 text-sm text-muted">
                        {imp.status === 'failed'
                            ? 'No se creó ninguna transacción: la importación se detuvo en las filas con errores.'
                            : 'Todavía no hay transacciones para mostrar.'}
                    </p>
                ) : (
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr className="border-b border-line text-xs uppercase tracking-wide text-subtle">
                                <th className="px-5 py-3 font-medium">Fecha</th>
                                <th className="px-5 py-3 font-medium">Cliente</th>
                                <th className="px-5 py-3 font-medium">Categoría</th>
                                <th className="px-5 py-3 font-medium">Método</th>
                                <th className="px-5 py-3 font-medium">Referencia</th>
                                <th className="px-5 py-3 text-right font-medium">Monto</th>
                            </tr>
                        </thead>
                        <tbody>
                            {transactions.map((txn) => (
                                <tr key={txn.id} className="border-b border-base last:border-0 hover:bg-base/60">
                                    <td className="px-5 py-3 whitespace-nowrap tabular-nums text-muted">
                                        {txn.occurred_on}
                                    </td>
                                    <td className="px-5 py-3 font-medium text-fg">{txn.client_name}</td>
                                    <td className="px-5 py-3 text-muted">{txn.raw_category ?? '—'}</td>
                                    <td className="px-5 py-3 text-muted">{txn.payment_method ?? '—'}</td>
                                    <td className="px-5 py-3 text-muted">{txn.external_ref ?? '—'}</td>
                                    <td className="px-5 py-3 text-right font-medium tabular-nums text-fg">
                                        {formatCents(txn.gross_cents)}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </section>
        </AppLayout>
    );
}
