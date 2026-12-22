import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { DragEvent, FormEvent, ReactNode } from 'react';

import liquidaIcon from '../../../images/liquida-icon.webp';
import { FileUp, LogOut } from '../../components/icons';
import { Button, IconButton, Money, RemovableChip, Select, Spinner } from '../../components/system';
import { formatBps } from '../../lib/format';
import type { WorkspaceProp } from '../../types/domain';
import type { ColumnMapping } from '../../types/imports';

interface Props {
    workspace: WorkspaceProp;
    ivaRateBps: number;
}

type IvaChoice = 'included' | 'excluded';
type RequiredField = 'date' | 'rep_code' | 'client_name' | 'gross_amount';

interface SalesReading {
    headers: string[];
    mapping: ColumnMapping;
    missing: RequiredField[];
    year_month: string;
    label: string;
    sale_count: number;
    gross_cents: number;
    other_month_count: number;
    unassigned_count: number;
    excluded_statuses: Record<string, number>;
    sellers: string[];
    categories: string[];
}

const EXAMPLE_CENTS = 12_100_000;
const STEPS = ['Vendedores', 'Porcentaje', 'Importe', 'Ventas'];

const FIELD_LABELS: Record<RequiredField, string> = {
    date: 'Fecha',
    rep_code: 'Vendedor',
    client_name: 'Cliente',
    gross_amount: 'Importe',
};

function fold(text: string): string {
    return text
        .trim()
        .toLowerCase()
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '');
}

function toBps(text: string): number | null {
    const match = /^(\d{1,3})(?:[.,](\d{0,2}))?$/.exec(text.trim());
    if (!match) return null;
    const bps = Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'));
    return bps <= 10_000 ? bps : null;
}

function rateText(bps: number): string {
    return (bps / 100).toLocaleString('es-AR', { useGrouping: false });
}

function roundDiv(n: bigint, d: bigint): number {
    const abs = n < 0n ? -n : n;
    const q = (abs * 2n + d) / (d * 2n);
    return Number(n < 0n ? -q : q);
}

function exampleCommission(cents: number, rateBps: number, ivaMode: IvaChoice, ivaRateBps: number): number {
    const base = ivaMode === 'included' ? cents : roundDiv(BigInt(cents) * 10_000n, BigInt(10_000 + ivaRateBps));
    return roundDiv(BigInt(base) * BigInt(rateBps), 10_000n);
}

function count(n: number, one: string, many: string): string {
    return `${n.toLocaleString('es-AR')} ${n === 1 ? one : many}`;
}

function xsrfToken(): string {
    const match = /(?:^|;\s*)XSRF-TOKEN=([^;]+)/.exec(document.cookie);
    return match ? decodeURIComponent(match[1]) : '';
}

function RateInput({
    label,
    bps,
    onChange,
    className = '',
    autoFocus = false,
    placeholder = '0',
}: {
    label: string;
    bps: number | null;
    onChange: (bps: number | null) => void;
    className?: string;
    autoFocus?: boolean;
    placeholder?: string;
}) {
    const [text, setText] = useState(bps === null ? '' : rateText(bps));
    const input = useRef<HTMLInputElement>(null);

    useEffect(() => {
        setText((current) => (toBps(current) === bps ? current : bps === null ? current : rateText(bps)));
    }, [bps]);

    useEffect(() => {
        if (autoFocus) input.current?.focus({ preventScroll: true });
    }, [autoFocus]);

    const invalid = text !== '' && toBps(text) === null;

    return (
        <input
            ref={input}
            aria-label={label}
            aria-invalid={invalid || undefined}
            inputMode="decimal"
            placeholder={placeholder}
            value={text}
            onChange={(e) => {
                const next = e.target.value.replace(/[^\d.,]/g, '').slice(0, 5);
                setText(next);
                onChange(toBps(next));
            }}
            className={`ds-input tabular-nums ${invalid ? 'text-red-700!' : ''} ${className}`}
        />
    );
}

function Question({ title, help, children }: { title: string; help?: ReactNode; children: ReactNode }) {
    return (
        <div className="ds-rise">
            <h1 className="text-3xl font-medium tracking-[-0.04em] text-balance sm:text-4xl">{title}</h1>
            {help && <p className="mt-3 max-w-prose text-muted">{help}</p>}
            <div className="mt-8">{children}</div>
        </div>
    );
}

export default function Create({ workspace, ivaRateBps }: Props) {
    const page = usePage();
    const auth = (page.props as { auth?: { name: string; email: string } | null }).auth ?? null;
    const serverErrors = (page.props.errors ?? {}) as Record<string, string>;
    const logout = useForm({});

    const [step, setStep] = useState(0);
    const [reps, setReps] = useState<string[]>([]);
    const [draft, setDraft] = useState('');
    const [rate, setRate] = useState<number | null>(null);
    const [extras, setExtras] = useState<{ id: number; name: string; bps: number | null }[]>([]);
    const [iva, setIva] = useState<IvaChoice | null>(null);

    const [file, setFile] = useState<File | null>(null);
    const [reading, setReading] = useState<SalesReading | null>(null);
    const [columnMap, setColumnMap] = useState<Partial<ColumnMapping>>({});
    const [alias, setAlias] = useState<Record<string, string>>({});
    const [previewing, setPreviewing] = useState(false);
    const [previewError, setPreviewError] = useState<string | null>(null);
    const [submitting, setSubmitting] = useState(false);

    const [dragOver, setDragOver] = useState(false);
    const dragDepth = useRef(0);
    const fileInput = useRef<HTMLInputElement>(null);

    const addReps = (text: string) => {
        const names = text
            .split(/[\n\t;,]+/)
            .map((n) => n.trim())
            .filter(Boolean);
        setReps((now) => names.reduce((list, n) => (list.some((r) => fold(r) === fold(n)) ? list : [...list, n]), now));
        setDraft('');
    };

    const previewFile = async (nextFile: File, nextMap: Partial<ColumnMapping> = {}) => {
        setFile(nextFile);
        setColumnMap(nextMap);
        setPreviewing(true);
        setPreviewError(null);

        const body = new FormData();
        body.append('file', nextFile);
        for (const [key, value] of Object.entries(nextMap)) {
            if (value) body.append(`column_map[${key}]`, value);
        }

        try {
            const response = await fetch(`/workspaces/${workspace.id}/onboarding-previews`, {
                method: 'POST',
                body,
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-XSRF-TOKEN': xsrfToken(),
                },
            });
            const payload = (await response.json().catch(() => null)) as
                | SalesReading
                | { message?: string; errors?: Record<string, string | string[]> }
                | null;

            if (!response.ok) {
                const fileErr = payload && 'errors' in payload ? payload.errors?.file : undefined;
                const firstErr = Array.isArray(fileErr) ? fileErr[0] : fileErr;
                setReading(null);
                setPreviewError(
                    firstErr ??
                        (payload && 'message' in payload ? payload.message : null) ??
                        'No pudimos leer el archivo.',
                );
                return;
            }

            if (payload && 'headers' in payload) {
                setReading(payload);
                setAlias({});
            }
        } catch {
            setReading(null);
            setPreviewError('No pudimos conectarnos para leer el archivo. Probá de nuevo.');
        } finally {
            setPreviewing(false);
        }
    };

    const resetFile = () => {
        setFile(null);
        setReading(null);
        setColumnMap({});
        setAlias({});
        setPreviewError(null);
    };

    const known = (name: string) => reps.find((r) => fold(r) === fold(name));
    const strangers = reading ? reading.sellers.filter((name) => !known(name)) : [];
    const excludedTotal = reading
        ? Object.values(reading.excluded_statuses).reduce((sum, n) => sum + n, 0) + reading.other_month_count
        : 0;
    const inMonthCount = reading ? reading.sale_count - reading.other_month_count : 0;

    const pending = draft.trim();
    const canGo = [
        reps.length > 0 || pending !== '',
        rate !== null && rate > 0 && extras.every((e) => !e.name.trim() || e.bps !== null),
        iva !== null,
        Boolean(file && reading && reading.missing.length === 0 && reading.sale_count > 0 && !previewing),
    ][step];

    const submitOnboarding = () => {
        if (!file || !reading || rate === null || !iva) return;

        const codeByRep = new Map<string, string>();
        for (const [fileSeller, repName] of Object.entries(alias)) {
            if (repName) codeByRep.set(repName, fileSeller);
        }

        const repPayload = reps.map((name) => ({
            name,
            code: codeByRep.get(name) ?? '',
        }));

        const categoryPayload = extras
            .filter((e) => e.name.trim() && e.bps !== null)
            .map((e) => ({
                category: e.name.trim(),
                rate_bps: e.bps!,
            }));

        setSubmitting(true);
        router.post(
            `/workspaces/${workspace.id}/onboarding`,
            {
                reps: repPayload,
                default_rate_bps: rate,
                category_rates: categoryPayload,
                iva_mode: iva,
                column_map: {
                    date: reading.mapping.date,
                    rep_code: reading.mapping.rep_code,
                    client_name: reading.mapping.client_name,
                    category: reading.mapping.category,
                    payment_method: reading.mapping.payment_method,
                    gross_amount: reading.mapping.gross_amount,
                    status: reading.mapping.status,
                    external_ref: reading.mapping.external_ref ?? '',
                },
                file,
            },
            {
                forceFormData: true,
                preserveScroll: true,
                onFinish: () => setSubmitting(false),
            },
        );
    };

    const go = (e?: FormEvent) => {
        e?.preventDefault();
        if (!canGo || submitting) return;
        if (step === 0 && pending) addReps(draft);
        if (step === 3) {
            submitOnboarding();
            return;
        }
        setStep(step + 1);
    };

    const first = reps[0]?.split(' ')[0] ?? 'el vendedor';
    const firstServerError = Object.values(serverErrors)[0];

    const dropBind = {
        onDragEnter: (e: DragEvent) => {
            e.preventDefault();
            dragDepth.current++;
            setDragOver(true);
        },
        onDragOver: (e: DragEvent) => e.preventDefault(),
        onDragLeave: () => {
            dragDepth.current = Math.max(0, dragDepth.current - 1);
            if (!dragDepth.current) setDragOver(false);
        },
        onDrop: (e: DragEvent) => {
            e.preventDefault();
            dragDepth.current = 0;
            setDragOver(false);
            const dropped = e.dataTransfer.files[0];
            if (dropped) void previewFile(dropped);
        },
    };

    const usedAliasTargets = new Set(Object.values(alias).filter(Boolean));

    return (
        <>
            <Head title="Tu primer cierre · liquida." />
            <div className="flex min-h-screen flex-col bg-base px-4 pt-4 pb-16 text-fg sm:px-5">
                <header className="flex items-center justify-between gap-4">
                    <div className="flex min-w-0 items-center gap-3">
                        <img src={liquidaIcon} alt="liquida." className="h-11 w-11 shrink-0 drop-shadow-sm" />
                        <div className="min-w-0">
                            <p className="truncate text-2xl leading-tight font-medium tracking-tight">
                                Tu primer cierre
                            </p>
                            <p className="truncate text-xs text-muted">{workspace.name}</p>
                        </div>
                    </div>
                    {auth && (
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                logout.post('/logout');
                            }}
                        >
                            <IconButton type="submit" label={`Cerrar sesión de ${auth.email}`}>
                                <LogOut />
                            </IconButton>
                        </form>
                    )}
                </header>

                <div className="mx-auto mt-6 w-full max-w-2xl">
                    <ol className="grid grid-cols-4 gap-2" aria-label="Avance">
                        {STEPS.map((name, i) => (
                            <li key={name} aria-current={i === step ? 'step' : undefined}>
                                <div className="ds-step-bar" data-done={i < step || undefined} />
                                <span
                                    className={`mt-2 block text-xs ${i === step ? 'font-medium text-fg' : 'text-muted'}`}
                                >
                                    {name}
                                </span>
                            </li>
                        ))}
                    </ol>
                </div>

                <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col pt-12 sm:pt-20">
                    <form onSubmit={go} key={step}>
                        {step === 0 && (
                            <Question
                                title="¿Quiénes cobran comisión?"
                                help="Con el nombre alcanza. Si los tenés en una planilla, copiá la columna y pegala acá."
                            >
                                <div className="flex gap-2">
                                    <input
                                        autoFocus
                                        aria-label="Nombre del vendedor"
                                        placeholder="Martín Gómez"
                                        className="ds-input min-h-12! rounded-full! px-5! text-[1rem]!"
                                        value={draft}
                                        onChange={(e) => setDraft(e.target.value)}
                                        onPaste={(e) => {
                                            const text = e.clipboardData.getData('text');
                                            if (!/[\n\t]/.test(text.trim())) return;
                                            e.preventDefault();
                                            addReps(text);
                                        }}
                                        onKeyDown={(e) => {
                                            if (e.key !== 'Enter' || !pending) return;
                                            e.preventDefault();
                                            addReps(draft);
                                        }}
                                    />
                                    <Button
                                        variant="secondary"
                                        size="lg"
                                        className="h-12!"
                                        disabled={!pending}
                                        onClick={() => addReps(draft)}
                                    >
                                        Agregar
                                    </Button>
                                </div>
                                <div className="mt-5 flex min-h-8 flex-wrap gap-2" aria-live="polite">
                                    {reps.map((name) => (
                                        <RemovableChip
                                            key={name}
                                            onRemove={() => setReps(reps.filter((r) => r !== name))}
                                        >
                                            {name}
                                        </RemovableChip>
                                    ))}
                                </div>
                            </Question>
                        )}

                        {step === 1 && (
                            <Question
                                title="¿Qué porcentaje de cada venta les pagás?"
                                help="Es el punto de partida para todos. Después podés darle un plan propio a cada vendedor."
                            >
                                <label className="flex items-center gap-3 text-5xl font-medium tracking-tight">
                                    <RateInput
                                        autoFocus
                                        label="Porcentaje de comisión"
                                        bps={rate}
                                        onChange={setRate}
                                        className="h-20 w-44! rounded-3xl! px-6! text-5xl!"
                                    />
                                    %
                                </label>
                                <div className="mt-6 space-y-3">
                                    {extras.map((extra) => {
                                        const patch = (next: Partial<typeof extra>) =>
                                            setExtras(extras.map((e) => (e.id === extra.id ? { ...e, ...next } : e)));
                                        return (
                                            <div key={extra.id} className="flex items-center gap-2">
                                                <input
                                                    autoFocus
                                                    aria-label="Rubro"
                                                    placeholder="Climatización"
                                                    className="ds-input max-w-64"
                                                    value={extra.name}
                                                    onChange={(e) => patch({ name: e.target.value })}
                                                />
                                                <RateInput
                                                    label={`Porcentaje de ${extra.name || 'ese rubro'}`}
                                                    bps={extra.bps}
                                                    onChange={(bps) => patch({ bps })}
                                                    className="w-20!"
                                                />
                                                <span>%</span>
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => setExtras(extras.filter((e) => e.id !== extra.id))}
                                                >
                                                    Quitar
                                                </Button>
                                            </div>
                                        );
                                    })}
                                    <Button
                                        variant="secondary"
                                        onClick={() => setExtras([...extras, { id: Date.now(), name: '', bps: null }])}
                                    >
                                        Un rubro paga distinto
                                    </Button>
                                </div>
                            </Question>
                        )}

                        {step === 2 && (
                            <Question
                                title="¿La comisión se calcula con o sin IVA?"
                                help={
                                    <>
                                        Así quedaría una venta de <Money cents={EXAMPLE_CENTS} className="text-fg" /> al{' '}
                                        {rateText(rate ?? 0)}%.
                                    </>
                                }
                            >
                                <div className="grid gap-3 sm:grid-cols-2">
                                    {(
                                        [
                                            ['included', 'Sobre el total', 'Con el IVA incluido.'],
                                            [
                                                'excluded',
                                                'Sobre el neto',
                                                `Primero restamos el ${formatBps(ivaRateBps)} de IVA.`,
                                            ],
                                        ] as const
                                    ).map(([mode, title, text]) => (
                                        <button
                                            key={mode}
                                            type="button"
                                            aria-pressed={iva === mode}
                                            onClick={() => setIva(mode)}
                                            className="ds-choice p-6"
                                        >
                                            <span className="block text-lg font-medium">{title}</span>
                                            <span className="mt-1 block text-sm text-muted">{text}</span>
                                            <span className="mt-6 block text-sm">
                                                {first} cobra{' '}
                                                <Money
                                                    cents={exampleCommission(
                                                        EXAMPLE_CENTS,
                                                        rate ?? 0,
                                                        mode,
                                                        ivaRateBps,
                                                    )}
                                                    className="font-medium"
                                                />
                                            </span>
                                        </button>
                                    ))}
                                </div>
                            </Question>
                        )}

                        {step === 3 && (
                            <Question
                                title={reading ? 'Esto encontramos en tu archivo' : 'Ahora, las ventas del mes'}
                                help={
                                    reading
                                        ? undefined
                                        : 'Exportalas de tu sistema como CSV. Necesitamos fecha, cliente, vendedor e importe.'
                                }
                            >
                                <input
                                    ref={fileInput}
                                    type="file"
                                    accept=".csv,.tsv,.txt,.xlsx,.xls"
                                    className="hidden"
                                    onChange={(e) => {
                                        const chosen = e.target.files?.[0];
                                        if (chosen) void previewFile(chosen);
                                        e.target.value = '';
                                    }}
                                />

                                {!reading && (
                                    <div
                                        {...dropBind}
                                        data-over={dragOver || undefined}
                                        className="ds-drop flex min-h-64 flex-col items-center justify-center gap-4 p-6 text-center"
                                    >
                                        {previewing ? (
                                            <div className="flex items-center gap-3 text-muted">
                                                <Spinner />
                                                <span>Leyendo archivo...</span>
                                            </div>
                                        ) : (
                                            <>
                                                <p className="text-lg font-medium">
                                                    {dragOver ? 'Soltalo acá' : 'Arrastrá el CSV de ventas'}
                                                </p>
                                                <Button
                                                    variant="primary"
                                                    size="lg"
                                                    icon={<FileUp className="h-4 w-4" />}
                                                    onClick={() => fileInput.current?.click()}
                                                >
                                                    Elegir archivo
                                                </Button>
                                            </>
                                        )}
                                        {previewError && (
                                            <p role="alert" className="max-w-sm text-sm text-red-700">
                                                {previewError}
                                            </p>
                                        )}
                                    </div>
                                )}

                                {reading && (
                                    <div className="space-y-6">
                                        {reading.missing.length > 0 ? (
                                            <div className="space-y-4">
                                                <p className="text-sm text-muted">
                                                    Indicá qué columnas de{' '}
                                                    <span className="font-medium text-fg">{file?.name}</span>{' '}
                                                    corresponden a cada dato:
                                                </p>
                                                <div className="grid gap-3 sm:grid-cols-2">
                                                    {reading.missing.map((field) => (
                                                        <div key={field} className="space-y-1">
                                                            <span className="block text-xs font-medium text-muted">
                                                                {FIELD_LABELS[field]}
                                                            </span>
                                                            <Select
                                                                label={`Columna de ${FIELD_LABELS[field]}`}
                                                                className="w-full"
                                                                value={columnMap[field] ?? ''}
                                                                onChange={(header) => {
                                                                    const nextMap = { ...columnMap, [field]: header };
                                                                    setColumnMap(nextMap);
                                                                    const allPicked = reading.missing.every((f) =>
                                                                        Boolean(nextMap[f]),
                                                                    );
                                                                    if (allPicked && file) {
                                                                        void previewFile(file, nextMap);
                                                                    }
                                                                }}
                                                                options={[
                                                                    { value: '', label: 'Elegir columna' },
                                                                    ...reading.headers.map((h) => ({
                                                                        value: h,
                                                                        label: h,
                                                                    })),
                                                                ]}
                                                            />
                                                        </div>
                                                    ))}
                                                </div>
                                            </div>
                                        ) : (
                                            <>
                                                <p className="text-lg">
                                                    {count(inMonthCount, 'venta', 'ventas')} de{' '}
                                                    {reading.label.toLowerCase()}.
                                                    {excludedTotal > 0 &&
                                                        ` Dejamos afuera ${excludedTotal}: anuladas, de prueba o de otro mes.`}
                                                </p>
                                                {reading.unassigned_count > 0 && (
                                                    <p className="text-sm text-muted">
                                                        {count(
                                                            reading.unassigned_count,
                                                            'venta no tiene',
                                                            'ventas no tienen',
                                                        )}{' '}
                                                        vendedor asignado.
                                                    </p>
                                                )}
                                                {strangers.length > 0 && (
                                                    <div>
                                                        <p className="text-sm text-muted">
                                                            Estos nombres no están en tu lista. ¿Los agregamos?
                                                        </p>
                                                        <ul className="mt-3 space-y-2">
                                                            {strangers.map((name) => {
                                                                const current = alias[name] ?? '';
                                                                const availableReps = reps.filter(
                                                                    (r) => r === current || !usedAliasTargets.has(r),
                                                                );
                                                                return (
                                                                    <li
                                                                        key={name}
                                                                        className="flex flex-wrap items-center justify-between gap-2"
                                                                    >
                                                                        <span className="font-medium">{name}</span>
                                                                        <Select
                                                                            label={`Qué hacer con ${name}`}
                                                                            className="w-60"
                                                                            value={current}
                                                                            onChange={(to) =>
                                                                                setAlias({ ...alias, [name]: to })
                                                                            }
                                                                            options={[
                                                                                {
                                                                                    value: '',
                                                                                    label: 'Agregar como nuevo',
                                                                                },
                                                                                ...availableReps.map((r) => ({
                                                                                    value: r,
                                                                                    label: `Es ${r}`,
                                                                                })),
                                                                            ]}
                                                                        />
                                                                    </li>
                                                                );
                                                            })}
                                                        </ul>
                                                    </div>
                                                )}
                                            </>
                                        )}

                                        {previewError && (
                                            <p role="alert" className="text-sm text-red-700">
                                                {previewError}
                                            </p>
                                        )}

                                        <Button variant="ghost" size="sm" onClick={resetFile}>
                                            Subir otro archivo
                                        </Button>
                                    </div>
                                )}
                            </Question>
                        )}

                        {firstServerError && (
                            <p role="alert" className="mt-6 text-sm text-red-700">
                                {firstServerError}
                            </p>
                        )}

                        <div className="mt-10 flex items-center gap-2 pb-6">
                            <Button type="submit" size="lg" disabled={!canGo} loading={submitting}>
                                {step === 3 ? 'Calcular' : 'Continuar'}
                            </Button>
                            {step > 0 && (
                                <Button
                                    variant="ghost"
                                    size="lg"
                                    disabled={submitting}
                                    onClick={() => setStep(step - 1)}
                                >
                                    Volver
                                </Button>
                            )}
                        </div>
                    </form>
                </main>
            </div>
        </>
    );
}
