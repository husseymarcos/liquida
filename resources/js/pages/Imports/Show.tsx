import { Link } from '@inertiajs/react';

import { ImportStatusPill } from '../../components/importsUi';
import AppLayout from '../../layouts/AppLayout';
import { formatCents, sourceKindLabel } from '../../types/imports';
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
            <Link
                href={`/workspaces/${workspace.id}/imports`}
                className="text-sm font-medium text-[#0B7DB8] hover:underline"
            >
                ← Importaciones
            </Link>
            <p className="text-sm text-gray-500">
                {sourceKindLabel(imp.source_kind)}
                {templateName ? ` · Plantilla: ${templateName}` : ''}
            </p>

            {imp.error_message ? (
                <div className="mt-4 rounded-2xl bg-[#FDECEA] px-4 py-3 text-sm text-[#B3261E]">
                    <strong>La importación falló.</strong> {imp.error_message} Corregí el archivo y volvé a importarlo
                    con la misma plantilla.
                </div>
            ) : null}

            <div className="mt-6 grid gap-4 sm:grid-cols-3">
                <div className="rounded-3xl bg-white p-5 shadow-sm">
                    <p className="text-xs uppercase tracking-wide text-gray-400">Filas</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums text-[#0B3B4D]">{imp.row_count}</p>
                    <p className="text-sm text-gray-500">transacciones creadas</p>
                </div>
                <div className="rounded-3xl bg-white p-5 shadow-sm">
                    <p className="text-xs uppercase tracking-wide text-gray-400">Desde</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums text-[#0B3B4D]">{imp.min_date ?? '—'}</p>
                    <p className="text-sm text-gray-500">primera fecha del archivo</p>
                </div>
                <div className="rounded-3xl bg-[#0B7DB8] p-5 text-white shadow-sm">
                    <p className="text-xs uppercase tracking-wide text-white/70">Hasta</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums">{imp.max_date ?? '—'}</p>
                    <p className="text-sm text-white/80">última fecha del archivo</p>
                </div>
            </div>

            <section className="mt-6 overflow-x-auto rounded-3xl bg-white shadow-sm">
                <div className="flex items-center justify-between px-5 pt-4">
                    <h2 className="font-semibold text-[#0B3B4D]">Transacciones importadas</h2>
                    {totalImported > transactions.length ? (
                        <span className="text-sm text-gray-500">
                            Mostrando {transactions.length} de {totalImported}
                        </span>
                    ) : null}
                </div>
                {transactions.length === 0 ? (
                    <p className="px-5 py-6 text-sm text-gray-500">
                        {imp.status === 'failed'
                            ? 'No se creó ninguna transacción: la importación se detuvo en las filas con errores.'
                            : 'Todavía no hay transacciones para mostrar.'}
                    </p>
                ) : (
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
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
                                <tr key={txn.id} className="border-b border-gray-50 last:border-0 hover:bg-[#F4FBFD]">
                                    <td className="px-5 py-3 whitespace-nowrap tabular-nums text-gray-600">
                                        {txn.occurred_on}
                                    </td>
                                    <td className="px-5 py-3 font-medium text-[#0B3B4D]">{txn.client_name}</td>
                                    <td className="px-5 py-3 text-gray-600">{txn.raw_category ?? '—'}</td>
                                    <td className="px-5 py-3 text-gray-600">{txn.payment_method ?? '—'}</td>
                                    <td className="px-5 py-3 text-gray-500">{txn.external_ref ?? '—'}</td>
                                    <td className="px-5 py-3 text-right font-medium tabular-nums text-[#0B3B4D]">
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
