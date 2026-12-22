import { Head, useForm, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { FileUp, LogOut, More, PieChart, Receipt, Sparkle, Users, Wave } from '../components/icons';
import { Badge, IconButton, SectionMenu } from '../components/system';
import type { WorkspaceProp } from '../types/domain';

interface AppLayoutProps {
    workspace: WorkspaceProp;
    title: string;
    hideTitle?: boolean;
    actions?: ReactNode;
    tools?: ReactNode;
    fill?: boolean;
    children: ReactNode;
}

export default function AppLayout({
    workspace,
    title,
    hideTitle = false,
    actions,
    tools,
    fill = false,
    children,
}: AppLayoutProps) {
    const page = usePage();
    const url = page.url.split('?')[0];
    const toast: unknown = (page.flash as Record<string, unknown> | undefined)?.toast;
    const auth = (page.props as { auth?: { name: string; email: string } | null }).auth ?? null;
    const logout = useForm({});

    const home = `/workspaces/${workspace.id}`;
    const sections = [
        { label: 'Inicio', href: home, icon: <Wave />, current: url === home },
        ...[
            { label: 'Períodos', href: `${home}/periods`, icon: <Receipt /> },
            { label: 'Vendedores', href: `${home}/reps`, icon: <Users /> },
            { label: 'Planes', href: `${home}/plans`, icon: <PieChart /> },
            { label: 'Reglas', href: `${home}/category-rules`, icon: <Sparkle /> },
            { label: 'Importaciones', href: `${home}/imports`, icon: <FileUp /> },
            { label: 'Plantillas', href: `${home}/import-templates`, icon: <More /> },
        ].map((item) => ({ ...item, current: url === item.href || url.startsWith(`${item.href}/`) })),
    ];
    const section = sections.find((item) => item.current)?.label ?? title;

    return (
        <>
            <Head title={`${title} · liquida.`} />
            <div className="min-h-screen bg-base text-fg">
                <div
                    className={`flex min-h-screen w-full flex-col ${fill ? 'p-4 lg:h-svh lg:min-h-[720px] lg:p-5' : 'mx-auto max-w-[1320px] px-4 py-5 sm:px-7 sm:py-6'}`}
                >
                    <header className="flex items-center justify-between gap-4">
                        <SectionMenu title={section} subtitle={workspace.name} items={sections} />
                        <div className="flex shrink-0 items-center gap-2">
                            {tools}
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

                    <main className={`flex w-full flex-1 flex-col ${fill ? 'mt-4 min-h-0 gap-3' : 'mt-8 gap-5'}`}>
                        {!hideTitle && (
                            <div className="flex flex-wrap items-end justify-between gap-3">
                                <h1
                                    className={
                                        title === section ? 'sr-only' : 'text-3xl font-medium tracking-[-0.04em]'
                                    }
                                >
                                    {title}
                                </h1>
                                {actions && <div className="ml-auto">{actions}</div>}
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
