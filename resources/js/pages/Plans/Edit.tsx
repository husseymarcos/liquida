import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import PlanForm from '../../components/PlanForm';
import { ErrorSummary, primaryButtonClass, secondaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { PlanFormData, PlanProp, RepOption, WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    plan: PlanProp;
    reps: RepOption[];
}

export default function Edit({ workspace, plan, reps }: Props) {
    const baseUrl = `/workspaces/${workspace.id}/plans`;
    const form = useForm<PlanFormData>({
        name: plan.name,
        rep_id: plan.rep_id,
        valid_from: plan.valid_from,
        iva_mode: plan.iva_mode,
        iva_rate_bps: plan.iva_rate_bps,
        split_bps: plan.split_bps,
        default_rate_bps: plan.default_rate_bps,
        rate_rules: plan.rate_rules.map((rule) => ({ ...rule })),
        promos: plan.promos.map((promo) => ({ ...promo })),
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.patch(`${baseUrl}/${plan.id}`);
    }

    return (
        <AppLayout workspace={workspace} title={`Editar plan · ${plan.name}`}>
            <form
                onSubmit={submit}
                className="flex flex-col gap-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-sm"
            >
                <ErrorSummary errors={form.errors} />
                <PlanForm form={form} reps={reps} />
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
