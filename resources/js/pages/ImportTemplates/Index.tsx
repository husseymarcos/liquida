import { Link } from '@inertiajs/react';

import dolphinWave from '../../../images/dolphin-wave.webp';
import { primaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { sourceKindLabel } from '../../types/imports';
import type { ImportTemplateRecord, WorkspaceSummary } from '../../types/imports';

interface Props {
    workspace: WorkspaceSummary;
    templates: ImportTemplateRecord[];
}

export default function Index({ workspace, templates }: Props) {
    return (
        <AppLayout
            workspace={workspace}
            title="Plantillas de importación"
            actions={
                <Link href={`/workspaces/${workspace.id}/import-templates/create`} className={primaryButtonClass}>
                    Nueva plantilla
                </Link>
            }
        >
            <p className="text-sm text-gray-500">
                Mapeás las columnas una sola vez; el mes que viene importás en un clic.
            </p>

            {templates.length === 0 ? (
                <div className="mt-8 rounded-3xl bg-white p-10 text-center shadow-sm">
                    <img src={dolphinWave} alt="" aria-hidden="true" className="mx-auto h-24 w-24 object-contain" />
                    <h2 className="mt-3 text-lg font-semibold text-[#0B3B4D]">Todavía no hay plantillas</h2>
                    <p className="mx-auto mt-1 max-w-md text-sm text-gray-500">
                        Subí el CSV de este mes, mapeá sus columnas y guardá la plantilla. El próximo mes solo elegís el
                        archivo y el período.
                    </p>
                    <Link
                        href={`/workspaces/${workspace.id}/import-templates/create`}
                        className="mt-4 inline-block rounded-full bg-[#0B7DB8] px-4 py-2 text-sm font-semibold text-white hover:bg-[#0E8FC9]"
                    >
                        Crear la primera plantilla
                    </Link>
                </div>
            ) : (
                <div className="mt-6 overflow-hidden rounded-3xl bg-white shadow-sm">
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
                                <th className="px-5 py-3 font-medium">Nombre</th>
                                <th className="px-5 py-3 font-medium">Tipo</th>
                                <th className="px-5 py-3 font-medium">Creada</th>
                                <th className="px-5 py-3" aria-label="Acciones" />
                            </tr>
                        </thead>
                        <tbody>
                            {templates.map((template) => (
                                <tr
                                    key={template.id}
                                    className="border-b border-gray-50 last:border-0 hover:bg-[#F4FBFD]"
                                >
                                    <td className="px-5 py-3 font-medium text-[#0B3B4D]">{template.name}</td>
                                    <td className="px-5 py-3 text-gray-600">{sourceKindLabel(template.source_kind)}</td>
                                    <td className="px-5 py-3 text-gray-500">
                                        {template.created_at?.slice(0, 10) ?? '—'}
                                    </td>
                                    <td className="px-5 py-3 text-right">
                                        <Link
                                            href={`/workspaces/${workspace.id}/import-templates/${template.id}`}
                                            className="font-semibold text-[#0B7DB8] hover:underline"
                                        >
                                            Ver e importar
                                        </Link>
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
