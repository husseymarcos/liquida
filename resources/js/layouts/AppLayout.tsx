import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import liquidaIcon from '../../images/liquida-icon.webp';
import { LogOut } from '../components/icons';
import { Badge, IconButton } from '../components/system';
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
            <div className="min-h-screen bg-base text-fg">
                <div className="mx-auto flex min-h-screen w-full max-w-[1320px] flex-col px-4 py-5 sm:px-7 sm:py-6">
                    <header className="flex flex-wrap items-center justify-between gap-x-6 gap-y-4">
                        <Link href={home} className="flex min-w-0 items-center gap-3">
                            <img
                                src={liquidaIcon}
                                alt=""
                                aria-hidden="true"
                                className="h-10 w-10 shrink-0 drop-shadow-sm"
                            />
                            <div className="min-w-0">
                                <p className="truncate text-lg font-medium tracking-[-0.03em] sm:text-xl">
                                    {auth ? `Hola, ${firstName(auth.name)}` : 'liquida.'}
                                </p>
                                <p className="truncate text-xs text-muted" title={workspace.name}>
                                    {workspace.name}
                                </p>
                            </div>
                        </Link>

                        <nav
                            aria-label="Secciones"
                            className="ds-seg ds-nav order-last w-full overflow-x-auto lg:order-none lg:w-auto"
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
                                        className="ds-seg__item shrink-0 whitespace-nowrap"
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
                                className="flex items-center gap-3"
                            >
                                <span className="hidden max-w-48 truncate text-sm text-muted xl:inline">
                                    {auth.email}
                                </span>
                                <IconButton type="submit" label="Cerrar sesión">
                                    <LogOut className="h-[17px] w-[17px]" />
                                </IconButton>
                            </form>
                        ) : null}
                    </header>

                    <main className="mt-8 flex w-full flex-1 flex-col gap-5">
                        {!hideTitle && (
                            <div className="flex flex-wrap items-end justify-between gap-3">
                                <h1 className="text-3xl font-medium tracking-[-0.04em]">{title}</h1>
                                {actions}
                            </div>
                        )}

                        {typeof toast === 'string' && (
                            <div className="ds-card flex items-center gap-3 px-4 py-3 text-sm font-medium">
                                <Badge tone="ok">Listo</Badge>
                                {toast}
                            </div>
                        )}

                        {children}
                    </main>
                </div>
            </div>
        </>
    );
}
