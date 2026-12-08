import { Link, router } from '@inertiajs/react';

import {
    EmptyState,
    StatusPill,
    dangerButtonClass,
    formatBps,
    ghostButtonClass,
    primaryButtonClass,
} from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { IvaMode, PlanProp, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    plans: PlanProp[];
    canWrite: boolean;
}

const IVA_LABELS: Record<IvaMode, string> = {
    included: 'IVA incluido',
    excluded: 'IVA excluido',
    none: 'Sin IVA',
};

export default function Index({ workspace, plans, canWrite }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/plans`;

    function destroy(plan: PlanProp) {
        if (window.confirm(`¿Eliminar el plan «${plan.name}» vigente desde ${plan.valid_from}?`)) {
            router.delete(`${baseUrl}/${plan.id}`);
        }
    }

    return (
        <AppLayout
            workspace={workspace}
            title="Planes de comisión"
            actions={
                canWrite ? (
                    <Link href={`${baseUrl}/create`} className={primaryButtonClass}>
                        Nuevo plan
                    </Link>
                ) : undefined
            }
        >
            {plans.length === 0 ? (
                <EmptyState title="Todavía no hay planes de comisión.">
                    {canWrite && (
                        <Link href={`${baseUrl}/create`} className={primaryButtonClass}>
                            Crear el primero
                        </Link>
                    )}
                </EmptyState>
            ) : (
                <div className="overflow-x-auto rounded-2xl border border-gray-200 bg-white shadow-sm">
                    <table className="w-full min-w-[760px] text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-200 bg-brand-tint/60 text-xs tracking-wide text-gray-600 uppercase">
                                <th className="px-4 py-3 font-semibold">Vigente desde</th>
                                <th className="px-4 py-3 font-semibold">Nombre</th>
                                <th className="px-4 py-3 font-semibold">Vendedor</th>
                                <th className="px-4 py-3 font-semibold">IVA</th>
                                <th className="px-4 py-3 text-right font-semibold">Reparto</th>
                                <th className="px-4 py-3 text-right font-semibold">Tasa predeterminada</th>
                                {canWrite && <th className="px-4 py-3 text-right font-semibold">Acciones</th>}
                            </tr>
                        </thead>
                        <tbody>
                            {plans.map((plan) => (
                                <tr key={plan.id} className="border-b border-gray-100 last:border-0">
                                    <td className="px-4 py-3 font-mono text-ink">{plan.valid_from}</td>
                                    <td className="px-4 py-3 font-medium text-ink">{plan.name}</td>
                                    <td className="px-4 py-3 text-gray-600">{plan.rep_name ?? 'Predeterminado'}</td>
                                    <td className="px-4 py-3">
                                        <StatusPill tone="neutral">
                                            {IVA_LABELS[plan.iva_mode]}
                                            {plan.iva_mode === 'excluded' ? ` · ${formatBps(plan.iva_rate_bps)}` : ''}
                                        </StatusPill>
                                    </td>
                                    <td className="px-4 py-3 text-right font-mono text-ink">
                                        {formatBps(plan.split_bps)}
                                    </td>
                                    <td className="px-4 py-3 text-right font-mono text-ink">
                                        {formatBps(plan.default_rate_bps)}
                                    </td>
                                    {canWrite && (
                                        <td className="px-4 py-3">
                                            <div className="flex items-center justify-end gap-1">
                                                <Link href={`${baseUrl}/${plan.id}/edit`} className={ghostButtonClass}>
                                                    Editar
                                                </Link>
                                                <button
                                                    type="button"
                                                    onClick={() => destroy(plan)}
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
