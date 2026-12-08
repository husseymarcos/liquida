import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { ErrorSummary, Field, inputClass, primaryButtonClass, secondaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { currentYearMonth } from '../../types/imports';
import type { WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
}

interface PeriodFormData {
    year_month: string;
}

export default function Create({ workspace }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/periods`;
    const form = useForm<PeriodFormData>({ year_month: currentYearMonth() });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(baseUrl);
    }

    return (
        <AppLayout workspace={workspace} title="Nuevo período">
            <form
                onSubmit={submit}
                className="flex flex-col gap-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-sm"
            >
                <ErrorSummary errors={form.errors} />
                <Field
                    label="Mes del período (AAAA-MM)"
                    htmlFor="year_month"
                    error={form.errors.year_month}
                    hint="Por ejemplo 2026-10. Las importaciones de ese mes se adjuntan al período."
                >
                    <input
                        id="year_month"
                        value={form.data.year_month}
                        onChange={(event) => form.setData('year_month', event.target.value)}
                        placeholder="2026-10"
                        className={inputClass}
                    />
                </Field>
                <div className="flex items-center gap-2">
                    <button type="submit" disabled={form.processing} className={primaryButtonClass}>
                        {form.processing ? 'Guardando…' : 'Crear período'}
                    </button>
                    <Link href={baseUrl} className={secondaryButtonClass}>
                        Cancelar
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
