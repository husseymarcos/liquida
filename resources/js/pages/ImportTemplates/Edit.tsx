import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent } from 'react';

import FilterRulesEditor from '../../components/FilterRulesEditor';
import { FieldError } from '../../components/importsUi';
import { Select } from '../../components/system';
import { inputClass, labelClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { LOGICAL_FIELDS } from '../../types/imports';
import type { ColumnMapping, FilterRules, ImportTemplateRecord, WorkspaceSummary } from '../../types/imports';

interface Props {
    workspace: WorkspaceSummary;
    template: ImportTemplateRecord;
    mapping: ColumnMapping;
    filters: FilterRules;
}

export default function Edit({ workspace, template, mapping, filters }: Props) {
    const [name, setName] = useState(template.name);
    const [kind, setKind] = useState(template.source_kind);
    const [currentMapping, setCurrentMapping] = useState<ColumnMapping>({ ...mapping });
    const [rules, setRules] = useState(filters.exclude ?? []);

    const form = useForm({
        name: '',
        source_kind: '',
        column_map_json: '',
        filter_rules_json: '',
    });

    const submit = (e: FormEvent) => {
        e.preventDefault();
        form.transform(() => ({
            name,
            source_kind: kind,
            column_map_json: JSON.stringify(currentMapping),
            filter_rules_json: JSON.stringify({ exclude: rules }),
        }));
        form.put(`/workspaces/${workspace.id}/import-templates/${template.id}`, {
            preserveScroll: true,
        });
    };

    return (
        <AppLayout workspace={workspace} title="Editar plantilla">
            <Link
                href={`/workspaces/${workspace.id}/import-templates/${template.id}`}
                className="text-sm font-medium text-fg hover:underline"
            >
                ← {template.name}
            </Link>
            <p className="max-w-xl text-sm text-gray-500">
                Los encabezados deben coincidir exactamente con los del archivo CSV. Editar la plantilla no altera
                importaciones ya procesadas.
            </p>

            <form onSubmit={submit} className="mt-6 ds-card p-6">
                <div className="grid gap-3 sm:grid-cols-2">
                    <div>
                        <label htmlFor="edit-name" className={labelClass}>
                            Nombre
                        </label>
                        <input
                            id="edit-name"
                            className={inputClass}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                        />
                        <FieldError>{form.errors.name}</FieldError>
                    </div>
                    <div>
                        <label htmlFor="edit-kind" className={labelClass}>
                            Tipo
                        </label>
                        <Select
                            id="edit-kind"
                            label="Tipo"
                            value={kind}
                            onChange={setKind}
                            options={[
                                { value: 'primary_sales', label: 'Ventas principales' },
                                { value: 'secondary_transfers', label: 'Transferencias / cobranzas' },
                            ]}
                            className="w-full"
                        />
                        <FieldError>{form.errors.source_kind}</FieldError>
                    </div>
                </div>

                <h2 className="mt-6 font-semibold text-fg">Mapeo de columnas</h2>
                <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {LOGICAL_FIELDS.map((field) => (
                        <div key={field.key}>
                            <label htmlFor={`edit-${field.key}`} className={labelClass}>
                                {field.label}
                                {field.required ? ' *' : ''}
                            </label>
                            <input
                                id={`edit-${field.key}`}
                                className={inputClass}
                                value={currentMapping[field.key] ?? ''}
                                onChange={(e) =>
                                    setCurrentMapping((m) => ({
                                        ...m,
                                        [field.key]: e.target.value,
                                    }))
                                }
                                placeholder="Encabezado exacto del CSV"
                            />
                        </div>
                    ))}
                </div>
                <FieldError>{form.errors.column_map_json}</FieldError>

                <h2 className="mt-6 font-semibold text-fg">Filas a excluir</h2>
                <div className="mt-3">
                    <FilterRulesEditor rules={rules} onChange={setRules} />
                </div>
                <FieldError>{form.errors.filter_rules_json}</FieldError>

                <button type="submit" disabled={form.processing} className="mt-6 ds-btn ds-gloss-dark">
                    Guardar cambios
                </button>
            </form>
        </AppLayout>
    );
}
