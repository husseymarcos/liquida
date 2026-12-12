import { Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { Badge } from '../../components/system';
import AuthLayout, { authButtonClass } from '../../layouts/AuthLayout';

export default function VerifyEmail({ email }: { email: string }) {
    const { status } = usePage<{ status?: string | null }>().props;
    const form = useForm({});

    const resend = (e: FormEvent) => {
        e.preventDefault();
        form.post('/email/verification-notification', { preserveScroll: true });
    };

    return (
        <AuthLayout
            title="Verificá tu correo"
            heading="Revisá tu correo"
            subheading="Un paso más antes de cerrar tu primer mes."
            footer={
                <>
                    ¿Te equivocaste de cuenta?{' '}
                    <Link
                        href="/logout"
                        method="post"
                        as="button"
                        className="cursor-pointer font-semibold text-fg underline underline-offset-4"
                    >
                        Cerrar sesión
                    </Link>
                </>
            }
        >
            <p className="text-center text-sm text-muted">
                Te mandamos un enlace a <span className="font-medium break-all text-fg">{email}</span>. Abrilo para
                confirmar tu cuenta.
            </p>
            {status && (
                <div role="status" className="mt-6 flex justify-center">
                    <Badge tone="accent">{status}</Badge>
                </div>
            )}
            <form onSubmit={resend} className="mt-8">
                <button type="submit" disabled={form.processing} className={authButtonClass}>
                    Reenviar enlace
                </button>
            </form>
        </AuthLayout>
    );
}
