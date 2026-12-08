import { Link } from '@inertiajs/react';

import dolphinWave from '../../../images/dolphin-wave.webp';
import { ImportStatusPill } from '../../components/importsUi';
import AppLayout from '../../layouts/AppLayout';
import { sourceKindLabel } from '../../types/imports';
import type { ImportRecord, WorkspaceSummary } from '../../types/imports';

interface Props {
    workspace: WorkspaceSummary;
    imports: ImportRecord[];
}

export default function Index({ workspace, imports }: Props) {
    return (
        <AppLayout workspace={workspace} title="Importaciones">
            <p className="text-sm text-gray-500">Cada archivo procesado, sus filas y el rango de fechas que cubre.</p>

            {imports.length === 0 ? (
                <div className="mt-8 rounded-3xl bg-white p-10 text-center shadow-sm">
                    <img src={dolphinWave} alt="" aria-hidden="true" className="mx-auto h-24 w-24 object-contain" />
                    <h2 className="mt-3 text-lg font-semibold text-[#0B3B4D]">Todavía no hay importaciones</h2>
                    <p className="mx-auto mt-1 max-w-md text-sm text-gray-500">
                        Creá una plantilla desde tus archivos y el próximo mes importás en un clic.
                    </p>
                    <Link
                        href={`/workspaces/${workspace.id}/import-templates/create`}
                        className="mt-4 inline-block rounded-full bg-[#0B7DB8] px-4 py-2 text-sm font-semibold text-white hover:bg-[#0E8FC9]"
                    >
                        Crear plantilla
                    </Link>
                </div>
            ) : (
                <div className="mt-6 overflow-x-auto rounded-3xl bg-white shadow-sm">
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
                                <th className="px-5 py-3 font-medium">Archivo</th>
                                <th className="px-5 py-3 font-medium">Tipo</th>
                                <th className="px-5 py-3 font-medium">Estado</th>
                                <th className="px-5 py-3 font-medium">Filas</th>
                                <th className="px-5 py-3 font-medium">Fechas</th>
                            </tr>
                        </thead>
                        <tbody>
                            {imports.map((imp) => (
                                <tr key={imp.id} className="border-b border-gray-50 last:border-0 hover:bg-[#F4FBFD]">
                                    <td className="px-5 py-3">
                                        <Link
                                            href={`/workspaces/${workspace.id}/imports/${imp.id}`}
                                            className="font-medium text-[#0B7DB8] hover:underline"
                                        >
                                            {imp.original_filename}
                                        </Link>
                                        {imp.error_message ? (
                                            <p className="mt-0.5 max-w-md truncate text-xs text-[#B3261E]">
                                                {imp.error_message}
                                            </p>
                                        ) : null}
                                    </td>
                                    <td className="px-5 py-3 text-gray-600">{sourceKindLabel(imp.source_kind)}</td>
                                    <td className="px-5 py-3">
                                        <ImportStatusPill status={imp.status} />
                                    </td>
                                    <td className="px-5 py-3 tabular-nums text-gray-600">{imp.row_count}</td>
                                    <td className="px-5 py-3 whitespace-nowrap text-gray-500">
                                        {imp.min_date && imp.max_date ? `${imp.min_date} → ${imp.max_date}` : '—'}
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
