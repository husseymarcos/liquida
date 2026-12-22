import { Head } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import liquidaIcon from '../../images/liquida-icon.webp';
import { DayBars, PaceLine, RankBar, ShareStack } from '../components/charts';
import DitherSea from '../components/DitherSea';
import { ArrowUpRight, Eye, FileUp, More, Receipt, Users, Wave } from '../components/icons';
import {
    Badge,
    Button,
    Card,
    CelebrationSticker,
    Chip,
    Count,
    Gem,
    IconButton,
    Input,
    Kbd,
    Money,
    RemovableChip,
    SearchInput,
    SectionMenu,
    SegmentedControl,
    Select,
} from '../components/system';
import type { Tone } from '../components/system';
import { formatCents } from '../lib/format';

const NEUTRALS = [
    { name: 'base', hex: '#F4F4F5', use: 'Fondo de la app' },
    { name: 'surface', hex: '#FFFFFF', use: 'Tarjetas, menús, campos' },
    { name: 'line', hex: '#E4E4E7', use: 'Separadores' },
    { name: 'subtle', hex: '#A1A1AA', use: 'Placeholders' },
    { name: 'muted', hex: '#71717A', use: 'Texto secundario' },
    { name: 'fg', hex: '#09090B', use: 'Texto, montos, botón principal' },
];

const TONES: Array<{ tone: Tone; label: string; use: string }> = [
    { tone: 'ok', label: 'Cuadra', use: 'Verificado, cerrado' },
    { tone: 'warn', label: 'En revisión', use: 'Falta una decisión' },
    { tone: 'alert', label: 'Sin rubro', use: 'Bloquea el cierre' },
    { tone: 'accent', label: 'Abierto', use: 'Marca, período en curso' },
    { tone: 'neutral', label: 'Borrador', use: 'Sin estado' },
];

const TYPE = [
    { name: 'Monto héroe', className: 'text-6xl font-medium tracking-[-0.04em]', sample: <Money cents={418632050} /> },
    { name: 'Título', className: 'text-3xl font-semibold tracking-[-0.03em]', sample: 'Liquidaciones de diciembre' },
    { name: 'Título de tarjeta', className: 'text-lg font-medium tracking-[-0.01em]', sample: 'Comisión por rubro' },
    { name: 'Cuerpo', className: 'text-sm', sample: 'Subí el export de ventas del mes.' },
    { name: 'Secundario', className: 'text-xs text-muted', sample: 'Total a liquidar · diciembre de 2026' },
    { name: 'Mono', className: 'font-mono text-xs', sample: 'ventas_dic.csv · 1.284 filas' },
];

const RUBROS = [
    { value: 'all', label: 'Todos los rubros' },
    { value: 'hardware', label: 'Hardware' },
    { value: 'software', label: 'Software' },
    { value: 'servicios', label: 'Servicios' },
    { value: 'insumos', label: 'Insumos' },
] as const;

const ESTADOS = [
    { value: 'open', label: 'Abierto', tone: 'accent' },
    { value: 'calculated', label: 'Calculado', tone: 'warn' },
    { value: 'closed', label: 'Cerrado', tone: 'ok' },
] as const;

const DAILY = [320000, 280000, 560000, 510000, 1410000, 190000, 210000, ...Array.from({ length: 23 }, () => 0)];
const DAILY_BEFORE = Array.from({ length: 30 }, (_, day) => 180000 + (day % 5) * 60000);

function Row({ name, note, children }: { name: string; note?: string; children: ReactNode }) {
    return (
        <div className="grid gap-5 border-t border-line py-9 lg:grid-cols-[200px_minmax(0,1fr)_minmax(0,1fr)] lg:gap-8">
            <div>
                <h2 className="text-sm font-semibold">{name}</h2>
                {note && <p className="mt-1 text-xs leading-relaxed text-muted">{note}</p>}
            </div>
            <div className="flex flex-col items-start gap-3.5 py-1">{children}</div>
            <div className="ds-card flex flex-col items-start gap-3.5 p-6">{children}</div>
        </div>
    );
}

function Wide({ name, note, children }: { name: string; note?: string; children: ReactNode }) {
    return (
        <section className="grid gap-5 border-t border-line py-9 lg:grid-cols-[200px_minmax(0,1fr)] lg:gap-8">
            <div>
                <h2 className="text-sm font-semibold">{name}</h2>
                {note && <p className="mt-1 text-xs leading-relaxed text-muted">{note}</p>}
            </div>
            {children}
        </section>
    );
}

function Line({ children }: { children: ReactNode }) {
    return <div className="flex flex-wrap items-center gap-2.5">{children}</div>;
}

function LoadButton() {
    const [loading, setLoading] = useState(false);
    return (
        <Button
            variant="secondary"
            loading={loading}
            onClick={() => {
                setLoading(true);
                setTimeout(() => setLoading(false), 1600);
            }}
        >
            Calcular período
        </Button>
    );
}

function Filters() {
    const [on, setOn] = useState<Record<string, boolean>>({ Hardware: true, Software: false, Servicios: false });
    const [terms, setTerms] = useState(['Martín Gómez', 'diciembre']);
    return (
        <>
            <Line>
                {Object.keys(on).map((name) => (
                    <Chip
                        key={name}
                        pressed={on[name]}
                        onPressedChange={(pressed) => setOn({ ...on, [name]: pressed })}
                    >
                        {name}
                    </Chip>
                ))}
            </Line>
            <Line>
                {terms.map((term) => (
                    <RemovableChip key={term} onRemove={() => setTerms(terms.filter((t) => t !== term))}>
                        {term}
                    </RemovableChip>
                ))}
                {terms.length === 0 && (
                    <Button variant="ghost" size="sm" onClick={() => setTerms(['Martín Gómez', 'diciembre'])}>
                        Restaurar
                    </Button>
                )}
            </Line>
        </>
    );
}

function Keys() {
    const [down, setDown] = useState<string | null>(null);
    useEffect(() => {
        const press = (event: KeyboardEvent) => setDown(event.key);
        const release = () => setDown(null);
        window.addEventListener('keydown', press);
        window.addEventListener('keyup', release);
        return () => {
            window.removeEventListener('keydown', press);
            window.removeEventListener('keyup', release);
        };
    }, []);
    return (
        <Line>
            <Count>3</Count>
            <Count tone="dark">16</Count>
            <Count tone="accent">99+</Count>
            <Kbd pressed={down === '/'}>/</Kbd>
            <Kbd pressed={down === 'Escape'}>Esc</Kbd>
            <Kbd pressed={down === 'Enter'}>Enter</Kbd>
            <Kbd pressed={down === 'k' || down === 'K'}>K</Kbd>
        </Line>
    );
}

function Segments() {
    const [month, setMonth] = useState<'oct' | 'nov' | 'dic'>('dic');
    const [state, setState] = useState<'open' | 'review' | 'closed' | 'all'>('open');
    return (
        <>
            <SegmentedControl
                label="Período"
                value={month}
                onChange={setMonth}
                segments={[
                    { value: 'oct', label: 'Octubre' },
                    { value: 'nov', label: 'Noviembre' },
                    { value: 'dic', label: 'Diciembre' },
                ]}
            />
            <SegmentedControl
                label="Estado"
                value={state}
                onChange={setState}
                segments={[
                    { value: 'open', label: 'Abiertos', count: 3 },
                    { value: 'review', label: 'En revisión', count: 2 },
                    { value: 'closed', label: 'Cerrados' },
                    { value: 'all', label: 'Todos' },
                ]}
            />
        </>
    );
}

function Badges() {
    return (
        <>
            <Line>
                {TONES.map(({ tone, label }) => (
                    <Badge key={tone} tone={tone}>
                        {label}
                    </Badge>
                ))}
            </Line>
            <Line>
                <Badge tone="ok">Cuadra al centavo</Badge>
                <Badge tone="alert">2 ventas sin rubro</Badge>
            </Line>
        </>
    );
}

function Fields() {
    const [rubro, setRubro] = useState<(typeof RUBROS)[number]['value']>('all');
    const [estado, setEstado] = useState<(typeof ESTADOS)[number]['value']>('open');
    return (
        <>
            <SearchInput placeholder="Buscar vendedor" shortcut="/" className="w-72 max-w-full" />
            <Line>
                <Select label="Rubro" options={[...RUBROS]} value={rubro} onChange={setRubro} className="w-48" />
                <Select label="Estado" options={[...ESTADOS]} value={estado} onChange={setEstado} className="w-40" />
            </Line>
            <Line>
                <Input placeholder="Nombre del plan" className="w-52" />
                <Select
                    label="Deshabilitado"
                    options={[...RUBROS]}
                    value="all"
                    onChange={() => {}}
                    disabled
                    className="w-44"
                />
            </Line>
        </>
    );
}

export default function DesignSystem() {
    return (
        <>
            <Head title="Design system · liquida." />
            <div className="min-h-screen bg-base px-5 py-12 text-fg sm:px-10">
                <div className="mx-auto max-w-[1280px]">
                    <header className="flex items-center gap-4 pb-10">
                        <img src={liquidaIcon} alt="" className="h-11 w-11 rounded-full" />
                        <div>
                            <h1 className="text-2xl font-semibold tracking-[-0.03em]">Liquida UI</h1>
                            <p className="text-sm text-muted">
                                Cada componente sobre el fondo (izquierda) y sobre una tarjeta (derecha).
                            </p>
                        </div>
                    </header>

                    <Wide name="Color" note="Grises neutros y un solo acento. El color de estado vive en las gemas.">
                        <div className="flex flex-col gap-4">
                            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-6">
                                {NEUTRALS.map((color) => (
                                    <div key={color.name} className="ds-card overflow-hidden">
                                        <div
                                            className="h-14 border-b border-line"
                                            style={{ backgroundColor: color.hex }}
                                        />
                                        <div className="px-3.5 py-3">
                                            <p className="text-sm font-semibold">{color.name}</p>
                                            <p className="font-mono text-[11px] text-muted">{color.hex}</p>
                                            <p className="mt-1 text-xs text-muted">{color.use}</p>
                                        </div>
                                    </div>
                                ))}
                            </div>
                            <div className="ds-card flex flex-wrap items-center gap-x-8 gap-y-4 px-5 py-4">
                                <div className="flex items-center gap-3">
                                    <span className="ds-gloss-accent h-9 w-9 rounded-full" />
                                    <div>
                                        <p className="text-sm font-semibold">accent</p>
                                        <p className="font-mono text-[11px] text-muted">
                                            #5BDCF0 · el único color de marca
                                        </p>
                                    </div>
                                </div>
                                {TONES.filter((t) => t.tone !== 'accent').map(({ tone, use }) => (
                                    <div key={tone} className="flex items-center gap-2.5">
                                        <Gem tone={tone} />
                                        <div>
                                            <p className="text-sm font-semibold">{tone}</p>
                                            <p className="text-xs text-muted">{use}</p>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </Wide>

                    <Wide name="Tipografía" note="Geist y Geist Mono. Cifras tabulares en todos los montos.">
                        <div className="ds-card divide-y divide-line px-6">
                            {TYPE.map((row) => (
                                <div
                                    key={row.name}
                                    className="flex flex-wrap items-baseline justify-between gap-4 py-4"
                                >
                                    <p className={row.className}>{row.sample}</p>
                                    <p className="font-mono text-[11px] text-subtle">{row.name}</p>
                                </div>
                            ))}
                        </div>
                    </Wide>

                    <Row
                        name="Button"
                        note="primary, secondary, accent, danger, ghost. Brillo arriba, sombra táctil, se hunde al presionar."
                    >
                        <Line>
                            <Button trailing={<ArrowUpRight className="h-4 w-4" />}>Crear cuenta</Button>
                            <Button variant="secondary" icon={<FileUp className="h-4 w-4" />}>
                                Importar
                            </Button>
                            <Button variant="accent">Cerrar período</Button>
                        </Line>
                        <Line>
                            <Button variant="danger">Eliminar</Button>
                            <Button variant="ghost">Cancelar</Button>
                            <Button disabled>Deshabilitado</Button>
                        </Line>
                        <Line>
                            <Button loading>Guardar</Button>
                            <LoadButton />
                        </Line>
                        <Line>
                            <Button size="sm">Chico</Button>
                            <Button size="sm" variant="secondary">
                                Chico
                            </Button>
                            <Button
                                size="lg"
                                variant="accent"
                                trailing={<ArrowUpRight className="h-[18px] w-[18px]" />}
                            >
                                Grande
                            </Button>
                        </Line>
                    </Row>

                    <Row name="IconButton" note="Redondos y brillantes; el ícono rebota al pasar el mouse.">
                        <Line>
                            <IconButton label="Más">
                                <More />
                            </IconButton>
                            <IconButton label="Mostrar montos" variant="primary">
                                <Eye />
                            </IconButton>
                            <IconButton label="Vendedores" variant="ghost">
                                <Users />
                            </IconButton>
                            <IconButton label="Ver liquidaciones" variant="accent">
                                <Receipt />
                            </IconButton>
                            <IconButton label="Más" size="sm">
                                <More />
                            </IconButton>
                            <IconButton label="Deshabilitado" disabled>
                                <Eye />
                            </IconButton>
                            <IconButton label="Todos los períodos" variant="accent" size="lg">
                                <ArrowUpRight />
                            </IconButton>
                        </Line>
                    </Row>

                    <Row
                        name="Badge"
                        note="Píldora glossy del color del estado, con ícono. Mismo acabado que los botones."
                    >
                        <Badges />
                    </Row>

                    <Row name="CelebrationSticker" note="Solo para festejar; nunca en errores de plata.">
                        <CelebrationSticker>¡Diciembre cerrado!</CelebrationSticker>
                    </Row>

                    <Row name="Chip" note="Filtros que se prenden con un check; los aplicados se quitan con la cruz.">
                        <Filters />
                    </Row>

                    <Row name="Count, Kbd" note="Las teclas se hunden cuando apretás /, Esc, Enter o K.">
                        <Keys />
                    </Row>

                    <Row
                        name="Segmented"
                        note="Barra negra glossy; la opción elegida es una tecla blanca que se desliza. Flechas para moverse."
                    >
                        <Segments />
                    </Row>

                    <Row
                        name="Select, SearchInput, Input"
                        note="Select propio: flechas, Enter, Esc y la primera letra para saltar."
                    >
                        <Fields />
                    </Row>

                    <Row name="Money" note="Centavos enteros, formato es-AR, centavos atenuados.">
                        <p className="text-5xl font-medium tracking-[-0.04em]">
                            <Money cents={418632050} />
                        </p>
                        <p className="text-xl font-semibold">
                            <Money cents={117600000} />
                        </p>
                        <p className="text-sm text-muted">
                            Incluye <Money cents={-1250000} className="text-fg" /> en ajustes
                        </p>
                    </Row>

                    <Wide
                        name="DitherSea"
                        note="El mar de la marca, en vivo. Solo en portadas y cierres de página, con texto blanco a la izquierda; nunca detrás de datos."
                    >
                        <div className="relative h-[640px] overflow-hidden">
                            <DitherSea dolphin />
                        </div>
                    </Wide>

                    <Row
                        name="SectionMenu"
                        note="El título de la sección es el menú. Flechas para moverse, Esc para cerrar."
                    >
                        <SectionMenu
                            title="Inicio"
                            subtitle="Distribuidora Andina"
                            items={[
                                { label: 'Componentes', href: '/design-system', icon: <Wave />, current: true },
                                { label: 'Portada', href: '/', icon: <Receipt />, current: false },
                            ]}
                        />
                    </Row>

                    <Wide
                        name="Gráficos"
                        note="DayBars, PaceLine, RankBar y ShareStack. Un solo tono de marca; el pico lleva su etiqueta negra."
                    >
                        <div className="grid gap-4 md:grid-cols-2">
                            <Card>
                                <DayBars
                                    values={DAILY}
                                    lastDay={7}
                                    label="Comisión por día"
                                    describe={(day) => `Día ${day + 1}: ${formatCents(DAILY[day])}`}
                                    tooltip={(day) => (
                                        <>
                                            Día {day + 1}: <Money cents={DAILY[day]} />
                                        </>
                                    )}
                                />
                            </Card>
                            <Card className="flex flex-col">
                                <PaceLine
                                    current={DAILY}
                                    previous={DAILY_BEFORE}
                                    lastDay={7}
                                    projected={9500000}
                                    label="Comisión acumulada"
                                />
                            </Card>
                            <Card className="flex flex-col gap-5">
                                <RankBar label="Martín Gómez" value={<Money cents={12251034} />} share={1} />
                                <RankBar label="Sofía Herrera" value={<Money cents={8754727} />} share={0.71} />
                            </Card>
                            <Card className="flex h-56 flex-col">
                                <ShareStack
                                    shares={[
                                        { name: 'Software', share_bps: 4700 },
                                        { name: 'Insumos', share_bps: 2400 },
                                        { name: 'Servicios', share_bps: 1700 },
                                        { name: 'Hardware', share_bps: 1200 },
                                    ]}
                                />
                            </Card>
                        </div>
                    </Wide>

                    <Wide name="Paneles" note="Celeste para el monto principal, oscuro para lo que falta decidir.">
                        <div className="grid gap-4 md:grid-cols-2">
                            <div className="ds-panel-sea p-6">
                                <p className="text-sm">Total a liquidar</p>
                                <p className="mt-2 text-3xl font-medium tracking-[-0.03em]">
                                    <Money cents={418632050} />
                                </p>
                            </div>
                            <div className="ds-panel-dark p-6">
                                <p className="mb-4 text-sm">Cierre</p>
                                <Button variant="accent">Revisar y cerrar</Button>
                            </div>
                        </div>
                    </Wide>

                    <Wide
                        name="Card"
                        note="Blanca, radio 24px, borde de 1px y sombra suave. El acento solo en un detalle."
                    >
                        <div className="grid gap-4 md:grid-cols-3">
                            <Card className="flex flex-col gap-5">
                                <div className="flex items-center justify-between">
                                    <p className="text-sm text-muted">Total a liquidar</p>
                                    <IconButton label="Más" size="sm" variant="ghost">
                                        <More />
                                    </IconButton>
                                </div>
                                <p className="text-3xl font-medium tracking-[-0.03em]">
                                    <Money cents={418632050} />
                                </p>
                                <div className="flex items-center justify-between">
                                    <Badge tone="ok">Cuadra al centavo</Badge>
                                    <IconButton label="Ver período" variant="accent">
                                        <ArrowUpRight />
                                    </IconButton>
                                </div>
                            </Card>
                            <Card className="flex flex-col gap-5">
                                <p className="text-sm text-muted">Comisión proyectada al cierre</p>
                                <p className="text-3xl font-medium tracking-[-0.03em]">
                                    <Money cents={502358460} />
                                </p>
                                <div className="flex items-center gap-2">
                                    <Badge tone="accent">Día 9 de 31</Badge>
                                    <span className="text-xs font-medium text-[#14684a]">+12% vs noviembre</span>
                                </div>
                            </Card>
                            <Card className="flex flex-col gap-5">
                                <p className="text-sm text-muted">Vendedores activos</p>
                                <p className="text-3xl font-medium tracking-[-0.03em] tabular-nums">6</p>
                                <Button variant="secondary" size="sm" className="self-start">
                                    Ver vendedores
                                </Button>
                            </Card>
                        </div>
                    </Wide>
                </div>
            </div>
        </>
    );
}
