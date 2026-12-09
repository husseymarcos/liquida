import { Head, Link } from '@inertiajs/react';
import { useRef, useState } from 'react';
import type { CSSProperties } from 'react';

import '../../css/welcome.css';
import liquidaIcon from '../../images/liquida-icon.webp';
import {
    Badge,
    buttonClass,
    Card,
    Chip,
    Count,
    Money,
    SearchInput,
    SegmentedControl,
    Select,
} from '../components/system';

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
    { name: 'Martín Gómez', rubro: 'Hardware', sales: 312, cents: { oct: 108000000, nov: 121500000, dic: 117600000 } },
    {
        name: 'Lucía Fernández',
        rubro: 'Software',
        sales: 268,
        cents: { oct: 97350000, nov: 109800000, dic: 100800000 },
    },
    { name: 'Sofía Herrera', rubro: 'Servicios', sales: 241, cents: { oct: 79800000, nov: 86400000, dic: 82800000 } },
    { name: 'Diego Ríos', rubro: 'Hardware', sales: 196, cents: { oct: 58500000, nov: 61200000, dic: 62400000 } },
    { name: 'Valentina Paz', rubro: 'Insumos', sales: 155, cents: { oct: 36120000, nov: 40220000, dic: 30482050 } },
    { name: 'Tomás Acosta', rubro: 'Servicios', sales: 112, cents: { oct: 27045075, nov: 29000000, dic: 24550000 } },
];

const MONTHS: { value: Month; label: string; long: string; closed: boolean }[] = [
    { value: 'oct', label: 'Octubre', long: 'octubre de 2026', closed: true },
    { value: 'nov', label: 'Noviembre', long: 'noviembre de 2026', closed: true },
    { value: 'dic', label: 'Diciembre', long: 'diciembre de 2026', closed: false },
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
        q: '¿Qué pasa con una venta sin rubro?',
        a: 'Queda en una bandeja aparte hasta que le asignás un rubro o creás una regla para ese cliente.',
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
                    options={RUBROS.map((r) => ({ value: r, label: r === 'Todos' ? 'Todos los rubros' : r }))}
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
                <Badge tone="ok">Cuadra al centavo</Badge>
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
            <div className="flex h-3 gap-1">
                {shares.map((s) => (
                    <span
                        key={s.name}
                        className={`rounded-full transition-[background-color,opacity] duration-200 ${on[s.name] ? 'bg-fg' : 'bg-line'}`}
                        style={{ flex: s.share }}
                        title={`${s.name} ${s.share}%`}
                    />
                ))}
            </div>
            <p className="text-sm text-muted tabular-nums">
                {shares.filter((s) => on[s.name]).reduce((sum, s) => sum + s.share, 0)}% de la comisión de diciembre
            </p>
        </Card>
    );
}

// Cumulative commission per day, in millions: November in full, December up to day 9.
const NOVEMBER = Array.from({ length: 30 }, (_, day) => Math.round(((day + 1) / 30) * 44.8 * 10) / 10);
const DECEMBER = [1.7, 3.4, 5.1, 6.8, 8.4, 10.1, 11.7, 13.4, 15.0];
const PROJECTED = 50.2;

function ProjectionCard() {
    const x = (day: number) => (day / 30) * 300;
    const y = (millions: number) => 96 - (millions / 52) * 90;
    const line = (values: number[]) => values.map((v, i) => `${i === 0 ? 'M' : 'L'}${x(i)},${y(v)}`).join(' ');
    const today = DECEMBER.length - 1;
    return (
        <Card className="flex flex-col gap-4">
            <div className="flex items-start justify-between gap-3">
                <div>
                    <h3 className="text-lg font-medium tracking-[-0.02em]">Sabés cuánto vas a pagar</h3>
                    <p className="mt-1 text-sm text-muted">Proyección al cierre contra el mes anterior.</p>
                </div>
                <Badge tone="accent">Día 9 de 31</Badge>
            </div>
            <p className="text-3xl font-medium tracking-[-0.04em]">
                <Money cents={502358460} />
            </p>
            <svg viewBox="0 0 300 100" className="h-28 w-full overflow-visible" aria-hidden="true">
                <path
                    d={line(NOVEMBER)}
                    fill="none"
                    stroke="var(--color-subtle)"
                    strokeWidth="1.5"
                    strokeDasharray="3 4"
                />
                <path
                    d={`M${x(today)},${y(DECEMBER[today])} L${x(29)},${y(PROJECTED)}`}
                    fill="none"
                    stroke="var(--color-fg)"
                    strokeOpacity="0.35"
                    strokeWidth="2"
                    strokeDasharray="6 5"
                />
                <path d={line(DECEMBER)} fill="none" stroke="var(--color-fg)" strokeWidth="2.5" strokeLinecap="round" />
                <circle
                    cx={x(today)}
                    cy={y(DECEMBER[today])}
                    r="4.5"
                    fill="var(--color-accent)"
                    stroke="var(--color-fg)"
                    strokeWidth="1.5"
                />
            </svg>
            <div className="flex items-center justify-between text-sm">
                <span className="font-medium text-[#14684a]">+12% vs noviembre en los mismos días</span>
                <span className="text-subtle">--- noviembre</span>
            </div>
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
                    : 'Diciembre cuadra al centavo.'}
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
                <div className="mt-4 flex gap-2">
                    <button type="button" className={buttonClass('primary', 'sm')}>
                        Descargar PDF
                    </button>
                    <button type="button" className={buttonClass('secondary', 'sm')}>
                        Detalle CSV
                    </button>
                </div>
            </div>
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
                    content="Subí el export de ventas del mes y Liquida calcula la comisión de cada vendedor, cuadra el total al centavo y arma las liquidaciones."
                />
                <meta property="og:title" content="Liquida: liquidaciones de comisión para equipos de ventas" />
                <meta
                    property="og:description"
                    content="Del export de ventas a la liquidación de cada vendedor, cuadrada al centavo."
                />
            </Head>
            <header className="sticky top-0 z-20 border-b border-line/70 bg-base/80 backdrop-blur-md">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-6">
                    <Wordmark />
                    <nav className="hidden items-center gap-1 md:flex">
                        <a href="#funciones" className={buttonClass('ghost', 'sm')}>
                            Funciones
                        </a>
                        <a href="#preguntas" className={buttonClass('ghost', 'sm')}>
                            Preguntas
                        </a>
                    </nav>
                    <AuthLinks size="sm" />
                </div>
            </header>

            <section className="mx-auto max-w-6xl px-6 pt-20 pb-24 text-center">
                <div className="lp-rise flex justify-center" style={delay(0)}>
                    <Badge tone="ok">Cuadra al centavo</Badge>
                </div>
                <h1
                    className="lp-rise mx-auto mt-6 max-w-3xl text-5xl font-medium tracking-[-0.05em] text-balance sm:text-7xl"
                    style={delay(80)}
                >
                    El cierre de comisiones, en una pantalla.
                </h1>
                <p className="lp-rise mx-auto mt-5 max-w-xl text-lg text-muted" style={delay(160)}>
                    Subís el export de ventas y Liquida calcula la liquidación de cada vendedor. Probalo acá abajo:
                    cambiá el mes, buscá un vendedor, filtrá por rubro.
                </p>
                <div className="lp-rise mt-8 flex justify-center gap-3" style={delay(240)}>
                    <Link href="/register" className={buttonClass('primary', 'lg')}>
                        Crear cuenta
                        <Arrow />
                    </Link>
                    <a href="#funciones" className={buttonClass('secondary', 'lg')}>
                        Ver funciones
                    </a>
                </div>
                <div className="lp-float mt-16" style={delay(360)}>
                    <CloseScreen />
                </div>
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
                    style={{ background: 'var(--ds-gloss-dark)', boxShadow: 'var(--ds-shadow-dark)' }}
                >
                    <div>
                        <h2 className="text-3xl font-medium tracking-[-0.04em]">Cerrá enero con Liquida.</h2>
                        <p className="mt-2 text-white/60">Creá la cuenta y subí el primer export de ventas.</p>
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
