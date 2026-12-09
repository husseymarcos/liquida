import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import seaImage from '../../images/auth-sea.png';
import liquidaIcon from '../../images/liquida-icon.webp';

interface AuthLayoutProps {
    title: string;
    heading: string;
    subheading: string;
    footer: ReactNode;
    children: ReactNode;
}

export default function AuthLayout({ title, heading, subheading, footer, children }: AuthLayoutProps) {
    return (
        <>
            <Head title={`${title} · liquida.`} />
            <div className="grid min-h-screen bg-white lg:grid-cols-2">
                <div className="relative h-44 overflow-hidden sm:h-56 lg:order-last lg:h-auto">
                    <img
                        src={seaImage}
                        alt="Un delfín salta entre la espuma del mar"
                        className="absolute inset-0 h-full w-full object-cover [image-rendering:pixelated]"
                    />
                    <p className="absolute bottom-5 left-5 hidden rounded-full bg-white/85 px-4 py-2 text-sm font-medium text-ink backdrop-blur-sm lg:block">
                        Cada centavo, comprobado. 🐬
                    </p>
                </div>

                <div className="flex flex-col px-6 py-8 sm:px-10">
                    <img src={liquidaIcon} alt="liquida." className="mx-auto h-12 w-12 drop-shadow-sm" />

                    <main className="mx-auto flex w-full max-w-sm flex-1 flex-col justify-center py-10">
                        <h1 className="text-center text-4xl font-medium tracking-tight text-ink">{heading}</h1>
                        <p className="mt-2 text-center text-sm text-gray-500">{subheading}</p>
                        <div className="mt-8">{children}</div>
                        <p className="mt-8 text-center text-sm text-gray-500">{footer}</p>
                    </main>

                    <p className="text-center text-xs text-gray-400">
                        liquida<span className="text-brand-mid">.</span> · Liquidaciones de comisiones verificadas
                    </p>
                </div>
            </div>
        </>
    );
}

export const authInputClass =
    'w-full rounded-xl border border-gray-200 bg-white px-4 py-3 text-sm text-ink outline-none transition placeholder:text-gray-400 focus:border-brand-deep focus:ring-2 focus:ring-brand/40';

export const authButtonClass =
    'w-full rounded-full bg-ink py-3 text-sm font-semibold text-white transition hover:bg-[#124e64] disabled:cursor-not-allowed disabled:opacity-60';

export function AuthField({
    id,
    label,
    error,
    children,
}: {
    id: string;
    label: string;
    error?: string;
    children: ReactNode;
}) {
    return (
        <div>
            <label htmlFor={id} className="mb-1.5 block text-xs font-medium text-gray-600">
                {label}
            </label>
            {children}
            {error && <p className="mt-1.5 text-xs text-red-700">{error}</p>}
        </div>
    );
}
