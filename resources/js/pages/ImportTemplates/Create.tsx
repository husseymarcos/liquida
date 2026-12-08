import { Link, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';

import FilterRulesEditor from '../../components/FilterRulesEditor';
import { FieldError } from '../../components/importsUi';
import { inputClass, labelClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { LOGICAL_FIELDS, currentYearMonth } from '../../types/imports';
import type { ColumnMapping, ExclusionRule, PreviewData, WorkspaceSummary } from '../../types/imports';

interface Props {
    workspace: WorkspaceSummary;
    sourceKind: string;
    preview: PreviewData | null;
}

const EMPTY_MAPPING: ColumnMapping = {
    date: '',
    rep_code: '',
    client_name: '',
    category: '',
    payment_method: '',
    gross_amount: '',
    status: '',
    external_ref: '',
};

const SUGGESTIONS: Record<keyof ColumnMapping, string[]> = {
    date: ['fecha', 'date', 'dia', 'día'],
    rep_code: ['vendedor', 'rep', 'codigo', 'código', 'code', 'seller'],
    client_name: ['cliente', 'client', 'comprador', 'razon', 'razón'],
    category: ['categoria', 'categoría', 'category', 'rubro', 'producto'],
    payment_method: ['metodo', 'método', 'method', 'pago', 'payment', 'medio'],
    gross_amount: ['monto', 'amount', 'importe', 'total', 'gross', 'valor', 'precio'],
    status: ['estado', 'status', 'situacion', 'situación'],
    external_ref: ['ref', 'referencia', 'external', 'comprobante', 'factura', 'id'],
};

/** Best-effort header matching so the common case needs few clicks. */
function suggestMapping(headers: string[]): ColumnMapping {
    const mapping = { ...EMPTY_MAPPING };
    const used = new Set<number>();
    for (const field of LOGICAL_FIELDS) {
        const keywords = SUGGESTIONS[field.key];
        const index = headers.findIndex((header, i) => {
            if (used.has(i)) {
                return false;
            }
            const normalized = header
                .toLowerCase()
                .normalize('NFD')
                .replace(/[\u0300-\u036f]/g, '');
            return keywords.some((word) => normalized.includes(word));
        });
        if (index >= 0) {
            mapping[field.key] = headers[index];
            used.add(index);
        }
    }
    return mapping;
}

export default function Create({ workspace, sourceKind, preview }: Props) {
    const previewForm = useForm<{ file: File | null; source_kind: string }>({
        file: null,
        source_kind: sourceKind,
    });
    const [mapping, setMapping] = useState<ColumnMapping>(EMPTY_MAPPING);
    const [rules, setRules] = useState<ExclusionRule[]>([{ field: 'status', operator: 'eq', value: 'DEMO' }]);
    const [name, setName] = useState('');
    const [kind, setKind] = useState(sourceKind);
    const [runNow, setRunNow] = useState(false);
    const [yearMonth, setYearMonth] = useState(currentYearMonth());

    useEffect(() => {
        if (preview) {
            setMapping(suggestMapping(preview.headers));
            setKind(sourceKind);
            setName((current) => current || preview.file_name.replace(/\.[^.]+$/, '').replace(/[-_]+/g, ' '));
        }
        // Only re-suggest when a new preview arrives.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [preview]);

    const form = useForm({
        name: '',
        source_kind: kind,
        column_map_json: '',
        filter_rules_json: '',
        preview_path: '',
        file_name: '',
        year_month: '',
    });

    const submitPreview = (e: FormEvent) => {
        e.preventDefault();
        previewForm.post(`/workspaces/${workspace.id}/import-template-previews`, {
            forceFormData: true,
            preserveState: true,
            preserveScroll: true,
        });
    };

    const submitTemplate = (e: FormEvent) => {
        e.preventDefault();
        form.transform((data) => ({
            ...data,
            name,
            source_kind: kind,
            column_map_json: JSON.stringify(mapping),
            filter_rules_json: JSON.stringify({ exclude: rules }),
            preview_path: preview?.storage_path ?? '',
            file_name: preview?.file_name ?? '',
            year_month: runNow ? yearMonth : '',
        }));
        form.post(`/workspaces/${workspace.id}/import-templates`, {
            forceFormData: true,
            preserveScroll: true,
        });
    };

    return (
        <AppLayout workspace={workspace} title="Nueva plantilla">
            <Link
                href={`/workspaces/${workspace.id}/import-templates`}
                className="text-sm font-medium text-[#0B7DB8] hover:underline"
            >
                ← Plantillas
            </Link>

            <section className="mt-6 rounded-3xl bg-white p-6 shadow-sm">
                <h2 className="font-semibold text-[#0B3B4D]">1. Subí el archivo</h2>
                <form onSubmit={submitPreview} className="mt-3 flex flex-wrap items-end gap-3">
                    <div>
                        <label htmlFor="kind" className={labelClass}>
                            Tipo de archivo
                        </label>
                        <select
                            id="kind"
                            className={inputClass}
                            value={previewForm.data.source_kind}
                            onChange={(e) => previewForm.setData('source_kind', e.target.value)}
                        >
                            <option value="primary_sales">Ventas principales</option>
                            <option value="secondary_transfers">Transferencias / cobranzas</option>
                        </select>
                    </div>
                    <div>
                        <label htmlFor="file" className={labelClass}>
                            Archivo CSV
                        </label>
                        <input
                            id="file"
                            type="file"
                            accept=".csv,.tsv,.txt"
                            className="block text-sm text-[#0B3B4D]"
                            onChange={(e) => previewForm.setData('file', e.target.files?.[0] ?? null)}
                        />
                        <FieldError>{previewForm.errors.file}</FieldError>
                    </div>
                    <button
                        type="submit"
                        disabled={previewForm.processing}
                        className="rounded-full bg-[#0B7DB8] px-4 py-2 text-sm font-semibold text-white hover:bg-[#0E8FC9] disabled:opacity-60"
                    >
                        Ver vista previa
                    </button>
                </form>
                <p className="mt-2 text-xs text-gray-500">
                    Acepta CSV con separador coma o punto y coma, montos 1.234,56 y 1,234.56.
                </p>
            </section>

            {preview ? (
                <>
                    <section className="mt-6 rounded-3xl bg-white p-6 shadow-sm">
                        <h2 className="font-semibold text-[#0B3B4D]">
                            2. Mapeá las columnas{' '}
                            <span className="font-normal text-gray-500">({preview.file_name})</span>
                        </h2>
                        <div className="mt-4 overflow-x-auto">
                            <table className="w-full text-left text-sm">
                                <thead>
                                    <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
                                        {preview.headers.map((header, i) => (
                                            <th key={i} className="px-3 py-2 font-medium">
                                                {header}
                                            </th>
                                        ))}
                                    </tr>
                                </thead>
                                <tbody>
                                    {preview.rows.map((row, i) => (
                                        <tr key={i} className="border-b border-gray-50">
                                            {preview.headers.map((_, j) => (
                                                <td key={j} className="whitespace-nowrap px-3 py-2 text-gray-600">
                                                    {row[j] ?? ''}
                                                </td>
                                            ))}
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>

                        <div className="mt-5 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                            {LOGICAL_FIELDS.map((field) => (
                                <div key={field.key}>
                                    <label htmlFor={`map-${field.key}`} className={labelClass}>
                                        {field.label}
                                        {field.required ? ' *' : ''}
                                    </label>
                                    <select
                                        id={`map-${field.key}`}
                                        className={inputClass}
                                        value={mapping[field.key] ?? ''}
                                        onChange={(e) =>
                                            setMapping((m) => ({
                                                ...m,
                                                [field.key]: e.target.value,
                                            }))
                                        }
                                    >
                                        <option value="">
                                            {field.required ? '— Elegí una columna —' : '— Sin mapear —'}
                                        </option>
                                        {preview.headers.map((header) => (
                                            <option key={header} value={header}>
                                                {header}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                            ))}
                        </div>
                        <FieldError>{form.errors.column_map_json}</FieldError>

                        <div className="mt-6">
                            <h3 className="font-semibold text-[#0B3B4D]">3. Filas a excluir al importar</h3>
                            <div className="mt-3">
                                <FilterRulesEditor rules={rules} onChange={setRules} />
                            </div>
                            <FieldError>{form.errors.filter_rules_json}</FieldError>
                        </div>
                    </section>

                    <form onSubmit={submitTemplate} className="mt-6 rounded-3xl bg-white p-6 shadow-sm">
                        <h2 className="font-semibold text-[#0B3B4D]">4. Guardar la plantilla</h2>
                        <div className="mt-3 grid gap-3 sm:grid-cols-2">
                            <div>
                                <label htmlFor="tpl-name" className={labelClass}>
                                    Nombre
                                </label>
                                <input
                                    id="tpl-name"
                                    className={inputClass}
                                    value={name}
                                    onChange={(e) => setName(e.target.value)}
                                    placeholder="Ventas mensuales POS"
                                />
                                <FieldError>{form.errors.name}</FieldError>
                            </div>
                            <div>
                                <label htmlFor="tpl-kind" className={labelClass}>
                                    Tipo
                                </label>
                                <select
                                    id="tpl-kind"
                                    className={inputClass}
                                    value={kind}
                                    onChange={(e) => setKind(e.target.value)}
                                >
                                    <option value="primary_sales">Ventas principales</option>
                                    <option value="secondary_transfers">Transferencias / cobranzas</option>
                                </select>
                                <FieldError>{form.errors.source_kind}</FieldError>
                            </div>
                        </div>

                        <label className="mt-4 flex items-center gap-2 text-sm text-[#0B3B4D]">
                            <input type="checkbox" checked={runNow} onChange={(e) => setRunNow(e.target.checked)} />
                            Importar este archivo ahora con la plantilla
                        </label>
                        {runNow ? (
                            <div className="mt-2 max-w-xs">
                                <label htmlFor="year-month" className={labelClass}>
                                    Período (AAAA-MM)
                                </label>
                                <input
                                    id="year-month"
                                    className={inputClass}
                                    value={yearMonth}
                                    onChange={(e) => setYearMonth(e.target.value)}
                                    placeholder="2026-10"
                                />
                                <FieldError>{form.errors.year_month}</FieldError>
                            </div>
                        ) : null}

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="mt-5 rounded-full bg-[#0B7DB8] px-5 py-2.5 text-sm font-semibold text-white hover:bg-[#0E8FC9] disabled:opacity-60"
                        >
                            {runNow ? 'Crear plantilla e importar' : 'Guardar plantilla'}
                        </button>
                    </form>
                </>
            ) : null}
        </AppLayout>
    );
}
