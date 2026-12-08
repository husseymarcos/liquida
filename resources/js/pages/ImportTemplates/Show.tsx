import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { FieldError, ImportStatusPill } from '../../components/importsUi';
import AppLayout from '../../layouts/AppLayout';
import { LOGICAL_FIELDS, OPERATORS, currentYearMonth, sourceKindLabel } from '../../types/imports';
import type {
    ColumnMapping,
    ExclusionRule,
    FilterRules,
    ImportRecord,
    ImportTemplateRecord,
    WorkspaceSummary,
} from '../../types/imports';

interface Props {
    workspace: WorkspaceSummary;
    template: ImportTemplateRecord;
    mapping: ColumnMapping;
    filters: FilterRules;
    imports: ImportRecord[];
}

export default function Show({ workspace, template, mapping, filters, imports }: Props) {
    const runForm = useForm<{ file: File | null; year_month: string }>({
        file: null,
        year_month: currentYearMonth(),
    });
    const deleteForm = useForm({});

    const submitRun = (e: FormEvent) => {
        e.preventDefault();
        runForm.post(`/workspaces/${workspace.id}/import-templates/${template.id}/imports`, {
            forceFormData: true,
            preserveScroll: true,
        });
    };

    const operatorLabel = (value: string) => OPERATORS.find((op) => op.value === value)?.label ?? value;
    const fieldLabel = (key: string) => LOGICAL_FIELDS.find((f) => f.key === key)?.label ?? key;

    return (
        <AppLayout
            workspace={workspace}
            title={template.name}
            actions={
                <div className="flex gap-2">
                    <Link
                        href={`/workspaces/${workspace.id}/import-templates/${template.id}/edit`}
                        className="rounded-full border border-[#14A3D4] px-4 py-2 text-sm font-semibold text-[#0B7DB8] hover:bg-[#E4F6FD]"
                    >
                        Editar
                    </Link>
                    <button
                        type="button"
                        className="rounded-full border border-red-200 px-4 py-2 text-sm font-semibold text-[#B3261E] hover:bg-red-50"
                        onClick={() => {
                            if (window.confirm('¿Eliminar esta plantilla?')) {
                                deleteForm.delete(`/workspaces/${workspace.id}/import-templates/${template.id}`);
                            }
                        }}
                    >
                        Eliminar
                    </button>
                </div>
            }
        >
            <Link
                href={`/workspaces/${workspace.id}/import-templates`}
                className="text-sm font-medium text-[#0B7DB8] hover:underline"
            >
                ← Plantillas
            </Link>
            <p className="text-sm text-gray-500">{sourceKindLabel(template.source_kind)}</p>

            <section className="mt-6 rounded-3xl bg-[linear-gradient(135deg,#0B7DB8,#14A3D4)] p-6 text-white shadow-sm">
                <h2 className="text-lg font-semibold">Importar el próximo mes en un clic</h2>
                <form onSubmit={submitRun} className="mt-3 flex flex-wrap items-end gap-3">
                    <div>
                        <label htmlFor="run-file" className="block text-sm font-medium">
                            Archivo CSV
                        </label>
                        <input
                            id="run-file"
                            type="file"
                            accept=".csv,.tsv,.txt"
                            className="block text-sm"
                            onChange={(e) => runForm.setData('file', e.target.files?.[0] ?? null)}
                        />
                        <FieldError>{runForm.errors.file}</FieldError>
                    </div>
                    <div>
                        <label htmlFor="run-month" className="block text-sm font-medium">
                            Período (AAAA-MM)
                        </label>
                        <input
                            id="run-month"
                            className="w-36 rounded-lg border border-white/40 px-3 py-2 text-sm text-[#0B3B4D] focus:outline-none"
                            value={runForm.data.year_month}
                            onChange={(e) => runForm.setData('year_month', e.target.value)}
                            placeholder="2026-10"
                        />
                        <FieldError>{runForm.errors.year_month}</FieldError>
                    </div>
                    <button
                        type="submit"
                        disabled={runForm.processing}
                        className="rounded-full bg-white px-5 py-2 text-sm font-semibold text-[#0B7DB8] hover:bg-[#E4F6FD] disabled:opacity-60"
                    >
                        Importar con esta plantilla
                    </button>
                </form>
            </section>

            <div className="mt-6 grid gap-6 lg:grid-cols-2">
                <section className="rounded-3xl bg-white p-6 shadow-sm">
                    <h2 className="font-semibold text-[#0B3B4D]">Mapeo de columnas</h2>
                    <dl className="mt-3 space-y-2 text-sm">
                        {LOGICAL_FIELDS.filter((f) => mapping[f.key]).map((field) => (
                            <div key={field.key} className="flex justify-between gap-4">
                                <dt className="text-gray-500">{field.label}</dt>
                                <dd className="font-medium text-[#0B3B4D]">{mapping[field.key]}</dd>
                            </div>
                        ))}
                    </dl>
                </section>
                <section className="rounded-3xl bg-white p-6 shadow-sm">
                    <h2 className="font-semibold text-[#0B3B4D]">Filas excluidas</h2>
                    {filters.exclude?.length ? (
                        <ul className="mt-3 space-y-2 text-sm text-gray-700">
                            {filters.exclude.map((rule: ExclusionRule, i: number) => (
                                <li key={i}>
                                    Si <strong>{fieldLabel(rule.field)}</strong> {operatorLabel(rule.operator)}{' '}
                                    <strong>“{rule.value}”</strong>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className="mt-3 text-sm text-gray-500">Sin reglas: se importan todas las filas.</p>
                    )}
                </section>
            </div>

            <section className="mt-6 rounded-3xl bg-white p-6 shadow-sm">
                <h2 className="font-semibold text-[#0B3B4D]">Importaciones con esta plantilla</h2>
                {imports.length === 0 ? (
                    <p className="mt-3 text-sm text-gray-500">
                        Todavía no se importó ningún archivo con esta plantilla.
                    </p>
                ) : (
                    <ul className="mt-3 divide-y divide-gray-50">
                        {imports.map((imp) => (
                            <li key={imp.id} className="flex items-center justify-between py-3">
                                <Link
                                    href={`/workspaces/${workspace.id}/imports/${imp.id}`}
                                    className="font-medium text-[#0B7DB8] hover:underline"
                                >
                                    {imp.original_filename}
                                </Link>
                                <span className="flex items-center gap-3 text-sm text-gray-500">
                                    {imp.row_count} filas
                                    <ImportStatusPill status={imp.status} />
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </AppLayout>
    );
}
