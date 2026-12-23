import { Head, Link, useForm, usePage, usePoll } from '@inertiajs/react';
import { useEffect } from 'react';

import dolphinWave from '../../../images/dolphin-wave.webp';
import liquidaIcon from '../../../images/liquida-icon.webp';
import { LogOut } from '../../components/icons';
import { IconButton, Money, Spinner, buttonClass } from '../../components/system';
import type { Dashboard } from '../../types/dashboard';
import type { WorkspaceProp } from '../../types/domain';

interface Props {
    workspace: WorkspaceProp;
    dashboard: Dashboard;
    progress: 'calculating' | 'failed' | 'ready';
    failure: string;
}

export default function Show({ workspace, dashboard, progress, failure }: Props) {
    const page = usePage();
    const auth = (page.props as { auth?: { name: string; email: string } | null }).auth ?? null;
    const logout = useForm({});

    const { stop } = usePoll(
        1200,
        { only: ['dashboard', 'progress', 'failure'] },
        { autoStart: progress === 'calculating' },
    );

    useEffect(() => {
        if (progress !== 'calculating') stop();
    }, [progress, stop]);

    const periodLabel = dashboard.period?.label.toLowerCase() ?? 'mes';
    const home = `/workspaces/${workspace.id}`;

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

                <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col pt-12 sm:pt-20">
                    {progress === 'calculating' && (
                        <div className="ds-rise">
                            <img src={dolphinWave} alt="" className="h-28 w-28 object-contain" />
                            <h1 className="mt-5 text-3xl font-medium tracking-[-0.04em] sm:text-4xl">
                                Calculando tu {periodLabel}...
                            </h1>
                            <p className="mt-3 flex items-center gap-3 text-muted">
                                <Spinner />
                                Estamos procesando tus ventas y armando las liquidaciones.
                            </p>
                        </div>
                    )}

                    {progress === 'failed' && (
                        <div className="ds-rise">
                            <h1 className="text-3xl font-medium tracking-[-0.04em] sm:text-4xl">
                                No pudimos completar el cálculo
                            </h1>
                            <p className="mt-3 text-muted">
                                {failure || 'Revisá la importación de ventas o volvé a calcular desde Inicio.'}
                            </p>
                            <div className="mt-8 flex flex-wrap items-center gap-3">
                                <Link href={`${home}/imports`} className={buttonClass('primary', 'lg')}>
                                    Ver importaciones
                                </Link>
                                <Link href={home} className={buttonClass('ghost', 'lg')}>
                                    Ir a Inicio
                                </Link>
                            </div>
                        </div>
                    )}

                    {progress === 'ready' && (
                        <div className="ds-rise">
                            <img src={dolphinWave} alt="" className="h-28 w-28 object-contain" />
                            <h1 className="mt-5 text-3xl font-medium tracking-[-0.04em] sm:text-4xl">
                                Tu {periodLabel} ya está calculado
                            </h1>
                            <p className="mt-3 text-muted">
                                Vas a pagar{' '}
                                <Money cents={dashboard.totals.net_payout_cents} className="font-medium text-fg" /> en
                                comisiones. Todavía podés corregir lo que haga falta.
                            </p>
                            <ul className="mt-8 divide-y divide-line">
                                {dashboard.reps.map((rep) => (
                                    <li key={rep.id} className="flex justify-between gap-4 py-3">
                                        <span className="truncate font-medium">{rep.name}</span>
                                        <Money cents={rep.net_payout_cents} className="whitespace-nowrap" />
                                    </li>
                                ))}
                            </ul>
                            <div className="mt-10 pb-6">
                                <Link href={home} className={buttonClass('primary', 'lg')}>
                                    Ir a Inicio
                                </Link>
                            </div>
                        </div>
                    )}
                </main>
            </div>
        </>
    );
}
