import { Link, router } from '@inertiajs/react';

import { EmptyState, StatusPill, dangerButtonClass, ghostButtonClass, primaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { CategoryRuleProp, MatchType, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    rules: CategoryRuleProp[];
    canWrite: boolean;
}

const MATCH_LABELS: Record<MatchType, string> = {
    exact: 'Exacto',
    contains: 'Contiene',
    regex: 'Expresión regular',
};

export default function Index({ workspace, rules, canWrite }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/category-rules`;

    function destroy(rule: CategoryRuleProp) {
        if (window.confirm(`¿Eliminar la regla «${rule.pattern}» → ${rule.category_name}?`)) {
            router.delete(`${baseUrl}/${rule.id}`);
        }
    }

    return (
        <AppLayout
            workspace={workspace}
            title="Reglas de categoría"
            actions={
                canWrite ? (
                    <Link href={`${baseUrl}/create`} className={primaryButtonClass}>
                        Nueva regla
                    </Link>
                ) : undefined
            }
        >
            <p className="text-sm text-gray-500">
                Las reglas exactas siempre ganan. El resto se aplica en orden de prioridad (menor primero).
            </p>

            {rules.length === 0 ? (
                <EmptyState title="Todavía no hay reglas de categoría.">
                    {canWrite && (
                        <Link href={`${baseUrl}/create`} className={primaryButtonClass}>
                            Crear la primera
                        </Link>
                    )}
                </EmptyState>
            ) : (
                <div className="overflow-x-auto rounded-2xl border border-gray-200 bg-white shadow-sm">
                    <table className="w-full min-w-[680px] text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-200 bg-brand-tint/60 text-xs tracking-wide text-gray-600 uppercase">
                                <th className="px-4 py-3 font-semibold">Prioridad</th>
                                <th className="px-4 py-3 font-semibold">Tipo</th>
                                <th className="px-4 py-3 font-semibold">Patrón</th>
                                <th className="px-4 py-3 font-semibold">Categoría</th>
                                {canWrite && <th className="px-4 py-3 text-right font-semibold">Acciones</th>}
                            </tr>
                        </thead>
                        <tbody>
                            {rules.map((rule) => (
                                <tr key={rule.id} className="border-b border-gray-100 last:border-0">
                                    <td className="px-4 py-3 font-mono text-ink">{rule.priority}</td>
                                    <td className="px-4 py-3">
                                        <StatusPill tone={rule.match_type === 'exact' ? 'ok' : 'neutral'}>
                                            {MATCH_LABELS[rule.match_type]}
                                        </StatusPill>
                                    </td>
                                    <td className="max-w-xs truncate px-4 py-3 font-mono text-ink" title={rule.pattern}>
                                        {rule.pattern}
                                    </td>
                                    <td className="px-4 py-3 font-medium text-ink">{rule.category_name}</td>
                                    {canWrite && (
                                        <td className="px-4 py-3">
                                            <div className="flex items-center justify-end gap-1">
                                                <Link href={`${baseUrl}/${rule.id}/edit`} className={ghostButtonClass}>
                                                    Editar
                                                </Link>
                                                <button
                                                    type="button"
                                                    onClick={() => destroy(rule)}
                                                    className={dangerButtonClass}
                                                >
                                                    Eliminar
                                                </button>
                                            </div>
                                        </td>
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
