import { Link } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';
import { flushSync } from 'react-dom';

import { DETAILS, PeriodPicker, SUMMARIES, TILES } from '../../components/dashboardTiles';
import type { TileId } from '../../components/dashboardTiles';
import { ArrowUpRight, Eye, EyeOff } from '../../components/icons';
import { Button, IconButton, buttonClass } from '../../components/system';
import { EmptyState, primaryButtonClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Dashboard } from '../../types/dashboard';
import type { WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    dashboard: Dashboard;
    offerOnboarding: boolean;
}

export default function Show({ workspace, dashboard, offerOnboarding }: Props) {
    const [hidden, setHidden] = useState(false);
    const [expanded, setExpanded] = useState<TileId | null>(null);
    const [moving, setMoving] = useState<TileId | null>(null);
    const base = `/workspaces/${workspace.id}`;
    const period = dashboard.period;

    const resize = useCallback((tile: TileId, next: TileId | null) => {
        const swap = () => {
            flushSync(() => setExpanded(next));
            if (!next) document.getElementById(`ampliar-${tile}`)?.focus();
        };
        if (window.matchMedia('(prefers-reduced-motion: reduce)').matches || !document.startViewTransition) {
            swap();
            return;
        }
        flushSync(() => setMoving(tile));
        void document.startViewTransition(swap).finished.finally(() => setMoving(null));
    }, []);

    useEffect(() => {
        if (!expanded) return;
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') resize(expanded, null);
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [expanded, resize]);

    if (!period && offerOnboarding) {
        return (
            <AppLayout workspace={workspace} title="Inicio" hideTitle>
                <EmptyState title="Calculá las comisiones de tu primer mes">
                    <p className="max-w-sm text-sm text-muted">
                        Traé las ventas del mes, decinos qué porcentaje pagás y nosotros hacemos la cuenta.
                    </p>
                    <Link href={`${base}/onboarding`} className={buttonClass('primary', 'lg')}>
                        Empezar con mis ventas
                    </Link>
                    <Link href={`${base}/periods/create`} className={buttonClass('ghost', 'sm')}>
                        Configurar a mano
                    </Link>
                </EmptyState>
            </AppLayout>
        );
    }

    if (!period) {
        return (
            <AppLayout workspace={workspace} title="Inicio" hideTitle>
                <EmptyState title="Todavía no hay períodos para mostrar.">
                    <p className="max-w-sm text-sm text-muted">
                        Abrí el primer período, importá las ventas y calculá: acá vas a ver cuánto se liquida.
                    </p>
                    <Link href={`${base}/periods/create`} className={primaryButtonClass}>
                        Abrir período
                    </Link>
                </EmptyState>
            </AppLayout>
        );
    }

    const tileProps = { dashboard, period, base, hidden };
    const nameOf = (id: TileId) => (moving === id ? { viewTransitionName: 'ds-tile' } : undefined);
    const open = TILES.find((tile) => tile.id === expanded);
    const Detail = open && DETAILS[open.id];

    return (
        <AppLayout
            workspace={workspace}
            title="Inicio"
            hideTitle
            fill
            tools={
                <IconButton
                    label={hidden ? 'Mostrar montos' : 'Ocultar montos'}
                    aria-pressed={hidden}
                    onClick={() => setHidden(!hidden)}
                >
                    {hidden ? <EyeOff /> : <Eye />}
                </IconButton>
            }
        >
            <h1 className="sr-only">Inicio</h1>
            {open && Detail ? (
                <section
                    aria-label={open.title}
                    style={nameOf(open.id)}
                    className={`${open.surface} flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto p-5 sm:p-7`}
                >
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h2 className="text-xl font-medium tracking-tight">{open.title}</h2>
                        <div className="flex max-w-full flex-wrap items-center gap-2">
                            {open.id !== 'total' && <PeriodPicker {...tileProps} />}
                            <Button variant="secondary" autoFocus onClick={() => resize(open.id, null)}>
                                Volver
                            </Button>
                        </div>
                    </div>
                    <Detail {...tileProps} />
                </section>
            ) : (
                <div className="grid min-h-0 flex-1 gap-3 lg:grid-cols-12 lg:grid-rows-2">
                    {TILES.map(({ id, title, surface, place }) => {
                        const Summary = SUMMARIES[id];
                        return (
                            <section
                                key={id}
                                aria-label={title}
                                style={nameOf(id)}
                                className={`${surface} ${place} flex min-h-0 min-w-0 flex-col gap-4 p-5`}
                            >
                                <div className="flex items-center justify-between gap-3">
                                    <h2 className="font-medium">{title}</h2>
                                    <IconButton
                                        id={`ampliar-${id}`}
                                        size="sm"
                                        label={`Ampliar ${title}`}
                                        onClick={() => resize(id, id)}
                                    >
                                        <ArrowUpRight />
                                    </IconButton>
                                </div>
                                <Summary {...tileProps} />
                            </section>
                        );
                    })}
                </div>
            )}
        </AppLayout>
    );
}
