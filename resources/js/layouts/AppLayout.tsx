import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import liquidaIcon from '../../images/liquida-icon.webp';
import type { WorkspaceProp } from '../types/domain';

interface NavItem {
    label: string;
    href: string;
}

interface AppLayoutProps {
    workspace: WorkspaceProp;
    title: string;
    actions?: ReactNode;
    children: ReactNode;
}

export default function AppLayout({ workspace, title, actions, children }: AppLayoutProps) {
    const page = usePage();
    const url = page.url.split('?')[0];
    const toast: unknown = (page.flash as Record<string, unknown> | undefined)?.toast;
    const auth = (page.props as { auth?: { email: string } | null }).auth ?? null;
    const logout = useForm({});

    const nav: NavItem[] = [
        { label: 'Vendedores', href: `/workspaces/${workspace.id}/reps` },
        { label: 'Planes de comisión', href: `/workspaces/${workspace.id}/plans` },
        { label: 'Reglas de categoría', href: `/workspaces/${workspace.id}/category-rules` },
        { label: 'Plantillas de importación', href: `/workspaces/${workspace.id}/import-templates` },
        { label: 'Importaciones', href: `/workspaces/${workspace.id}/imports` },
        { label: 'Períodos', href: `/workspaces/${workspace.id}/periods` },
    ];

    return (
        <>
            <Head title={`${title} · liquida.`} />
            <div className="flex min-h-screen flex-col bg-gray-50 md:flex-row">
                <aside className="flex shrink-0 flex-col gap-6 bg-gradient-to-b from-brand to-brand-mid px-5 py-6 text-[#07384d] md:w-64">
                    <div>
                        <div className="flex items-center gap-2.5">
                            <img
                                src={liquidaIcon}
                                alt=""
                                aria-hidden="true"
                                className="h-9 w-9 shrink-0 drop-shadow-sm"
                            />
                            <p className="text-2xl font-extrabold tracking-tight text-ink">
                                liquida<span className="text-white">.</span>
                            </p>
                        </div>
                        <p className="mt-1.5 truncate text-sm font-medium" title={workspace.name}>
                            {workspace.name}
                        </p>
                    </div>

                    <nav className="flex gap-2 overflow-x-auto md:flex-col md:overflow-visible">
                        {nav.map((item) => {
                            const active = url === item.href || url.startsWith(`${item.href}/`);
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    className={`whitespace-nowrap rounded-full px-4 py-2 text-sm font-semibold transition ${
                                        active ? 'bg-white text-ink shadow-sm' : 'text-[#07384d] hover:bg-white/40'
                                    }`}
                                >
                                    {item.label}
                                </Link>
                            );
                        })}
                    </nav>

                    <div className="mt-auto hidden rounded-2xl bg-white/25 p-4 md:block">
                        <img src={liquidaIcon} alt="" aria-hidden="true" className="h-14 w-14 drop-shadow-sm" />
                        <p className="mt-2.5 text-sm font-semibold">Cada centavo, comprobado.</p>
                    </div>

                    {auth ? (
                        <div className="text-sm">
                            <p className="truncate font-medium">{auth.email}</p>
                            <form
                                onSubmit={(e) => {
                                    e.preventDefault();
                                    logout.post('/logout');
                                }}
                            >
                                <button type="submit" className="mt-1 font-semibold underline-offset-2 hover:underline">
                                    Cerrar sesión
                                </button>
                            </form>
                        </div>
                    ) : null}
                </aside>

                <main className="min-w-0 flex-1 px-4 py-6 sm:px-8">
                    <div className="mx-auto flex w-full max-w-6xl flex-col gap-6">
                        <div className="flex flex-wrap items-end justify-between gap-3">
                            <h1 className="text-2xl font-bold tracking-tight text-ink">{title}</h1>
                            {actions}
                        </div>

                        {typeof toast === 'string' && (
                            <div className="rounded-xl bg-ok-bg px-4 py-3 text-sm font-medium text-ok">{toast}</div>
                        )}

                        {children}
                    </div>
                </main>
            </div>
        </>
    );
}
