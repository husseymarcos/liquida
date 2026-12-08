import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import PlanForm from '../../components/PlanForm';
import { ErrorSummary, primaryButtonClass, secondaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { PlanFormData, RepOption, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    reps: RepOption[];
}

export default function Create({ workspace, reps }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/plans`;
    const form = useForm<PlanFormData>({
        name: '',
        rep_id: null,
        valid_from: '',
        iva_mode: 'none',
        iva_rate_bps: 2100,
        split_bps: 10000,
        default_rate_bps: 0,
        rate_rules: [],
        promos: [],
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(baseUrl);
    }

    return (
        <AppLayout workspace={workspace} title="Nuevo plan de comisión">
            <form
                onSubmit={submit}
                className="flex flex-col gap-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-sm"
            >
                <ErrorSummary errors={form.errors} />
                <PlanForm form={form} reps={reps} />
                <div className="flex items-center gap-2">
                    <button type="submit" disabled={form.processing} className={primaryButtonClass}>
                        {form.processing ? 'Guardando…' : 'Guardar plan'}
                    </button>
                    <Link href={baseUrl} className={secondaryButtonClass}>
                        Cancelar
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
