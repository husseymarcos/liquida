import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import '../../css/welcome.css';
import liquidaIcon from '../../images/liquida-icon.webp';
import DitherSea from '../components/DitherSea';
import { Badge, buttonClass, Money } from '../components/system';

const LINES = [
    {
        client: 'Constructora Andes',
        ref: 'FC-A-10247',
        day: 2,
        rubro: 'Hardware',
        gross: 318000000,
        bps: 400,
        promo: 0,
    },
    { client: 'Clínica del Lago', ref: 'FC-A-10266', day: 5, rubro: 'Software', gross: 224000000, bps: 600, promo: 0 },
    { client: 'Logística Ríos', ref: 'FC-A-10295', day: 9, rubro: 'Hardware', gross: 276000000, bps: 400, promo: 100 },
    { client: 'Estudio Pampa', ref: 'FC-A-10324', day: 15, rubro: 'Software', gross: 98000000, bps: 600, promo: 0 },
    { client: 'Agro Litoral', ref: 'FC-A-10339', day: 17, rubro: 'Hardware', gross: 407000000, bps: 400, promo: 0 },
];
const REST_CENTS = 53480000;
const BONUS_CENTS = 2000000;

const commission = (line: (typeof LINES)[number]) => (line.gross * (line.bps + line.promo)) / 10000;
const PAYOUT = LINES.reduce((sum, line) => sum + commission(line), REST_CENTS + BONUS_CENTS);

const STEPS = [
    {
        title: 'Subís el export',
        body: 'El CSV de ventas de tu ERP, tal como sale. Las columnas se mapean una sola vez.',
        proof: <span className="font-mono text-xs text-muted">ventas-diciembre.csv · 1.284 filas</span>,
    },
    {
        title: 'Revisás lo que falta',
        body: 'Cada vendedor cobra con su plan. Lo que no tiene rubro espera antes de sumar.',
        proof: <Badge tone="warn">2 ventas sin rubro</Badge>,
    },
    {
        title: 'Cerrás y compartís',
        body: 'El mes queda congelado. Cada vendedor abre su link, con PDF y detalle en CSV.',
        proof: <Badge tone="ok">Cuadra al centavo</Badge>,
    },
];

const FAQ = [
    {
        q: '¿Qué archivos acepta?',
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
    {
        q: '¿Cuánto cuesta?',
        a: 'Nada. Liquida es gratis y no te pide tarjeta para empezar.',
    },
];

function percent(bps: number) {
    return `${(bps / 100).toLocaleString('es-AR')} %`;
}

function Wordmark({ inverted = false }: { inverted?: boolean }) {
    return (
        <Link href="/" className="flex items-center gap-2">
            <img src={liquidaIcon} alt="" className="h-8 w-8 drop-shadow-sm" />
            <span className={`text-[19px] font-bold tracking-[-0.04em] ${inverted ? 'text-white' : 'text-fg'}`}>
                liquida.
            </span>
        </Link>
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

function Ledger() {
    const [active, setActive] = useState(2);
    const line = LINES[active];
    return (
        <div className="grid items-start gap-10 lg:grid-cols-[1fr_1.1fr] lg:gap-16">
            <div className="lg:sticky lg:top-24">
                <h2 className="text-4xl font-medium tracking-[-0.04em] text-balance sm:text-5xl">
                    «¿De dónde salió este número?»
                </h2>
                <p className="mt-4 max-w-md text-lg text-muted">
                    La pregunta de todos los meses, contestada antes de que llegue. Elegí una venta de Martín.
                </p>
                <div key={active} className="lp-swap mt-10" aria-live="polite">
                    <p className="text-sm text-muted">
                        <Money cents={line.gross} /> × {percent(line.bps + line.promo)}
                    </p>
                    <p className="mt-1 text-5xl font-medium tracking-[-0.04em] sm:text-6xl">
                        <Money cents={commission(line)} />
                    </p>
                    <p className="mt-3 text-sm text-muted">
                        {line.promo > 0
                            ? `${percent(line.bps)} del plan para ${line.rubro} más ${percent(line.promo)} de promo con tarjeta, solo el 9 de diciembre.`
                            : `${percent(line.bps)}: la tasa de ${line.rubro} en el plan vigente desde diciembre.`}
                    </p>
                </div>
            </div>
            <div className="ds-card overflow-hidden">
                <div className="flex items-end justify-between gap-4 px-5 pt-5 pb-6 sm:px-6">
                    <div>
                        <p className="font-medium">Martín Gómez</p>
                        <p className="text-sm text-muted">Liquidación de diciembre</p>
                    </div>
                    <Badge tone="ok">Verificado</Badge>
                </div>
                {LINES.map((item, i) => (
                    <button
                        key={item.ref}
                        type="button"
                        aria-pressed={i === active}
                        onClick={() => setActive(i)}
                        className="lp-line flex w-full items-center justify-between gap-4 border-t border-line px-5 py-4 text-left sm:px-6"
                    >
                        <span className="min-w-0">
                            <span className="block truncate font-medium">{item.client}</span>
                            <span className="font-mono text-xs text-muted">
                                {item.ref} · {String(item.day).padStart(2, '0')}/12
                            </span>
                        </span>
                        <Money cents={commission(item)} className="shrink-0 font-medium" />
                    </button>
                ))}
                <div className="flex justify-between gap-4 border-t border-line px-5 py-3 text-sm text-muted sm:px-6">
                    <span>Otras 7 ventas</span>
                    <Money cents={REST_CENTS} />
                </div>
                <div className="flex justify-between gap-4 border-t border-line px-5 py-3 text-sm text-muted sm:px-6">
                    <span>Premio por superar el objetivo</span>
                    <Money cents={BONUS_CENTS} />
                </div>
                <div className="flex flex-wrap items-center justify-between gap-4 border-t border-line bg-base/60 px-5 py-5 sm:px-6">
                    <Money cents={PAYOUT} className="text-3xl font-medium tracking-[-0.04em]" />
                    <div className="flex gap-2">
                        <a href="/demo/liquidacion.pdf" download className={buttonClass('primary', 'sm')}>
                            Bajar el PDF
                        </a>
                        <a href="/demo/auditoria.csv" download className={buttonClass('secondary', 'sm')}>
                            CSV
                        </a>
                    </div>
                </div>
            </div>
        </div>
    );
}

export default function Welcome() {
    return (
        <div className="min-h-screen overflow-x-clip bg-base text-fg">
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
            <section className="relative flex min-h-svh flex-col pb-40">
                <DitherSea dolphin />
                <header className="relative mx-auto flex h-20 w-full max-w-7xl items-center justify-between px-6">
                    <Wordmark inverted />
                    <div className="flex items-center gap-2">
                        <Link href="/login" className={buttonClass('secondary', 'sm')}>
                            Ingresar
                        </Link>
                    </div>
                </header>
                <div className="relative mx-auto mt-auto w-full max-w-7xl px-6 text-white">
                    <h1 className="lp-rise max-w-2xl text-5xl font-medium tracking-[-0.05em] text-balance sm:text-7xl">
                        Cada centavo, comprobado.
                    </h1>
                    <p className="lp-rise mt-5 max-w-md text-lg text-white/85 [--d:70ms]">
                        Subís las ventas del mes y Liquida arma la liquidación de cada vendedor, con la cuenta a la
                        vista.
                    </p>
                    <div className="lp-rise mt-8 flex flex-wrap gap-3 [--d:140ms]">
                        <Link href="/register" className={buttonClass('accent', 'lg')}>
                            Crear cuenta gratis
                            <Arrow />
                        </Link>
                        <a href="#cuenta" className={buttonClass('secondary', 'lg')}>
                            Ver una cuenta
                        </a>
                    </div>
                </div>
            </section>

            <section id="cuenta" className="mx-auto max-w-7xl scroll-mt-8 px-6 py-20 sm:py-28">
                <Ledger />
            </section>

            <section className="mx-auto max-w-7xl px-6 py-20 sm:py-28">
                <h2 className="max-w-2xl text-4xl font-medium tracking-[-0.04em] text-balance sm:text-5xl">
                    El cierre deja de comerte dos días.
                </h2>
                <ol className="mt-14">
                    {STEPS.map((step) => (
                        <li
                            key={step.title}
                            className="grid items-baseline gap-3 border-t border-line py-8 md:grid-cols-[1.1fr_1fr_auto] md:gap-10"
                        >
                            <h3 className="text-3xl font-medium tracking-[-0.03em]">{step.title}</h3>
                            <p className="max-w-md text-muted">{step.body}</p>
                            <div className="md:w-64 md:text-right">{step.proof}</div>
                        </li>
                    ))}
                </ol>
            </section>

            <section className="mx-auto max-w-7xl px-6 py-20 sm:py-28">
                <div className="grid gap-10 lg:grid-cols-[1fr_1.6fr] lg:gap-16">
                    <h2 className="text-4xl font-medium tracking-[-0.04em] sm:text-5xl">Preguntas</h2>
                    <div>
                        {FAQ.map((item) => (
                            <details key={item.q} name="faq" className="lp-faq border-t border-line">
                                <summary className="flex cursor-pointer items-center justify-between gap-4 py-5 text-lg font-medium">
                                    {item.q}
                                    <span aria-hidden="true" className="lp-faq__plus text-muted">
                                        +
                                    </span>
                                </summary>
                                <p className="max-w-xl pb-6 text-muted">{item.a}</p>
                            </details>
                        ))}
                    </div>
                </div>
            </section>

            <section className="relative mt-10 flex min-h-[640px] flex-col justify-end pt-52">
                <DitherSea dissolveTop />
                <div className="relative mx-auto w-full max-w-7xl px-6 pb-44 text-white">
                    <h2 className="max-w-xl text-5xl font-medium tracking-[-0.05em] text-balance sm:text-7xl">
                        Cerrá enero sin planilla.
                    </h2>
                    <Link href="/register" className={`${buttonClass('accent', 'lg')} mt-8`}>
                        Crear cuenta gratis
                        <Arrow />
                    </Link>
                </div>
            </section>
            <footer className="mx-auto flex max-w-7xl items-center justify-between px-6 pt-4 pb-28 text-sm text-muted">
                <Wordmark />
                <span>© 2026 Liquida</span>
            </footer>
        </div>
    );
}
