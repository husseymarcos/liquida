import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { EmptyState, StatusPill, dangerButtonClass, ghostButtonClass, primaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { RepProp, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    reps: RepProp[];
    canWrite: boolean;
}

export default function Index({ workspace, reps, canWrite }: Props) {
    const [copiedId, setCopiedId] = useState<number | null>(null);

    const baseUrl = `/workspaces/${workspace.id}/reps`;

    async function copyPortalLink(rep: RepProp) {
        const fullUrl = `${window.location.origin}${rep.portal_url}`;
        try {
            await navigator.clipboard.writeText(fullUrl);
            setCopiedId(rep.id);
            window.setTimeout(() => setCopiedId((current) => (current === rep.id ? null : current)), 2000);
        } catch {
            window.prompt('Copiá el enlace del portal:', fullUrl);
        }
    }

    function rotatePortalToken(rep: RepProp) {
        if (
            window.confirm(
                `¿Rotar el enlace del portal de ${rep.name}? El enlace actual dejará de funcionar de inmediato y vas a tener que compartir el nuevo.`,
            )
        ) {
            router.post(`${baseUrl}/${rep.id}/rotate-portal-token`, {}, { preserveScroll: true });
        }
    }

    function toggleActive(rep: RepProp) {
        router.patch(`${baseUrl}/${rep.id}`, { active: !rep.active }, { preserveScroll: true });
    }

    function destroy(rep: RepProp) {
        if (window.confirm(`¿Eliminar a ${rep.name} (${rep.code})? Esta acción no se puede deshacer.`)) {
            router.delete(`${baseUrl}/${rep.id}`);
        }
    }

    return (
        <AppLayout
            workspace={workspace}
            title="Vendedores"
            actions={
                canWrite ? (
                    <Link href={`${baseUrl}/create`} className={primaryButtonClass}>
                        Nuevo vendedor
                    </Link>
                ) : undefined
            }
        >
            {reps.length === 0 ? (
                <EmptyState title="Todavía no hay vendedores.">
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
                                <th className="px-4 py-3 font-semibold">Código</th>
                                <th className="px-4 py-3 font-semibold">Nombre</th>
                                <th className="px-4 py-3 font-semibold">Correo</th>
                                <th className="px-4 py-3 font-semibold">Estado</th>
                                <th className="px-4 py-3 font-semibold">Enlace del portal</th>
                                {canWrite && <th className="px-4 py-3 text-right font-semibold">Acciones</th>}
                            </tr>
                        </thead>
                        <tbody>
                            {reps.map((rep) => (
                                <tr key={rep.id} className="border-b border-gray-100 last:border-0">
                                    <td className="px-4 py-3 font-mono text-ink">{rep.code}</td>
                                    <td className="px-4 py-3 font-medium text-ink">{rep.name}</td>
                                    <td className="px-4 py-3 text-gray-600">{rep.email ?? '—'}</td>
                                    <td className="px-4 py-3">
                                        <StatusPill tone={rep.active ? 'ok' : 'neutral'}>
                                            {rep.active ? 'Activo' : 'Inactivo'}
                                        </StatusPill>
                                    </td>
                                    <td className="px-4 py-3">
                                        <button
                                            type="button"
                                            onClick={() => copyPortalLink(rep)}
                                            className="inline-flex max-w-56 items-center gap-1 truncate text-brand-deep underline-offset-2 hover:underline"
                                            title={rep.portal_url}
                                        >
                                            {copiedId === rep.id ? '¡Copiado!' : 'Copiar enlace'}
                                        </button>
                                    </td>
                                    {canWrite && (
                                        <td className="px-4 py-3">
                                            <div className="flex items-center justify-end gap-1">
                                                <Link href={`${baseUrl}/${rep.id}/edit`} className={ghostButtonClass}>
                                                    Editar
                                                </Link>
                                                <button
                                                    type="button"
                                                    onClick={() => rotatePortalToken(rep)}
                                                    className={ghostButtonClass}
                                                >
                                                    Rotar enlace
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => toggleActive(rep)}
                                                    className={ghostButtonClass}
                                                >
                                                    {rep.active ? 'Desactivar' : 'Activar'}
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => destroy(rep)}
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
