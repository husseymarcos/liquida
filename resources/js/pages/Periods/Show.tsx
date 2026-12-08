import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { ImportStatusPill } from '../../components/importsUi';
import {
    Field,
    StatusPill,
    dangerButtonClass,
    ghostButtonClass,
    inputClass,
    primaryButtonClass,
    secondaryButtonClass,
} from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { WorkspaceProp } from '../../types/domain';
import { formatBps } from '../../components/ui';
import { formatCents, sourceKindLabel } from '../../types/imports';
import { PERIOD_STATUS_LABELS, parsePesosToCents } from '../../types/periods';
import type {
    AdjustmentProp,
    Guardrails,
    PeriodImport,
    PeriodProp,
    PeriodRepOption,
    StatementProp,
    TemplateOption,
    UnclassifiedSubject,
} from '../../types/periods';

interface Props {
    workspace: WorkspaceProp;
    period: PeriodProp;
    imports: PeriodImport[];
    templates: TemplateOption[];
    reps: PeriodRepOption[];
    statements: StatementProp[];
    adjustments: AdjustmentProp[];
    guardrails: Guardrails;
    canWrite: boolean;
}

export default function Show({
    workspace,
    period,
    imports,
    templates,
    reps,
    statements,
    adjustments,
    guardrails,
    canWrite,
}: Props) {
    const page = usePage();
    const errors = (page.props.errors ?? {}) as Record<string, string>;
    const closed = period.status === 'closed';
    const writable = canWrite && !closed;
    const baseUrl = `/workspaces/${workspace.id}/periods/${period.id}`;

    const attachForm = useForm<{ template_id: number; file: File | null }>({
        template_id: templates[0]?.id ?? 0,
        file: null,
    });
    const [amountText, setAmountText] = useState('');
    const [amountError, setAmountError] = useState('');
    const adjustmentForm = useForm<{ rep_id: number; amount_cents: number; reason: string }>({
        rep_id: reps[0]?.id ?? 0,
        amount_cents: 0,
        reason: '',
    });

    function submitAttach(event: FormEvent) {
        event.preventDefault();
        attachForm.post(`${baseUrl}/imports`, { forceFormData: true, preserveScroll: true });
    }

    function submitAdjustment(event: FormEvent) {
        event.preventDefault();
        const cents = parsePesosToCents(amountText);
        if (cents === null || cents === 0) {
            setAmountError('Indicá un monto válido distinto de cero (por ejemplo -150,50 para un anticipo).');
            return;
        }
        setAmountError('');
        adjustmentForm.transform((data) => ({ ...data, amount_cents: cents }));
        adjustmentForm.post(`${baseUrl}/adjustments`, {
            preserveScroll: true,
            onSuccess: () => {
                setAmountText('');
                adjustmentForm.reset('reason');
            },
        });
    }

    function calculate() {
        router.post(`${baseUrl}/calculate`, {}, { preserveScroll: true });
    }

    function closePeriod() {
        if (
            window.confirm(
                `¿Cerrar el período ${period.year_month}? Las liquidaciones quedan congeladas y no se pueden recalcular.`,
            )
        ) {
            router.post(`${baseUrl}/close`, {}, { preserveScroll: true });
        }
    }

    return (
        <AppLayout
            workspace={workspace}
            title={`Período ${period.year_month}`}
            actions={
                writable ? (
                    <div className="flex gap-2">
                        <button type="button" onClick={calculate} className={secondaryButtonClass}>
                            Calcular
                        </button>
                        <button type="button" onClick={closePeriod} className={primaryButtonClass}>
                            Cerrar período
                        </button>
                    </div>
                ) : undefined
            }
        >
            <Link
                href={`/workspaces/${workspace.id}/periods`}
                className="text-sm font-medium text-brand-deep hover:underline"
            >
                ← Períodos
            </Link>

            <div className="flex flex-wrap items-center gap-2">
                <StatusPill tone={closed ? 'ok' : period.status === 'review' ? 'warn' : 'neutral'}>
                    {PERIOD_STATUS_LABELS[period.status]}
                </StatusPill>
                {closed && period.closed_at ? (
                    <span className="text-sm text-gray-500">Cerrado el {period.closed_at}</span>
                ) : null}
            </div>

            {closed ? (
                <div className="rounded-xl bg-ok-bg px-4 py-3 text-sm font-medium text-ok">
                    Este período está cerrado. Sus liquidaciones son inmutables: editar un plan o una regla posterior no
                    cambia estos montos.
                </div>
            ) : null}
            {errors.period ? (
                <div className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
                    {errors.period}
                </div>
            ) : null}
            {!closed && guardrails.stale && guardrails.has_statements ? (
                <div className="rounded-xl bg-warn-bg px-4 py-3 text-sm font-medium text-warn">
                    Hay movimientos o ajustes nuevos desde el último cálculo. Recalculá para actualizar las
                    liquidaciones antes de cerrar.
                </div>
            ) : null}

            {statements.length > 0 ? (
                <div>
                    <Link
                        href={`${baseUrl}/total-company`}
                        className="text-sm font-semibold text-brand-deep hover:underline"
                    >
                        Ver total de la empresa por vendedor →
                    </Link>
                </div>
            ) : null}

            <GuardrailsPanel guardrails={guardrails} imports={imports} />
            <ImportsCard
                workspaceId={workspace.id}
                imports={imports}
                templates={templates}
                writable={writable}
                attachForm={attachForm}
                onSubmit={submitAttach}
            />
            <InboxCard
                workspaceId={workspace.id}
                periodId={period.id}
                items={guardrails.unclassified}
                writable={writable}
            />
            <AdjustmentsCard
                reps={reps}
                adjustments={adjustments}
                writable={writable}
                amountText={amountText}
                amountError={amountError}
                setAmountText={setAmountText}
                form={adjustmentForm}
                onSubmit={submitAdjustment}
                deleteUrl={(id) => `${baseUrl}/adjustments/${id}`}
            />
            <StatementsCard
                workspaceId={workspace.id}
                periodId={period.id}
                statements={statements}
                canWrite={canWrite}
            />
        </AppLayout>
    );
}

function GuardrailsPanel({ guardrails, imports }: { guardrails: Guardrails; imports: PeriodImport[] }) {
    const balanceLabel = !guardrails.has_statements
        ? 'Todavía no calculado'
        : guardrails.balanced
          ? 'Balanceado al centavo'
          : 'No balancea';
    return (
        <section className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 className="text-base font-semibold text-ink">Guardrails pre-cierre</h2>
                <StatusPill tone={!guardrails.has_statements ? 'neutral' : guardrails.balanced ? 'ok' : 'warn'}>
                    {balanceLabel}
                </StatusPill>
            </div>
            <dl className="mt-4 grid gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
                <div>
                    <dt className="text-xs uppercase tracking-wide text-gray-400">Ventas hasta</dt>
                    <dd className="font-medium text-ink">{guardrails.primary_max_date ?? '—'}</dd>
                </div>
                <div>
                    <dt className="text-xs uppercase tracking-wide text-gray-400">Transferencias hasta</dt>
                    <dd className="font-medium text-ink">{guardrails.secondary_max_date ?? '—'}</dd>
                </div>
                <div>
                    <dt className="text-xs uppercase tracking-wide text-gray-400">Sin clasificar</dt>
                    <dd className="font-medium text-ink">{guardrails.unclassified_count} movimiento(s)</dd>
                </div>
                <div>
                    <dt className="text-xs uppercase tracking-wide text-gray-400">A pagar calculado</dt>
                    <dd className="font-mono font-medium text-ink">{formatCents(guardrails.net_payout_total_cents)}</dd>
                </div>
            </dl>
            <p className="mt-2 text-xs text-gray-500">
                {imports.length} importación(es) adjunta(s). Las advertencias no bloquean el cierre; el balance al
                centavo sí.
            </p>
            {guardrails.warnings.length > 0 ? (
                <ul className="mt-4 flex flex-col gap-2">
                    {guardrails.warnings.map((warning) => (
                        <li key={warning.code} className="rounded-lg bg-warn-bg px-3 py-2 text-sm text-warn">
                            {warning.message}
                            {warning.subjects && warning.subjects.length > 0 ? (
                                <span className="block text-xs">Clientes: {warning.subjects.join(', ')}</span>
                            ) : null}
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="mt-4 text-sm text-gray-500">Sin advertencias pre-cierre.</p>
            )}
        </section>
    );
}

interface AttachFormProps {
    workspaceId: number;
    imports: PeriodImport[];
    templates: TemplateOption[];
    writable: boolean;
    attachForm: ReturnType<typeof useForm<{ template_id: number; file: File | null }>>;
    onSubmit: (event: FormEvent) => void;
}

function ImportsCard({ imports, templates, writable, attachForm, onSubmit }: AttachFormProps) {
    return (
        <section className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm">
            <h2 className="text-base font-semibold text-ink">Importaciones del período</h2>
            {imports.length === 0 ? (
                <p className="mt-2 text-sm text-gray-500">
                    Todavía no hay archivos adjuntos. Adjuntá la exportación de ventas y, si aplica, la de
                    transferencias/cobranzas.
                </p>
            ) : (
                <div className="mt-3 overflow-x-auto">
                    <table className="w-full min-w-[640px] text-left text-sm">
                        <thead>
                            <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
                                <th className="py-2 pr-3 font-medium">Archivo</th>
                                <th className="py-2 pr-3 font-medium">Tipo</th>
                                <th className="py-2 pr-3 font-medium">Estado</th>
                                <th className="py-2 pr-3 text-right font-medium">Filas</th>
                                <th className="py-2 font-medium">Fechas</th>
                            </tr>
                        </thead>
                        <tbody>
                            {imports.map((imp) => (
                                <tr key={imp.id} className="border-b border-gray-50 last:border-0">
                                    <td className="py-2 pr-3">
                                        <span className="font-medium text-ink">{imp.original_filename}</span>
                                        {imp.error_message ? (
                                            <span className="block max-w-md truncate text-xs text-red-700">
                                                {imp.error_message}
                                            </span>
                                        ) : null}
                                    </td>
                                    <td className="py-2 pr-3 text-gray-600">{sourceKindLabel(imp.source_kind)}</td>
                                    <td className="py-2 pr-3">
                                        <ImportStatusPill status={imp.status} />
                                    </td>
                                    <td className="py-2 pr-3 text-right tabular-nums text-gray-600">{imp.row_count}</td>
                                    <td className="py-2 whitespace-nowrap text-gray-500">
                                        {imp.min_date && imp.max_date ? `${imp.min_date} → ${imp.max_date}` : '—'}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {writable ? (
                <form onSubmit={onSubmit} className="mt-4 flex flex-wrap items-end gap-3 border-t border-gray-100 pt-4">
                    <Field label="Plantilla" htmlFor="attach-template" error={attachForm.errors.template_id}>
                        <select
                            id="attach-template"
                            value={attachForm.data.template_id}
                            onChange={(e) => attachForm.setData('template_id', Number(e.target.value))}
                            className={inputClass}
                        >
                            {templates.map((t) => (
                                <option key={t.id} value={t.id}>
                                    {t.name} · {sourceKindLabel(t.source_kind)}
                                </option>
                            ))}
                        </select>
                    </Field>
                    <Field label="Archivo CSV" htmlFor="attach-file" error={attachForm.errors.file}>
                        <input
                            id="attach-file"
                            type="file"
                            accept=".csv,.tsv,.txt"
                            onChange={(e) => attachForm.setData('file', e.target.files?.[0] ?? null)}
                        />
                    </Field>
                    <button
                        type="submit"
                        disabled={attachForm.processing || templates.length === 0}
                        className={primaryButtonClass}
                    >
                        Adjuntar importación
                    </button>
                    {templates.length === 0 ? (
                        <p className="text-sm text-gray-500">Creá primero una plantilla de importación.</p>
                    ) : null}
                </form>
            ) : null}
        </section>
    );
}

function InboxCard({
    workspaceId,
    periodId,
    items,
    writable,
}: {
    workspaceId: number;
    periodId: number;
    items: UnclassifiedSubject[];
    writable: boolean;
}) {
    return (
        <section className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm">
            <h2 className="text-base font-semibold text-ink">Bandeja de sin clasificar</h2>
            {items.length === 0 ? (
                <p className="mt-2 text-sm text-gray-500">
                    Todo está clasificado. Los clientes o ítems nuevos sin regla aparecen acá antes del cierre.
                </p>
            ) : (
                <div className="mt-3 flex flex-col gap-3">
                    {items.map((item) => (
                        <InboxItemForm
                            key={item.subject}
                            workspaceId={workspaceId}
                            periodId={periodId}
                            item={item}
                            writable={writable}
                        />
                    ))}
                </div>
            )}
        </section>
    );
}

function InboxItemForm({
    workspaceId,
    periodId,
    item,
    writable,
}: {
    workspaceId: number;
    periodId: number;
    item: UnclassifiedSubject;
    writable: boolean;
}) {
    const form = useForm<{ pattern: string; category_name: string; match_type: string; priority: number }>({
        pattern: item.subject,
        category_name: '',
        match_type: 'exact',
        priority: 0,
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(`/workspaces/${workspaceId}/periods/${periodId}/unclassified-tags`, { preserveScroll: true });
    }

    const inputId = `inbox-${item.subject.replace(/[^a-zA-Z0-9]+/g, '-')}`;
    return (
        <form onSubmit={submit} className="flex flex-wrap items-end gap-3 rounded-xl bg-brand-tint/50 px-4 py-3">
            <div className="min-w-44">
                <p className="text-sm font-semibold text-ink">{item.subject}</p>
                <p className="text-xs text-gray-600">
                    {item.transaction_count} movimiento(s) · {formatCents(item.gross_cents)}
                    {item.last_occurred_on ? ` · último ${item.last_occurred_on}` : ''}
                </p>
                <input
                    type="hidden"
                    value={form.data.pattern}
                    onChange={(e) => form.setData('pattern', e.target.value)}
                />
            </div>
            {writable ? (
                <>
                    <Field label="Coincidencia" htmlFor={`${inputId}-match`}>
                        <select
                            id={`${inputId}-match`}
                            value={form.data.match_type}
                            onChange={(e) => form.setData('match_type', e.target.value)}
                            className={inputClass}
                        >
                            <option value="exact">Exacta</option>
                            <option value="contains">Contiene</option>
                            <option value="regex">Regex</option>
                        </select>
                    </Field>
                    <Field label="Categoría" htmlFor={`${inputId}-category`} error={form.errors.category_name}>
                        <input
                            id={`${inputId}-category`}
                            value={form.data.category_name}
                            onChange={(e) => form.setData('category_name', e.target.value)}
                            placeholder="Bebidas"
                            className={inputClass}
                        />
                    </Field>
                    {form.errors.pattern ? <p className="w-full text-sm text-red-700">{form.errors.pattern}</p> : null}
                    <button type="submit" disabled={form.processing} className={primaryButtonClass}>
                        Etiquetar y guardar regla
                    </button>
                </>
            ) : null}
        </form>
    );
}

interface AdjustmentsCardProps {
    reps: PeriodRepOption[];
    adjustments: AdjustmentProp[];
    writable: boolean;
    amountText: string;
    amountError: string;
    setAmountText: (value: string) => void;
    form: ReturnType<typeof useForm<{ rep_id: number; amount_cents: number; reason: string }>>;
    onSubmit: (event: FormEvent) => void;
    deleteUrl: (id: number) => string;
}

function AdjustmentsCard({
    reps,
    adjustments,
    writable,
    amountText,
    amountError,
    setAmountText,
    form,
    onSubmit,
    deleteUrl,
}: AdjustmentsCardProps) {
    return (
        <section className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm">
            <h2 className="text-base font-semibold text-ink">Ajustes manuales</h2>
            <p className="mt-1 text-sm text-gray-500">
                Montos firmados por vendedor (un anticipo es negativo). El motivo es obligatorio.
            </p>
            {adjustments.length > 0 ? (
                <ul className="mt-3 flex flex-col gap-2">
                    {adjustments.map((adj) => (
                        <li
                            key={adj.id}
                            className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-gray-50 px-3 py-2 text-sm"
                        >
                            <span>
                                <strong className="text-ink">{adj.rep_name}</strong>{' '}
                                <span className="text-gray-500">({adj.rep_code})</span> ·{' '}
                                <span className="font-mono">{formatCents(adj.amount_cents)}</span> · {adj.reason}
                            </span>
                            {writable ? (
                                <button
                                    type="button"
                                    className={dangerButtonClass}
                                    onClick={() => {
                                        if (window.confirm('¿Eliminar este ajuste?')) {
                                            router.delete(deleteUrl(adj.id), { preserveScroll: true });
                                        }
                                    }}
                                >
                                    Eliminar
                                </button>
                            ) : null}
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="mt-2 text-sm text-gray-500">Sin ajustes en este período.</p>
            )}
            {writable ? (
                <form onSubmit={onSubmit} className="mt-4 flex flex-wrap items-end gap-3 border-t border-gray-100 pt-4">
                    <Field label="Vendedor" htmlFor="adj-rep" error={form.errors.rep_id}>
                        <select
                            id="adj-rep"
                            value={form.data.rep_id}
                            onChange={(e) => form.setData('rep_id', Number(e.target.value))}
                            className={inputClass}
                        >
                            {reps.map((rep) => (
                                <option key={rep.id} value={rep.id}>
                                    {rep.name} ({rep.code})
                                </option>
                            ))}
                        </select>
                    </Field>
                    <Field
                        label="Monto ($)"
                        htmlFor="adj-amount"
                        error={form.errors.amount_cents || amountError}
                        hint="Negativo para anticipos o clawbacks."
                    >
                        <input
                            id="adj-amount"
                            value={amountText}
                            onChange={(e) => setAmountText(e.target.value)}
                            placeholder="-150,50"
                            className={inputClass}
                        />
                    </Field>
                    <Field label="Motivo" htmlFor="adj-reason" error={form.errors.reason}>
                        <input
                            id="adj-reason"
                            value={form.data.reason}
                            onChange={(e) => form.setData('reason', e.target.value)}
                            placeholder="Anticipo de quincena"
                            className={`${inputClass} min-w-52`}
                        />
                    </Field>
                    <button
                        type="submit"
                        disabled={form.processing || reps.length === 0}
                        className={primaryButtonClass}
                    >
                        Agregar ajuste
                    </button>
                </form>
            ) : null}
            {!writable && adjustments.length > 0 ? (
                <p className="mt-2 text-xs text-gray-400">
                    Los ajustes se muestran de referencia; el período no es editable.
                </p>
            ) : null}
        </section>
    );
}

function StatementsCard({
    workspaceId,
    periodId,
    statements,
    canWrite,
}: {
    workspaceId: number;
    periodId: number;
    statements: StatementProp[];
    canWrite: boolean;
}) {
    const base = `/workspaces/${workspaceId}/periods/${periodId}`;
    return (
        <section className="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm">
            <h2 className="text-base font-semibold text-ink">Liquidaciones</h2>
            {statements.length === 0 ? (
                <p className="mt-2 text-sm text-gray-500">
                    Todavía no hay liquidaciones calculadas. Importá archivos y presioná «Calcular».
                </p>
            ) : (
                <div className="mt-4 flex flex-col gap-6">
                    {statements.map((stmt) => (
                        <article key={stmt.id} className="rounded-xl border border-gray-100">
                            <header className="flex flex-wrap items-center justify-between gap-2 bg-brand-tint/50 px-4 py-3">
                                <p className="font-semibold text-ink">
                                    {stmt.rep_name}{' '}
                                    <span className="font-mono text-sm text-gray-500">({stmt.rep_code})</span>
                                </p>
                                <StatusPill tone={stmt.status === 'final' ? 'ok' : 'neutral'}>
                                    {stmt.status === 'final' ? 'Congelada' : 'Borrador'}
                                </StatusPill>
                            </header>
                            <dl className="grid gap-2 px-4 py-3 text-sm sm:grid-cols-4">
                                <div>
                                    <dt className="text-xs uppercase tracking-wide text-gray-400">Volumen bruto</dt>
                                    <dd className="font-mono">{formatCents(stmt.gross_volume_cents)}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase tracking-wide text-gray-400">Comisión</dt>
                                    <dd className="font-mono">{formatCents(stmt.commission_cents)}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase tracking-wide text-gray-400">Ajustes</dt>
                                    <dd className="font-mono">{formatCents(stmt.adjustments_cents)}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase tracking-wide text-gray-400">A pagar</dt>
                                    <dd className="font-mono font-semibold">{formatCents(stmt.net_payout_cents)}</dd>
                                </div>
                            </dl>
                            <div className="flex flex-wrap items-center gap-2 px-4 pb-3">
                                <a href={`${base}/statements/${stmt.id}/audit.csv`} className={secondaryButtonClass}>
                                    Auditoría CSV
                                </a>
                                <a
                                    href={`${base}/statements/${stmt.id}/statement.pdf`}
                                    className={secondaryButtonClass}
                                >
                                    {stmt.has_pdf ? 'Descargar PDF' : 'Ver PDF'}
                                </a>
                                {canWrite ? (
                                    <button
                                        type="button"
                                        className={ghostButtonClass}
                                        onClick={() =>
                                            router.post(
                                                `${base}/statements/${stmt.id}/render-pdf`,
                                                {},
                                                {
                                                    preserveScroll: true,
                                                },
                                            )
                                        }
                                    >
                                        Generar PDF
                                    </button>
                                ) : null}
                                <span className="text-xs text-gray-400">
                                    El CSV y el PDF salen de la liquidación congelada, al centavo.
                                </span>
                            </div>
                            {stmt.groups.length > 0 ? (
                                <div className="overflow-x-auto px-4 pb-2">
                                    <table className="w-full min-w-[560px] text-left text-sm">
                                        <thead>
                                            <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
                                                <th className="py-1 pr-3 font-medium">Categoría</th>
                                                <th className="py-1 pr-3 font-medium">Método</th>
                                                <th className="py-1 pr-3 text-right font-medium">Líneas</th>
                                                <th className="py-1 text-right font-medium">Comisión</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {stmt.groups.map((g) => (
                                                <tr
                                                    key={`${g.category}-${g.payment_method}`}
                                                    className="border-b border-gray-50 last:border-0"
                                                >
                                                    <td className="py-1 pr-3">{g.category}</td>
                                                    <td className="py-1 pr-3 text-gray-600">
                                                        {g.payment_method || '—'}
                                                    </td>
                                                    <td className="py-1 pr-3 text-right tabular-nums">
                                                        {g.line_count}
                                                    </td>
                                                    <td className="py-1 text-right font-mono">
                                                        {formatCents(g.commission_cents)}
                                                    </td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            ) : null}
                            {stmt.lines.length > 0 ? (
                                <div className="overflow-x-auto px-4 pb-4">
                                    <table className="w-full min-w-[720px] text-left text-sm">
                                        <thead>
                                            <tr className="border-b border-gray-100 text-xs uppercase tracking-wide text-gray-400">
                                                <th className="py-1 pr-3 font-medium">Detalle</th>
                                                <th className="py-1 pr-3 text-right font-medium">Base</th>
                                                <th className="py-1 pr-3 text-right font-medium">Tasa</th>
                                                <th className="py-1 pr-3 text-right font-medium">Reparto</th>
                                                <th className="py-1 text-right font-medium">Comisión</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {stmt.lines.map((line) => (
                                                <tr key={line.id} className="border-b border-gray-50 last:border-0">
                                                    <td className="py-1 pr-3">{line.description}</td>
                                                    <td className="py-1 pr-3 text-right font-mono">
                                                        {formatCents(line.base_cents)}
                                                    </td>
                                                    <td className="py-1 pr-3 text-right font-mono">
                                                        {formatBps(line.rate_bps)}
                                                    </td>
                                                    <td className="py-1 pr-3 text-right font-mono">
                                                        {formatBps(line.split_bps)}
                                                    </td>
                                                    <td className="py-1 text-right font-mono">
                                                        {formatCents(line.commission_cents)}
                                                    </td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            ) : null}
                        </article>
                    ))}
                </div>
            )}
        </section>
    );
}
