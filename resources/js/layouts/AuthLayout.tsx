import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import seaImage from '../../images/auth-sea.png';
import liquidaIcon from '../../images/liquida-icon.webp';
import { buttonClass } from '../components/system';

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
                </div>

                <div className="flex flex-col px-6 py-8 sm:px-10">
                    <img src={liquidaIcon} alt="liquida." className="mx-auto h-12 w-12 drop-shadow-sm" />

                    <main className="mx-auto flex w-full max-w-sm flex-1 flex-col justify-center py-10">
                        <h1 className="text-center text-4xl font-medium tracking-[-0.045em] text-fg">{heading}</h1>
                        <p className="mt-2 text-center text-sm text-muted">{subheading}</p>
                        <div className="mt-8">{children}</div>
                        <p className="mt-8 text-center text-sm text-muted">{footer}</p>
                    </main>
                </div>
            </div>
        </>
    );
}

export const authInputClass = 'ds-input min-h-11! rounded-full! px-4!';

export const authButtonClass = `${buttonClass('primary', 'lg')} w-full`;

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
            <label htmlFor={id} className="mb-1.5 block text-xs font-medium text-muted">
                {label}
            </label>
            {children}
            {error && <p className="mt-1.5 text-xs text-red-700">{error}</p>}
        </div>
    );
}
