import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import CategoryRuleForm from '../../components/CategoryRuleForm';
import { ErrorSummary, primaryButtonClass, secondaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { CategoryRuleFormData, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
}

export default function Create({ workspace }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/category-rules`;
    const form = useForm<CategoryRuleFormData>({
        match_type: 'contains',
        pattern: '',
        category_name: '',
        priority: 0,
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(baseUrl);
    }

    return (
        <AppLayout workspace={workspace} title="Nueva regla de categoría">
            <form
                onSubmit={submit}
                className="flex flex-col gap-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-sm"
            >
                <ErrorSummary errors={form.errors} />
                <CategoryRuleForm form={form} />
                <div className="flex items-center gap-2">
                    <button type="submit" disabled={form.processing} className={primaryButtonClass}>
                        {form.processing ? 'Guardando…' : 'Guardar regla'}
                    </button>
                    <Link href={baseUrl} className={secondaryButtonClass}>
                        Cancelar
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
