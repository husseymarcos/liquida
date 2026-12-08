import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import RepForm from '../../components/RepForm';
import { ErrorSummary, primaryButtonClass, secondaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { RepFormData, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
}

export default function Create({ workspace }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/reps`;
    const form = useForm<RepFormData>({ code: '', name: '', email: '', active: true });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(baseUrl);
    }

    return (
        <AppLayout workspace={workspace} title="Nuevo vendedor">
            <form
                onSubmit={submit}
                className="flex flex-col gap-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-sm"
            >
                <ErrorSummary errors={form.errors} />
                <RepForm form={form} />
                <div className="flex items-center gap-2">
                    <button type="submit" disabled={form.processing} className={primaryButtonClass}>
                        {form.processing ? 'Guardando…' : 'Guardar vendedor'}
                    </button>
                    <Link href={baseUrl} className={secondaryButtonClass}>
                        Cancelar
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
