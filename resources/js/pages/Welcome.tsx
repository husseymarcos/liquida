import { Head, Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { CSSProperties } from 'react';

import '../../css/welcome.css';
import liquidaIcon from '../../images/liquida-icon.webp';
import {
    Badge,
    buttonClass,
    Card,
    Chip,
    Count,
    Gem,
    Money,
    SearchInput,
    SegmentedControl,
    Select,
} from '../components/system';
import type { Tone } from '../components/system';

/*
 * The public landing. The page is the product: a working close screen sits under the headline
 * and every feature below is a small piece you can click. The figures are demo data and each
 * month's commissions add up exactly to its total.
 */

type Month = 'oct' | 'nov' | 'dic';

interface Rep {
    name: string;
    rubro: string;
    sales: number;
    cents: Record<Month, number>;
}

const REPS: Rep[] = [
    {
        name: 'Martín Gómez',
        rubro: 'Hardware',
        sales: 312,
        cents: { oct: 108000000, nov: 121500000, dic: 117600000 },
    },
    {
        name: 'Lucía Fernández',
        rubro: 'Software',
        sales: 268,
        cents: { oct: 97350000, nov: 109800000, dic: 100800000 },
    },
    {
        name: 'Sofía Herrera',
        rubro: 'Servicios',
        sales: 241,
        cents: { oct: 79800000, nov: 86400000, dic: 82800000 },
    },
    {
        name: 'Diego Ríos',
        rubro: 'Hardware',
        sales: 196,
        cents: { oct: 58500000, nov: 61200000, dic: 62400000 },
    },
    {
        name: 'Valentina Paz',
        rubro: 'Insumos',
        sales: 155,
        cents: { oct: 36120000, nov: 40220000, dic: 30482050 },
    },
    {
        name: 'Tomás Acosta',
        rubro: 'Servicios',
        sales: 112,
        cents: { oct: 27045075, nov: 29000000, dic: 24550000 },
    },
];

const MONTHS: { value: Month; label: string; long: string; closed: boolean }[] = [
    { value: 'oct', label: 'Octubre', long: 'octubre de 2026', closed: true },
    {
        value: 'nov',
        label: 'Noviembre',
        long: 'noviembre de 2026',
        closed: true,
    },
    {
        value: 'dic',
        label: 'Diciembre',
        long: 'diciembre de 2026',
        closed: false,
    },
];

const totalFor = (month: Month) => REPS.reduce((sum, rep) => sum + rep.cents[month], 0);

const FAQ = [
    {
        q: '¿Qué archivos acepta Liquida?',
        a: 'Exports CSV de ventas o transferencias de tu ERP. La plantilla de columnas queda guardada para el mes siguiente.',
    },
    {
        q: '¿Qué recibe cada vendedor?',
        a: 'Su liquidación en PDF y el detalle línea por línea en CSV, con cada venta y su comisión.',
    },
    {
        q: '¿Puedo cambiar el plan de comisión?',
        a: 'Sí. Un plan nuevo nunca cambia los períodos que ya cerraste.',
    },
    {
        q: '¿Cuánto cuesta?',
        a: 'Nada. Liquida es gratis y no te pide tarjeta para empezar.',
    },
    {
        q: '¿Qué pasa con una venta sin rubro?',
        a: 'Queda en una bandeja aparte hasta que le asignás un rubro o creás una regla para ese cliente.',
    },
];

const STEPS = [
    {
        title: 'Subís el export',
        body: 'El CSV de ventas o transferencias de tu ERP, tal como sale. Las columnas se mapean una vez.',
        detail: 'ventas-diciembre.csv · 1.284 filas',
    },
    {
        title: 'Revisás lo que falta',
        body: 'Liquida aplica el plan de cada vendedor y separa las ventas sin rubro antes de calcular.',
        detail: '2 ventas sin rubro · 6 vendedores',
    },
    {
        title: 'Cerrás y compartís',
        body: 'El período queda congelado. Cada vendedor recibe su PDF, su CSV y un link propio.',
        detail: 'diciembre de 2026 · cerrado',
    },
];

function Wordmark() {
    return (
        <Link href="/" className="flex items-center gap-2">
            <img src={liquidaIcon} alt="" className="h-8 w-8 drop-shadow-sm" />
            <span className="text-[19px] font-bold tracking-[-0.04em] text-fg">liquida.</span>
        </Link>
    );
}

function AuthLinks({ size = 'md' }: { size?: 'sm' | 'md' }) {
    return (
        <div className="flex items-center gap-2">
            <Link href="/login" className={buttonClass('ghost', size)}>
                Ingresar
            </Link>
            <Link href="/register" className={buttonClass('primary', size)}>
                Crear cuenta
            </Link>
        </div>
    );
}

function Arrow() {
    return (
        <svg
            viewBox="0 0 16 16"
            width="14"
            height="14"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.8}
            aria-hidden="true"
        >
            <path d="M3 8h9M8.5 4l4 4-4 4" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    );
}

/** Style for a staggered entrance. */
function delay(ms: number): CSSProperties {
    return { '--d': `${ms}ms` } as CSSProperties;
}

const RUBROS = ['Todos', 'Hardware', 'Software', 'Servicios', 'Insumos'] as const;
type Rubro = (typeof RUBROS)[number];

function CloseScreen() {
    const [month, setMonth] = useState<Month>('dic');
    const [rubro, setRubro] = useState<Rubro>('Todos');
    const [query, setQuery] = useState('');
    const info = MONTHS.find((m) => m.value === month)!;
    const total = totalFor(month);
    const top = Math.max(...REPS.map((rep) => rep.cents[month]));
    const rows = REPS.filter(
        (rep) =>
            (rubro === 'Todos' || rep.rubro === rubro) && rep.name.toLowerCase().includes(query.trim().toLowerCase()),
    );

    return (
        <div className="ds-card p-0! text-left">
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-4">
                <div className="flex items-center gap-3">
                    <p className="font-medium first-letter:uppercase">{info.long}</p>
                    {info.closed ? <Badge tone="neutral">Cerrado</Badge> : <Badge tone="accent">Abierto</Badge>}
                </div>
                <SegmentedControl
                    label="Período"
                    value={month}
                    onChange={setMonth}
                    segments={MONTHS.map((m) => ({ value: m.value, label: m.label }))}
                />
            </div>

            <div className="grid gap-px bg-line sm:grid-cols-3">
                <div className="bg-surface px-5 py-5">
                    <p className="text-sm text-muted">Total a liquidar</p>
                    <p className="mt-2 text-3xl font-medium tracking-[-0.04em]">
                        <Money cents={total} />
                    </p>
                </div>
                <div className="bg-surface px-5 py-5">
                    <p className="text-sm text-muted">Vendedores</p>
                    <p className="mt-2 text-3xl font-medium tracking-[-0.04em]">{REPS.length}</p>
                </div>
                <div className="bg-surface px-5 py-5">
                    <p className="text-sm text-muted">Ventas del export</p>
                    <p className="mt-2 text-3xl font-medium tracking-[-0.04em] tabular-nums">
                        {REPS.reduce((sum, rep) => sum + rep.sales, 0).toLocaleString('es-AR')}
                    </p>
                </div>
            </div>

            <div className="flex flex-wrap items-center gap-3 border-y border-line px-5 py-3">
                <SearchInput
                    className="w-full sm:w-64"
                    placeholder="Buscar vendedor"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                />
                <Select
                    label="Rubro"
                    value={rubro}
                    onChange={setRubro}
                    options={RUBROS.map((r) => ({
                        value: r,
                        label: r === 'Todos' ? 'Todos los rubros' : r,
                    }))}
                />
            </div>

            <table className="w-full text-sm">
                <thead className="text-left text-xs text-muted">
                    <tr>
                        <th className="px-5 py-3 font-medium">Vendedor</th>
                        <th className="hidden px-5 py-3 font-medium sm:table-cell">Rubro</th>
                        <th className="hidden px-5 py-3 font-medium md:table-cell">Ventas</th>
                        <th className="px-5 py-3 text-right font-medium">Comisión</th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map((rep) => (
                        <tr key={rep.name} className="lp-row border-t border-line">
                            <td className="px-5 py-3 font-medium">{rep.name}</td>
                            <td className="hidden px-5 py-3 text-muted sm:table-cell">{rep.rubro}</td>
                            <td className="hidden px-5 py-3 md:table-cell">
                                <div className="flex items-center gap-3">
                                    <span className="w-8 text-muted tabular-nums">{rep.sales}</span>
                                    <span className="h-1.5 w-28 overflow-hidden rounded-full bg-base">
                                        <span
                                            className="block h-full rounded-full bg-fg transition-[width] duration-500 ease-out"
                                            style={{ width: `${(rep.cents[month] / top) * 100}%` }}
                                        />
                                    </span>
                                </div>
                            </td>
                            <td className="px-5 py-3 text-right font-medium">
                                <Money cents={rep.cents[month]} />
                            </td>
                        </tr>
                    ))}
                    {rows.length === 0 && (
                        <tr className="border-t border-line">
                            <td colSpan={4} className="px-5 py-8 text-center text-muted">
                                Ningún vendedor coincide con la búsqueda.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>

            <div className="flex flex-wrap items-center justify-between gap-3 rounded-b-[24px] border-t border-line bg-base/60 px-5 py-4">
                <p className="text-sm text-muted">
                    Suma de liquidaciones <Money cents={total} className="font-medium text-fg" /> · export{' '}
                    <Money cents={total} className="font-medium text-fg" />
                </p>
                <Badge tone="ok">Coincide con el export</Badge>
            </div>
        </div>
    );
}

function RubroCard() {
    const shares = [
        { name: 'Hardware', share: 40 },
        { name: 'Software', share: 28 },
        { name: 'Servicios', share: 19 },
        { name: 'Insumos', share: 13 },
    ];
    const [on, setOn] = useState<Record<string, boolean>>({
        Hardware: true,
        Software: true,
        Servicios: false,
        Insumos: false,
    });
    return (
        <Card className="flex flex-col gap-5">
            <div>
                <h3 className="text-lg font-medium tracking-[-0.02em]">Cada rubro paga lo suyo</h3>
                <p className="mt-1 text-sm text-muted">Reglas por cliente o descripción clasifican cada venta.</p>
            </div>
            <div className="flex flex-wrap gap-2">
                {shares.map((s) => (
                    <Chip key={s.name} pressed={on[s.name]} onPressedChange={(v) => setOn({ ...on, [s.name]: v })}>
                        {s.name}
                    </Chip>
                ))}
            </div>
            <div className="flex h-4 gap-1">
                {shares.map((s) => (
                    <span
                        key={s.name}
                        className={`rounded-full transition-[background-color,opacity] duration-200 ${on[s.name] ? 'bg-fg' : 'bg-line'}`}
                        style={{ flex: s.share }}
                        title={`${s.name} ${s.share}%`}
                    />
                ))}
            </div>
            <div className="mt-auto">
                <p className="text-3xl font-medium tracking-[-0.04em] tabular-nums">
                    {shares.filter((s) => on[s.name]).reduce((sum, s) => sum + s.share, 0)}%
                </p>
                <p className="mt-1 text-sm text-muted">de la comisión de diciembre sale de los rubros elegidos</p>
            </div>
        </Card>
    );
}

const DAYS_DEC = 31;
const TODAY = 9;

/** Relative sales by day of the month: quiet weekends, a push in the last days. `firstWeekday` 0 is Sunday. */
function dayWeights(days: number, firstWeekday: number) {
    return Array.from({ length: days }, (_, i) => {
        const weekday = (firstWeekday + i) % 7;
        const base = weekday === 0 ? 0.15 : weekday === 6 ? 0.45 : 1 + ((i * 7) % 5) * 0.08;
        return i >= days - 4 ? base * 1.6 : base;
    });
}

/** Cumulative integer cents that land exactly on `total` on the last day. */
function cumulative(total: number, weights: number[]) {
    const sum = weights.reduce((a, b) => a + b, 0);
    let run = 0;
    return weights.map((w) => {
        run += w;
        return Math.round((total * run) / sum);
    });
}

// November 2026 starts on a Sunday, December on a Tuesday.
const NOV_CUM = cumulative(totalFor('nov'), dayWeights(30, 0));
const PROJECTED_CENTS = 502358460;
const DEC_WEIGHTS = dayWeights(DAYS_DEC, 2);
const DEC_SHAPE = cumulative(PROJECTED_CENTS, DEC_WEIGHTS);
// Running 12% ahead of November on the same days, then projected along December's own calendar.
const DEC_ACTUAL = DEC_SHAPE.slice(0, TODAY).map((_, i) =>
    Math.round((NOV_CUM[TODAY - 1] * 1.12 * DEC_SHAPE[i]) / DEC_SHAPE[TODAY - 1]),
);
const DEC_PROJECTED = DEC_SHAPE.map((cents, i) => {
    if (i < TODAY) return DEC_ACTUAL[i];
    const done = DEC_ACTUAL[TODAY - 1];
    return Math.round(
        done + ((cents - DEC_SHAPE[TODAY - 1]) * (PROJECTED_CENTS - done)) / (PROJECTED_CENTS - DEC_SHAPE[TODAY - 1]),
    );
});
const SAME_DAYS_GAIN = Math.round((DEC_ACTUAL[TODAY - 1] / NOV_CUM[TODAY - 1] - 1) * 100);

function millions(cents: number) {
    return `$ ${(cents / 100_000_000).toLocaleString('es-AR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} M`;
}

const chartX = (day: number) => ((day - 1) / (DAYS_DEC - 1)) * 100;
const chartY = (cents: number) => 100 - (cents / (PROJECTED_CENTS * 1.12)) * 100;

function Marker({ day, cents, tone, live }: { day: number; cents: number; tone: Tone; live?: boolean }) {
    return (
        <span
            className="lp-fade absolute flex -translate-x-1/2 -translate-y-1/2"
            style={{ left: `${chartX(day)}%`, top: `${chartY(cents)}%` }}
        >
            <Gem tone={tone} live={live} />
        </span>
    );
}

function ProjectionCard() {
    const [hover, setHover] = useState<number | null>(null);
    const [seen, setSeen] = useState(false);
    const chart = useRef<HTMLDivElement>(null);
    useEffect(() => {
        const node = chart.current;
        if (!node) return;
        const observer = new IntersectionObserver(
            ([entry]) => {
                if (entry.isIntersecting) {
                    setSeen(true);
                    observer.disconnect();
                }
            },
            { threshold: 0.4 },
        );
        observer.observe(node);
        return () => observer.disconnect();
    }, []);
    const px = chartX;
    const py = chartY;
    const path = (values: number[], from = 0) =>
        values
            .slice(from)
            .map((v, i) => `${i === 0 ? 'M' : 'L'}${px(from + i + 1)},${py(v)}`)
            .join(' ');
    // The band widens from today to ±6% at the close.
    const spread = (day: number) => ((day - TODAY) / (DAYS_DEC - TODAY)) * 0.06;
    const band = [
        ...DEC_PROJECTED.slice(TODAY - 1).map(
            (v, i) => `${i === 0 ? 'M' : 'L'}${px(TODAY + i)},${py(v * (1 + spread(TODAY + i)))}`,
        ),
        ...DEC_PROJECTED.slice(TODAY - 1)
            .map((v, i) => `L${px(TODAY + i)},${py(v * (1 - spread(TODAY + i)))}`)
            .reverse(),
        'Z',
    ].join(' ');
    const area = `${path(DEC_ACTUAL)} L${px(TODAY)},100 L${px(1)},100 Z`;

    const scrub = (clientX: number) => {
        const box = chart.current?.getBoundingClientRect();
        if (!box) return;
        const ratio = Math.min(1, Math.max(0, (clientX - box.left) / box.width));
        setHover(Math.round(ratio * (DAYS_DEC - 1)) + 1);
    };
    const day = hover ?? TODAY;
    const dec = DEC_PROJECTED[day - 1];
    const nov = NOV_CUM[Math.min(day, 30) - 1];

    return (
        <Card className="flex flex-col gap-5">
            <div className="flex items-start justify-between gap-3">
                <div>
                    <h3 className="text-lg font-medium tracking-[-0.02em]">Sabés cuánto vas a pagar</h3>
                    <p className="mt-1 text-sm text-muted">Al día {TODAY}, Liquida ya proyecta el cierre del mes.</p>
                </div>
                <Badge tone="accent">
                    Día {TODAY} de {DAYS_DEC}
                </Badge>
            </div>

            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <p className="text-sm text-muted">Cierre proyectado</p>
                    <p className="mt-2 text-3xl font-medium tracking-[-0.04em]">
                        <Money cents={PROJECTED_CENTS} />
                    </p>
                </div>
                <Badge tone="ok">+{SAME_DAYS_GAIN}% vs noviembre</Badge>
            </div>

            <div
                ref={chart}
                className={`lp-chart relative h-44 touch-pan-y select-none ${seen ? 'is-seen' : ''}`}
                onPointerMove={(e) => scrub(e.clientX)}
                onPointerDown={(e) => scrub(e.clientX)}
                onPointerLeave={() => setHover(null)}
                role="img"
                aria-label={`Diciembre lleva ${millions(DEC_ACTUAL[TODAY - 1])} al día ${TODAY}, ${SAME_DAYS_GAIN}% más que noviembre en los mismos días. Proyección al cierre: ${millions(PROJECTED_CENTS)}.`}
            >
                <svg
                    viewBox="0 0 100 100"
                    preserveAspectRatio="none"
                    className="absolute inset-0 h-full w-full overflow-visible"
                >
                    {[25, 50, 75].map((y) => (
                        <line
                            key={y}
                            x1="0"
                            x2="100"
                            y1={y}
                            y2={y}
                            stroke="var(--color-line)"
                            strokeDasharray="2 3"
                            vectorEffect="non-scaling-stroke"
                        />
                    ))}
                    <path d={band} fill="var(--color-accent)" fillOpacity="0.16" className="lp-fade" />
                    <path
                        d={path(NOV_CUM)}
                        fill="none"
                        stroke="var(--color-subtle)"
                        strokeWidth="1.5"
                        strokeDasharray="3 4"
                        vectorEffect="non-scaling-stroke"
                    />
                    <path d={area} fill="var(--color-accent)" fillOpacity="0.25" className="lp-fade" />
                    <path
                        d={path(DEC_PROJECTED, TODAY - 1)}
                        fill="none"
                        stroke="var(--color-fg)"
                        strokeOpacity="0.4"
                        strokeWidth="2"
                        strokeDasharray="5 5"
                        vectorEffect="non-scaling-stroke"
                        className="lp-fade"
                    />
                    <path
                        d={path(DEC_ACTUAL)}
                        fill="none"
                        stroke="var(--color-fg)"
                        strokeWidth="2.5"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        vectorEffect="non-scaling-stroke"
                        className="lp-draw"
                    />
                    {hover !== null && (
                        <line
                            x1={px(day)}
                            x2={px(day)}
                            y1="0"
                            y2="100"
                            stroke="var(--color-fg)"
                            strokeOpacity="0.2"
                            vectorEffect="non-scaling-stroke"
                        />
                    )}
                </svg>

                <Marker day={TODAY} cents={DEC_ACTUAL[TODAY - 1]} tone="accent" live />
                <Marker day={DAYS_DEC} cents={PROJECTED_CENTS} tone="neutral" />
                <span
                    className="lp-fade absolute -translate-y-full pb-2 text-xs font-medium whitespace-nowrap tabular-nums"
                    style={{ right: 0, top: `${py(PROJECTED_CENTS)}%` }}
                >
                    {millions(PROJECTED_CENTS)}
                </span>
                {hover !== null && <Marker day={day} cents={dec} tone="accent" />}
            </div>

            <p className="text-sm text-muted tabular-nums" aria-live="polite">
                {hover === null ? (
                    <>— diciembre · ┄ noviembre {millions(NOV_CUM[29])}</>
                ) : (
                    <>
                        Día {day}
                        {day > TODAY ? ' (proyectado)' : ''}:{' '}
                        <span className="font-medium text-fg">diciembre {millions(dec)}</span>
                        {day <= 30 && ` · noviembre ${millions(nov)}`}
                    </>
                )}
            </p>
        </Card>
    );
}

function TrayCard() {
    const [assigned, setAssigned] = useState<Record<string, string>>({
        'Kiosco Don Pedro': '',
        'Almacén La Esquina': '',
    });
    const pending = Object.values(assigned).filter((v) => !v).length;
    const list = useRef<HTMLUListElement>(null);
    const status = useRef<HTMLParagraphElement>(null);

    // The chosen row's select turns into a badge, so focus moves on to the next pending row, or the status line.
    const assign = (client: string, rubro: string) => {
        setAssigned({ ...assigned, [client]: rubro });
        requestAnimationFrame(() => {
            const next = list.current?.querySelector<HTMLElement>('[role=combobox]') ?? status.current;
            next?.focus();
        });
    };

    return (
        <Card className="flex flex-col gap-4">
            <div className="flex items-start justify-between gap-3">
                <div>
                    <h3 className="text-lg font-medium tracking-[-0.02em]">Nada se escapa antes de pagar</h3>
                    <p className="mt-1 text-sm text-muted">Una venta sin rubro espera en su bandeja.</p>
                </div>
                {pending > 0 ? <Count tone="dark">{pending}</Count> : <Badge tone="ok">Al día</Badge>}
            </div>
            <ul ref={list} className="flex flex-col gap-2">
                {Object.entries(assigned).map(([client, value]) => (
                    <li key={client} className="flex items-center justify-between gap-3 rounded-2xl bg-base px-3 py-2">
                        <span className="min-w-0 truncate text-sm font-medium">{client}</span>
                        {value ? (
                            <Badge tone="ok">{value}</Badge>
                        ) : (
                            <Select
                                label={`Rubro de ${client}`}
                                value={'' as string}
                                onChange={(v) => assign(client, v)}
                                options={[
                                    { value: '', label: 'Elegir rubro' },
                                    { value: 'Insumos', label: 'Insumos' },
                                    { value: 'Servicios', label: 'Servicios' },
                                ]}
                            />
                        )}
                    </li>
                ))}
            </ul>
            <p ref={status} tabIndex={-1} aria-live="polite" className="text-sm text-muted outline-none">
                {pending > 0
                    ? `${pending} ${pending === 1 ? 'venta' : 'ventas'} sin rubro`
                    : 'Diciembre está listo para cerrar.'}
            </p>
        </Card>
    );
}

function PortalCard() {
    const martin = REPS[0];
    return (
        <Card className="flex flex-col gap-4">
            <div>
                <h3 className="text-lg font-medium tracking-[-0.02em]">Cada vendedor ve la suya</h3>
                <p className="mt-1 text-sm text-muted">Un link propio, solo lectura, con PDF y detalle en CSV.</p>
            </div>
            <div className="rounded-[20px] bg-base p-4">
                <p className="text-sm text-muted">¡Hola, Martín!</p>
                <p className="text-sm">Tu liquidación de diciembre</p>
                <p className="mt-3 text-3xl font-medium tracking-[-0.04em]">
                    <Money cents={martin.cents.dic} />
                </p>
                <div className="mt-4 flex flex-wrap gap-2">
                    <a href="/demo/liquidacion.pdf" download className={buttonClass('primary', 'sm')}>
                        Descargar PDF
                    </a>
                    <a href="/demo/auditoria.csv" download className={buttonClass('secondary', 'sm')}>
                        Detalle CSV
                    </a>
                </div>
            </div>
            <p className="text-xs text-subtle">
                Son archivos de ejemplo reales: bajalos y mirá lo que recibe un vendedor.
            </p>
        </Card>
    );
}

export default function Welcome() {
    const [open, setOpen] = useState<string | null>(FAQ[0].q);
    return (
        <div className="min-h-screen bg-base text-fg">
            <Head title="Liquidaciones de comisión para equipos de ventas">
                <meta
                    name="description"
                    content="Subí el export de ventas del mes y Liquida calcula la comisión de cada vendedor, verifica el total contra el export y arma las liquidaciones. Gratis."
                />
                <meta property="og:title" content="Liquida: liquidaciones de comisión para equipos de ventas" />
                <meta
                    property="og:description"
                    content="Del export de ventas a la liquidación de cada vendedor, verificada línea por línea."
                />
            </Head>
            <header className="sticky top-0 z-20 border-b border-line/70 bg-base/80 backdrop-blur-md">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-6">
                    <Wordmark />
                    <nav className="hidden items-center gap-1 md:flex">
                        <a href="#como-funciona" className={buttonClass('ghost', 'sm')}>
                            Cómo funciona
                        </a>
                        <a href="#funciones" className={buttonClass('ghost', 'sm')}>
                            Funciones
                        </a>
                        <a href="#preguntas" className={buttonClass('ghost', 'sm')}>
                            Preguntas
                        </a>
                        <a href="/demo/liquidacion.pdf" download className={buttonClass('ghost', 'sm')}>
                            PDF de ejemplo
                        </a>
                    </nav>
                    <AuthLinks size="sm" />
                </div>
            </header>

            <section className="mx-auto max-w-6xl px-6 pt-20 pb-24 text-center">
                <h1
                    className="lp-rise mx-auto max-w-3xl text-5xl font-medium tracking-[-0.05em] text-balance sm:text-7xl"
                    style={delay(0)}
                >
                    El cierre de comisiones, en una pantalla.
                </h1>
                <p className="lp-rise mx-auto mt-5 max-w-xl text-lg text-muted" style={delay(80)}>
                    Subís el export de ventas y Liquida calcula la liquidación de cada vendedor. Probalo acá abajo:
                    cambiá el mes, buscá un vendedor, filtrá por rubro.
                </p>
                <div className="lp-rise mt-8 flex justify-center gap-3" style={delay(160)}>
                    <Link href="/register" className={buttonClass('accent', 'lg')}>
                        Crear cuenta gratis
                        <Arrow />
                    </Link>
                    <a href="#funciones" className={buttonClass('secondary', 'lg')}>
                        Ver funciones
                    </a>
                </div>
                <div className="mt-6 flex flex-wrap justify-center gap-2">
                    <span className="lp-pop" style={delay(420)}>
                        <Badge tone="ok">Verificado contra el export</Badge>
                    </span>
                    <span className="lp-pop" style={delay(500)}>
                        <Badge tone="accent">PDF y CSV por vendedor</Badge>
                    </span>
                    <span className="lp-pop" style={delay(580)}>
                        <Badge tone="neutral">Sin tarjeta</Badge>
                    </span>
                </div>
                <div className="lp-float mt-16" style={delay(280)}>
                    <CloseScreen />
                </div>
            </section>

            <section id="como-funciona" className="mx-auto max-w-6xl scroll-mt-20 px-6 pt-12 pb-12">
                <h2 className="max-w-xl text-4xl font-medium tracking-[-0.04em] text-balance">
                    Del export al pago, en tres pasos.
                </h2>
                <ol className="mt-12 grid gap-4 md:grid-cols-3">
                    {STEPS.map((step, i) => (
                        <li key={step.title}>
                            <Card className="flex h-full flex-col gap-4">
                                <span>
                                    <Count tone="dark">{i + 1}</Count>
                                </span>
                                <div>
                                    <h3 className="text-lg font-medium tracking-[-0.02em]">{step.title}</h3>
                                    <p className="mt-1 text-sm text-muted">{step.body}</p>
                                </div>
                                <p className="mt-auto rounded-2xl bg-base px-3 py-2 text-sm text-muted">
                                    {step.detail}
                                </p>
                            </Card>
                        </li>
                    ))}
                </ol>
            </section>

            <section id="funciones" className="mx-auto max-w-6xl scroll-mt-20 px-6 py-24">
                <h2 className="max-w-xl text-4xl font-medium tracking-[-0.04em] text-balance">
                    Todo lo que hoy hacés en una planilla, verificado.
                </h2>
                <div className="mt-12 grid gap-4 md:grid-cols-2">
                    <RubroCard />
                    <ProjectionCard />
                    <TrayCard />
                    <PortalCard />
                </div>
            </section>

            <section id="preguntas" className="mx-auto max-w-3xl scroll-mt-20 px-6 py-24">
                <h2 className="text-center text-4xl font-medium tracking-[-0.04em]">Preguntas</h2>
                <div className="mt-10 flex flex-col gap-2">
                    {FAQ.map((item) => {
                        const expanded = open === item.q;
                        return (
                            <div key={item.q} className="ds-card overflow-hidden p-0!">
                                <button
                                    type="button"
                                    aria-expanded={expanded}
                                    onClick={() => setOpen(expanded ? null : item.q)}
                                    className="flex w-full items-center justify-between gap-4 px-5 py-4 text-left font-medium"
                                >
                                    {item.q}
                                    <span
                                        className={`text-muted transition-transform duration-200 ease-out ${expanded ? 'rotate-45' : ''}`}
                                        aria-hidden="true"
                                    >
                                        +
                                    </span>
                                </button>
                                <div
                                    className={`grid transition-[grid-template-rows] duration-250 ease-out ${expanded ? 'grid-rows-[1fr]' : 'grid-rows-[0fr]'}`}
                                >
                                    <p className="overflow-hidden px-5 text-muted">
                                        <span className="block pb-4">{item.a}</span>
                                    </p>
                                </div>
                            </div>
                        );
                    })}
                </div>
            </section>

            <section className="mx-auto max-w-6xl px-6 pb-24">
                <div
                    className="flex flex-col items-start gap-6 rounded-[28px] px-8 py-12 text-white sm:px-12 md:flex-row md:items-center md:justify-between"
                    style={{
                        background: 'var(--ds-gloss-dark)',
                        boxShadow: 'var(--ds-shadow-dark)',
                    }}
                >
                    <div>
                        <h2 className="text-3xl font-medium tracking-[-0.04em]">Cerrá enero con Liquida.</h2>
                        <p className="mt-2 text-white/60">Creá la cuenta gratis y subí el primer export de ventas.</p>
                    </div>
                    <Link href="/register" className={buttonClass('accent', 'lg')}>
                        Crear cuenta
                        <Arrow />
                    </Link>
                </div>
            </section>

            <footer className="mx-auto flex max-w-6xl items-center justify-between px-6 pb-12 text-sm text-subtle">
                <Wordmark />
                <span>© 2026 Liquida</span>
            </footer>
        </div>
    );
}
