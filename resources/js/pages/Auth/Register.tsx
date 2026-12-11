import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import AuthLayout, { AuthField, authButtonClass, authInputClass } from '../../layouts/AuthLayout';

export default function Register() {
    const form = useForm({
        name: '',
        workspace_name: '',
        email: '',
        password: '',
        password_confirmation: '',
    });

    const submit = (e: FormEvent) => {
        e.preventDefault();
        form.post('/register', { onFinish: () => form.reset('password', 'password_confirmation') });
    };

    return (
        <AuthLayout
            title="Crear cuenta"
            heading="Creá tu cuenta"
            subheading="Cerrá tu primer mes de comisiones en minutos. Es gratis."
            footer={
                <>
                    ¿Ya tenés cuenta?{' '}
                    <Link href="/login" className="font-semibold text-fg underline underline-offset-4">
                        Ingresá
                    </Link>
                </>
            }
        >
            <form onSubmit={submit} className="space-y-4">
                <div className="grid gap-4 sm:grid-cols-2">
                    <AuthField id="name" label="Tu nombre" error={form.errors.name}>
                        <input
                            id="name"
                            autoComplete="name"
                            autoFocus
                            placeholder="Carla Suárez"
                            className={authInputClass}
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                        />
                    </AuthField>
                    <AuthField id="workspace_name" label="Empresa" error={form.errors.workspace_name}>
                        <input
                            id="workspace_name"
                            autoComplete="organization"
                            placeholder="Distribuidora Andina"
                            className={authInputClass}
                            value={form.data.workspace_name}
                            onChange={(e) => form.setData('workspace_name', e.target.value)}
                        />
                    </AuthField>
                </div>
                <AuthField id="email" label="Correo" error={form.errors.email}>
                    <input
                        id="email"
                        type="email"
                        autoComplete="email"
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
                        autoComplete="new-password"
                        placeholder="Mínimo 8 caracteres"
                        className={authInputClass}
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                    />
                </AuthField>
                <AuthField
                    id="password_confirmation"
                    label="Repetí la contraseña"
                    error={form.errors.password_confirmation}
                >
                    <input
                        id="password_confirmation"
                        type="password"
                        autoComplete="new-password"
                        className={authInputClass}
                        value={form.data.password_confirmation}
                        onChange={(e) => form.setData('password_confirmation', e.target.value)}
                    />
                </AuthField>
                <button type="submit" disabled={form.processing} className={`${authButtonClass} mt-2`}>
                    Crear cuenta
                </button>
            </form>
        </AuthLayout>
    );
}
