import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import AuthLayout, { AuthField, authButtonClass, authInputClass } from '../../layouts/AuthLayout';

export default function Login() {
    const form = useForm({ email: '', password: '', remember: false });

    const submit = (e: FormEvent) => {
        e.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    };

    return (
        <AuthLayout
            title="Ingresar"
            heading="¡Hola de nuevo!"
            subheading="Tus liquidaciones, verificadas al centavo."
            footer={
                <>
                    ¿No tenés cuenta?{' '}
                    <Link href="/register" className="font-semibold text-ink underline underline-offset-4">
                        Creá una
                    </Link>
                </>
            }
        >
            <form onSubmit={submit} className="space-y-4">
                <AuthField id="email" label="Correo" error={form.errors.email}>
                    <input
                        id="email"
                        type="email"
                        autoComplete="email"
                        autoFocus
                        placeholder="vos@empresa.com"
                        className={authInputClass}
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                    />
                </AuthField>
                <AuthField id="password" label="Contraseña" error={form.errors.password}>
                    <input
                        id="password"
                        type="password"
                        autoComplete="current-password"
                        placeholder="••••••••"
                        className={authInputClass}
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                    />
                </AuthField>
                <label className="flex items-center gap-2 text-sm text-gray-600">
                    <input
                        type="checkbox"
                        className="h-4 w-4 rounded accent-ink"
                        checked={form.data.remember}
                        onChange={(e) => form.setData('remember', e.target.checked)}
                    />
                    Recordarme en este dispositivo
                </label>
                <button type="submit" disabled={form.processing} className={`${authButtonClass} mt-2`}>
                    Ingresar
                </button>
            </form>
        </AuthLayout>
    );
}
