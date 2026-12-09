import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import liquidaIcon from '../../images/liquida-icon.webp';
import { LogOut } from '../components/icons';
import type { WorkspaceProp } from '../types/domain';

interface NavItem {
    label: string;
    href: string;
    exact?: boolean;
}

interface AppLayoutProps {
    workspace: WorkspaceProp;
    title: string;
    /** Hides the page heading when the page draws its own (the dashboard). */
    hideTitle?: boolean;
    actions?: ReactNode;
    children: ReactNode;
}

function firstName(name: string): string {
    return name.trim().split(/\s+/)[0] ?? name;
}

export default function AppLayout({ workspace, title, hideTitle = false, actions, children }: AppLayoutProps) {
    const page = usePage();
    const url = page.url.split('?')[0];
    const toast: unknown = (page.flash as Record<string, unknown> | undefined)?.toast;
    const auth = (page.props as { auth?: { name: string; email: string } | null }).auth ?? null;
    const logout = useForm({});

    const home = `/workspaces/${workspace.id}`;
    const nav: NavItem[] = [
        { label: 'Inicio', href: home, exact: true },
        { label: 'Períodos', href: `${home}/periods` },
        { label: 'Vendedores', href: `${home}/reps` },
        { label: 'Planes', href: `${home}/plans` },
        { label: 'Reglas', href: `${home}/category-rules` },
        { label: 'Importaciones', href: `${home}/imports` },
        { label: 'Plantillas', href: `${home}/import-templates` },
    ];

    return (
        <>
            <Head title={`${title} · liquida.`} />
            <div className="min-h-screen bg-canvas sm:p-4 lg:p-6">
                <div className="mx-auto flex min-h-screen w-full max-w-[1320px] flex-col bg-panel px-4 py-5 sm:min-h-[calc(100vh-2rem)] sm:rounded-[32px] sm:px-7 sm:py-6 lg:min-h-[calc(100vh-3rem)]">
                    <header className="flex flex-wrap items-center justify-between gap-x-6 gap-y-4">
                        <Link href={home} className="flex min-w-0 items-center gap-3">
                            <img
                                src={liquidaIcon}
                                alt=""
                                aria-hidden="true"
                                className="h-11 w-11 shrink-0 rounded-full bg-white object-contain p-1 shadow-sm"
                            />
                            <div className="min-w-0">
                                <p className="truncate text-xl font-medium tracking-tight text-ink sm:text-2xl">
                                    {auth ? `Hola, ${firstName(auth.name)}` : 'liquida.'}
                                </p>
                                <p className="truncate text-xs text-gray-500" title={workspace.name}>
                                    {workspace.name}
                                </p>
                            </div>
                        </Link>

                        <nav
                            aria-label="Secciones"
                            className="order-last -mx-1 flex w-full gap-1 overflow-x-auto px-1 lg:order-none lg:mx-0 lg:w-auto lg:px-0"
                        >
                            {nav.map((item) => {
                                const active = item.exact
                                    ? url === item.href
                                    : url === item.href || url.startsWith(`${item.href}/`);
                                return (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        aria-current={active ? 'page' : undefined}
                                        className={`whitespace-nowrap rounded-full px-4 py-2 text-sm transition ${
                                            active
                                                ? 'bg-brand font-semibold text-ink shadow-sm'
                                                : 'font-medium text-gray-500 hover:bg-white hover:text-ink'
                                        }`}
                                    >
                                        {item.label}
                                    </Link>
                                );
                            })}
                        </nav>

                        {auth ? (
                            <form
                                onSubmit={(e) => {
                                    e.preventDefault();
                                    logout.post('/logout');
                                }}
                                className="flex items-center gap-2"
                            >
                                <span className="hidden max-w-48 truncate rounded-full bg-white px-4 py-2.5 text-sm font-medium text-ink shadow-sm xl:inline">
                                    {auth.email}
                                </span>
                                <button
                                    type="submit"
                                    title="Cerrar sesión"
                                    aria-label="Cerrar sesión"
                                    className="grid h-11 w-11 place-items-center rounded-full bg-white text-ink shadow-sm transition hover:bg-brand-tint"
                                >
                                    <LogOut className="h-[18px] w-[18px]" />
                                </button>
                            </form>
                        ) : null}
                    </header>

                    <main className="mt-6 flex w-full flex-1 flex-col gap-5">
                        {!hideTitle && (
                            <div className="flex flex-wrap items-end justify-between gap-3">
                                <h1 className="text-2xl font-semibold tracking-tight text-ink">{title}</h1>
                                {actions}
                            </div>
                        )}

                        {typeof toast === 'string' && (
                            <div className="rounded-2xl bg-ok-bg px-4 py-3 text-sm font-medium text-ok">{toast}</div>
                        )}

                        {children}
                    </main>
                </div>
            </div>
        </>
    );
}
