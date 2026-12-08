import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import RepForm from '../../components/RepForm';
import { ErrorSummary, primaryButtonClass, secondaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { RepFormData, RepProp, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    rep: RepProp;
}

export default function Edit({ workspace, rep }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/reps`;
    const form = useForm<RepFormData>({
        code: rep.code,
        name: rep.name,
        email: rep.email ?? '',
        active: rep.active,
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.patch(`${baseUrl}/${rep.id}`);
    }

    return (
        <AppLayout workspace={workspace} title={`Editar vendedor · ${rep.name}`}>
            <form
                onSubmit={submit}
                className="flex flex-col gap-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-sm"
            >
                <ErrorSummary errors={form.errors} />
                <RepForm form={form} />
                <div className="flex items-center gap-2">
                    <button type="submit" disabled={form.processing} className={primaryButtonClass}>
                        {form.processing ? 'Guardando…' : 'Guardar cambios'}
                    </button>
                    <Link href={baseUrl} className={secondaryButtonClass}>
                        Cancelar
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
