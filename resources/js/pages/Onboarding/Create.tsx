import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { DragEvent, FormEvent, ReactNode } from 'react';

import liquidaIcon from '../../../images/liquida-icon.webp';
import { FileUp, LogOut } from '../../components/icons';
import { Button, Card, IconButton, Money, Select, Spinner, buttonClass } from '../../components/system';
import { formatBps } from '../../lib/format';
import type { WorkspaceProp } from '../../types/domain';
import type { ColumnMapping } from '../../types/imports';

interface Props {
    workspace: WorkspaceProp;
    ivaRateBps: number;
}

type IvaChoice = 'included' | 'excluded';
type RequiredField = 'date' | 'rep_code' | 'client_name' | 'gross_amount';
type ColumnField = RequiredField | 'category';
type ColumnChoices = Record<ColumnField, string>;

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
    problem: string;
}

interface CategoryRate {
    category: string;
    bps: number | null;
}

const EXAMPLE_CENTS = 12_100_000;
const STEPS = ['Ventas', 'Comisión'];
const SELLERS_SHOWN = 8;

const COLUMNS: { field: ColumnField; label: string; optional?: true }[] = [
    { field: 'date', label: 'Fecha' },
    { field: 'rep_code', label: 'Vendedor' },
    { field: 'client_name', label: 'Cliente' },
    { field: 'gross_amount', label: 'Importe' },
    { field: 'category', label: 'Rubro (opcional)', optional: true },
];

function columnChoices(mapping: ColumnMapping): ColumnChoices {
    const { date, rep_code, client_name, gross_amount, category } = mapping;
    return { date, rep_code, client_name, gross_amount, category };
}

function looksLikeTable(text: string): boolean {
    return /[\t;,]/.test(text) && text.trim().includes('\n');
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

function ErrorText({ children }: { children: ReactNode }) {
    return (
        <p role="alert" className="text-sm text-red-700">
            {children}
        </p>
    );
}

function SalesStep({
    reading,
    error,
    onFile,
    onError,
}: {
    reading: boolean;
    error: string | null;
    onFile: (file: File) => void;
    onError: (message: string) => void;
}) {
    const [dragOver, setDragOver] = useState(false);
    const dragDepth = useRef(0);
    const fileInput = useRef<HTMLInputElement>(null);

    const takeText = (text: string) => {
        if (!looksLikeTable(text)) {
            onError('Copiá la tabla entera, con la fila de títulos incluida.');
            return;
        }
        onFile(new File([text], 'ventas-pegadas.tsv', { type: 'text/tab-separated-values' }));
    };

    const pasteFromClipboard = async () => {
        try {
            takeText(await navigator.clipboard.readText());
        } catch {
            onError('Tu navegador no nos dejó leer lo que copiaste. Probá con Ctrl+V, o ⌘V en Mac.');
        }
    };

    useEffect(() => {
        const onPaste = (event: ClipboardEvent) => {
            if (reading || !event.clipboardData) return;
            event.preventDefault();
            // Excel also puts a picture of the cells on the clipboard, so text goes first.
            const text = event.clipboardData.getData('text');
            const pastedFile = event.clipboardData.files[0];
            if (!text && pastedFile) onFile(pastedFile);
            else takeText(text);
        };
        document.addEventListener('paste', onPaste);
        return () => document.removeEventListener('paste', onPaste);
    });

    return (
        <Question
            title="Empecemos por tus ventas del mes"
            help="Con eso armamos la lista de vendedores y calculamos cuánto le toca a cada uno."
        >
            <input
                ref={fileInput}
                type="file"
                aria-label="Archivo de ventas"
                accept=".csv,.tsv,.txt"
                className="hidden"
                onChange={(e) => {
                    const chosen = e.target.files?.[0];
                    if (chosen) onFile(chosen);
                    e.target.value = '';
                }}
            />
            <div
                onDragEnter={(e: DragEvent) => {
                    e.preventDefault();
                    dragDepth.current++;
                    setDragOver(true);
                }}
                onDragOver={(e: DragEvent) => e.preventDefault()}
                onDragLeave={() => {
                    dragDepth.current = Math.max(0, dragDepth.current - 1);
                    if (!dragDepth.current) setDragOver(false);
                }}
                onDrop={(e: DragEvent) => {
                    e.preventDefault();
                    dragDepth.current = 0;
                    setDragOver(false);
                    const dropped = e.dataTransfer.files[0];
                    if (dropped && !reading) onFile(dropped);
                }}
                data-over={dragOver || undefined}
                className="ds-drop flex min-h-64 flex-col items-center justify-center gap-5 p-6 text-center"
            >
                {reading ? (
                    <div className="flex items-center gap-3 text-muted" role="status">
                        <Spinner />
                        Leyendo tus ventas...
                    </div>
                ) : (
                    <>
                        <p className="text-lg font-medium">
                            {dragOver ? 'Soltalo acá' : 'Arrastrá un CSV o pegá las celdas de tu Excel'}
                        </p>
                        <div className="flex flex-wrap justify-center gap-2">
                            <Button
                                size="lg"
                                icon={<FileUp className="h-4 w-4" />}
                                onClick={() => fileInput.current?.click()}
                            >
                                Elegir archivo
                            </Button>
                            <Button variant="secondary" size="lg" onClick={() => void pasteFromClipboard()}>
                                Pegar desde Excel
                            </Button>
                        </div>
                    </>
                )}
                {error && !reading && <ErrorText>{error}</ErrorText>}
            </div>
            <p className="mt-4 text-sm text-muted">
                Necesitamos la fecha, el vendedor, el cliente y el importe de cada venta. Si hay más columnas, no pasa
                nada.
            </p>
        </Question>
    );
}

function ColumnsStep({
    sales,
    loading,
    error,
    onConfirm,
    onChangeFile,
}: {
    sales: SalesReading;
    loading: boolean;
    error: string | null;
    onConfirm: (columns: ColumnChoices) => void;
    onChangeFile: () => void;
}) {
    const [columns, setColumns] = useState(columnChoices(sales.mapping));
    const chosen = Object.values(columns).filter(Boolean);
    const incomplete = COLUMNS.some(({ field, optional }) => !optional && !columns[field]);
    const repeated = new Set(chosen).size < chosen.length;

    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                onConfirm(columns);
            }}
        >
            <Question title="¿Qué hay en cada columna?" help="Elegí el título de la columna que tiene cada dato.">
                <div className="grid gap-4 sm:grid-cols-2">
                    {COLUMNS.map(({ field, label, optional }) => (
                        <div key={field} className="space-y-1">
                            <span className="block text-sm font-medium">{label}</span>
                            <Select
                                label={`Columna de ${label}`}
                                className="w-full"
                                value={columns[field]}
                                onChange={(header) => setColumns({ ...columns, [field]: header })}
                                options={[
                                    { value: '', label: optional ? 'Ninguna' : 'Elegir columna' },
                                    ...sales.headers.filter(Boolean).map((h) => ({ value: h, label: h })),
                                ]}
                            />
                        </div>
                    ))}
                </div>
                <div className="mt-6 space-y-2">
                    {repeated && <ErrorText>Elegí una columna distinta para cada dato.</ErrorText>}
                    {error && <ErrorText>{error}</ErrorText>}
                </div>
            </Question>
            <div className="mt-6 flex flex-wrap items-center gap-2 pb-6">
                <Button type="submit" size="lg" loading={loading} disabled={repeated || incomplete}>
                    Continuar
                </Button>
                <Button variant="ghost" size="lg" disabled={loading} onClick={onChangeFile}>
                    Cambiar archivo
                </Button>
            </div>
        </form>
    );
}

function SalesSummary({ sales, onFixColumns }: { sales: SalesReading; onFixColumns: () => void }) {
    const leftOut = Object.values(sales.excluded_statuses).reduce((sum, n) => sum + n, 0) + sales.other_month_count;
    const hiddenSellers = sales.sellers.length - SELLERS_SHOWN;

    return (
        <Card className="ds-rise p-5 sm:p-6">
            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <p className="text-lg font-medium">
                    {count(sales.sale_count, 'venta', 'ventas')} de {sales.label.toLowerCase()}
                </p>
                <Money cents={sales.gross_cents} className="text-lg font-medium" />
            </div>
            <p className="mt-4 text-sm text-muted">{count(sales.sellers.length, 'vendedor', 'vendedores')}</p>
            <p className="mt-1 wrap-anywhere">
                {sales.sellers.slice(0, SELLERS_SHOWN).join(', ')}
                {hiddenSellers > 0 && ` y ${hiddenSellers} más`}
            </p>
            {(leftOut > 0 || sales.unassigned_count > 0) && (
                <div className="mt-4 space-y-1 text-sm text-muted">
                    {leftOut > 0 && (
                        <p>
                            No contamos{' '}
                            {count(
                                leftOut,
                                'venta anulada, pendiente, de prueba o de otro mes',
                                'ventas anuladas, pendientes, de prueba o de otro mes',
                            )}
                            .
                        </p>
                    )}
                    {sales.unassigned_count > 0 && (
                        <p>{count(sales.unassigned_count, 'venta no tiene', 'ventas no tienen')} vendedor asignado.</p>
                    )}
                </div>
            )}
            <Button variant="ghost" size="sm" className="mt-4 -ml-3" onClick={onFixColumns}>
                ¿Algo no coincide? Revisar columnas
            </Button>
        </Card>
    );
}

function CategoryRates({
    categories,
    rates,
    onChange,
}: {
    categories: string[];
    rates: CategoryRate[];
    onChange: (rates: CategoryRate[]) => void;
}) {
    const free = categories.filter((category) => !rates.some((r) => r.category === category));
    if (categories.length === 0) return null;

    return (
        <div className="mt-6 space-y-3">
            {rates.map((rate, i) => {
                const patch = (next: Partial<CategoryRate>) =>
                    onChange(rates.map((r, at) => (at === i ? { ...r, ...next } : r)));
                return (
                    <div key={rate.category} className="flex flex-wrap items-center gap-2">
                        <Select
                            label="Rubro"
                            className="w-52"
                            value={rate.category}
                            onChange={(category) => patch({ category })}
                            options={categories
                                .filter((c) => c === rate.category || free.includes(c))
                                .map((c) => ({ value: c, label: c }))}
                        />
                        <RateInput
                            label={`Porcentaje de ${rate.category}`}
                            bps={rate.bps}
                            onChange={(bps) => patch({ bps })}
                            className="w-20!"
                        />
                        <span>%</span>
                        <Button variant="ghost" size="sm" onClick={() => onChange(rates.filter((_, at) => at !== i))}>
                            Quitar
                        </Button>
                    </div>
                );
            })}
            {free.length > 0 && (
                <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => onChange([...rates, { category: free[0], bps: null }])}
                >
                    Un rubro paga distinto
                </Button>
            )}
        </div>
    );
}

export default function Create({ workspace, ivaRateBps }: Props) {
    const page = usePage();
    const auth = (page.props as { auth?: { name: string; email: string } | null }).auth ?? null;
    const serverError = Object.values((page.props.errors ?? {}) as Record<string, string>)[0];
    const logout = useForm({});

    const [file, setFile] = useState<File | null>(null);
    const [sales, setSales] = useState<SalesReading | null>(null);
    const [fixingColumns, setFixingColumns] = useState(false);
    const [previewing, setPreviewing] = useState(false);
    const [previewError, setPreviewError] = useState<string | null>(null);

    const [rate, setRate] = useState<number | null>(null);
    const [categoryRates, setCategoryRates] = useState<CategoryRate[]>([]);
    const [iva, setIva] = useState<IvaChoice | null>(null);
    const [submitting, setSubmitting] = useState(false);

    const readSales = async (nextFile: File, columns?: ColumnMapping) => {
        setPreviewing(true);
        setPreviewError(null);

        const body = new FormData();
        body.append('file', nextFile);
        for (const [field, header] of Object.entries(columns ?? {})) {
            body.append(`column_map[${field}]`, header);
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

            if (!response.ok || !payload || !('headers' in payload)) {
                const failure = payload && !('headers' in payload) ? payload : null;
                const fileError = failure?.errors?.file;
                setPreviewError(
                    (Array.isArray(fileError) ? fileError[0] : fileError) ??
                        failure?.message ??
                        'No pudimos leer el archivo.',
                );
                return;
            }

            setFile(nextFile);
            setSales(payload);
            setFixingColumns(payload.missing.length > 0 || payload.problem !== '');
            setPreviewError(payload.problem || null);
            setCategoryRates((rates) => rates.filter((r) => payload.categories.includes(r.category)));
        } catch {
            setPreviewError('No pudimos conectarnos para leer el archivo. Probá de nuevo.');
        } finally {
            setPreviewing(false);
        }
    };

    const changeFile = () => {
        setFile(null);
        setSales(null);
        setFixingColumns(false);
        setPreviewError(null);
    };

    const canCalculate = rate !== null && rate > 0 && iva !== null && categoryRates.every((r) => r.bps !== null);

    const calculate = (e: FormEvent) => {
        e.preventDefault();
        if (!file || !sales || !canCalculate || submitting) return;

        setSubmitting(true);
        router.post(
            `/workspaces/${workspace.id}/onboarding`,
            {
                default_rate_bps: rate,
                category_rates: categoryRates.map((r) => ({ category: r.category, rate_bps: r.bps })),
                iva_mode: iva,
                column_map: { ...sales.mapping, external_ref: sales.mapping.external_ref ?? '' },
                file,
            },
            {
                forceFormData: true,
                preserveScroll: true,
                onFinish: () => setSubmitting(false),
            },
        );
    };

    const step = sales && !fixingColumns ? 1 : 0;
    const firstSeller = sales?.sellers[0] ?? 'El vendedor';

    return (
        <>
            <Head title="Tu primer cierre · liquida." />
            <div className="flex min-h-screen flex-col bg-base px-4 pt-4 pb-16 text-fg sm:px-5">
                <header className="flex items-center justify-between gap-4">
                    <div className="flex min-w-0 items-center gap-3">
                        <img src={liquidaIcon} alt="liquida." className="h-11 w-11 shrink-0 drop-shadow-sm" />
                        <div className="min-w-0">
                            <p className="truncate text-xl leading-tight sm:text-2xl font-medium tracking-tight">
                                Tu primer cierre
                            </p>
                            <p className="truncate text-xs text-muted">{workspace.name}</p>
                        </div>
                    </div>
                    <div className="flex shrink-0 items-center gap-2">
                        <Link href={`/workspaces/${workspace.id}`} className={buttonClass('ghost')}>
                            <span>
                                Omitir<span className="hidden sm:inline"> por ahora</span>
                            </span>
                        </Link>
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
                    </div>
                </header>

                <div className="mx-auto mt-6 w-full max-w-2xl">
                    <ol className="grid grid-cols-2 gap-2" aria-label="Avance">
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

                <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col pt-10 sm:pt-14">
                    {!sales && (
                        <SalesStep
                            reading={previewing}
                            error={previewError}
                            onFile={(chosen) => void readSales(chosen)}
                            onError={setPreviewError}
                        />
                    )}

                    {sales && file && fixingColumns && (
                        <ColumnsStep
                            sales={sales}
                            loading={previewing}
                            error={previewError}
                            onConfirm={(columns) => void readSales(file, { ...sales.mapping, ...columns })}
                            onChangeFile={changeFile}
                        />
                    )}

                    {sales && !fixingColumns && (
                        <form onSubmit={calculate}>
                            <SalesSummary sales={sales} onFixColumns={() => setFixingColumns(true)} />

                            <div className="mt-10">
                                <Question
                                    title="¿Qué comisión pagás?"
                                    help="La misma para todos, por ahora. Después podés darle un plan propio a cada vendedor."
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
                                    <CategoryRates
                                        categories={sales.categories}
                                        rates={categoryRates}
                                        onChange={setCategoryRates}
                                    />

                                    <h2 id="iva" className="mt-10 text-xl font-medium tracking-tight">
                                        ¿Sobre qué importe?
                                    </h2>
                                    <p className="mt-1 text-sm text-muted">
                                        Ejemplo con una venta de <Money cents={EXAMPLE_CENTS} className="text-fg" />.
                                    </p>
                                    <div role="group" aria-labelledby="iva" className="mt-4 grid gap-3 sm:grid-cols-2">
                                        {(
                                            [
                                                ['included', 'El total', 'Con el IVA incluido.'],
                                                [
                                                    'excluded',
                                                    'El neto',
                                                    `Primero restamos el ${formatBps(ivaRateBps)} de IVA.`,
                                                ],
                                            ] as const
                                        ).map(([mode, title, text]) => (
                                            <button
                                                key={mode}
                                                type="button"
                                                aria-pressed={iva === mode}
                                                onClick={() => setIva(mode)}
                                                className="ds-choice min-w-0 p-5"
                                            >
                                                <span className="block text-lg font-medium">{title}</span>
                                                <span className="mt-1 block text-sm text-muted">{text}</span>
                                                <span className="mt-4 block text-sm wrap-anywhere">
                                                    {firstSeller} cobra{' '}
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
                            </div>

                            {serverError && (
                                <div className="mt-6">
                                    <ErrorText>{serverError}</ErrorText>
                                </div>
                            )}

                            <div className="mt-8 flex flex-wrap items-center gap-2 pb-6">
                                <Button type="submit" size="lg" disabled={!canCalculate} loading={submitting}>
                                    Calcular comisiones
                                </Button>
                                <Button variant="ghost" size="lg" disabled={submitting} onClick={changeFile}>
                                    Cambiar archivo
                                </Button>
                            </div>
                        </form>
                    )}
                </main>
            </div>
        </>
    );
}
