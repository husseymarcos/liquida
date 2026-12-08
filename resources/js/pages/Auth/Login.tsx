import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import liquidaIcon from '../../../images/liquida-icon.webp';
import { FieldError } from '../../components/importsUi';
import { inputClass, labelClass } from '../../components/ui';

export default function Login() {
    const form = useForm({ email: '', password: '', remember: false });

    const submit = (e: FormEvent) => {
        e.preventDefault();
        form.post('/login');
    };

    return (
        <div className="flex min-h-screen items-center justify-center bg-[#EAF7FB] p-4">
            <div className="w-full max-w-sm rounded-3xl bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img src={liquidaIcon} alt="" aria-hidden="true" className="h-11 w-11 shrink-0 drop-shadow-sm" />
                    <div>
                        <div className="text-3xl font-extrabold leading-none tracking-tight text-[#0B3B4D]">
                            liquida<span className="text-[#14A3D4]">.</span>
                        </div>
                        <p className="mt-1 text-sm text-gray-500">Cada centavo, comprobado.</p>
                    </div>
                </div>
                <form onSubmit={submit} className="mt-6 space-y-4">
                    <div>
                        <label htmlFor="email" className={labelClass}>
                            Correo electrónico
                        </label>
                        <input
                            id="email"
                            type="email"
                            autoComplete="email"
                            className={inputClass}
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                        />
                        <FieldError>{form.errors.email}</FieldError>
                    </div>
                    <div>
                        <label htmlFor="password" className={labelClass}>
                            Contraseña
                        </label>
                        <input
                            id="password"
                            type="password"
                            autoComplete="current-password"
                            className={inputClass}
                            value={form.data.password}
                            onChange={(e) => form.setData('password', e.target.value)}
                        />
                        <FieldError>{form.errors.password}</FieldError>
                    </div>
                    <label className="flex items-center gap-2 text-sm text-[#0B3B4D]">
                        <input
                            type="checkbox"
                            checked={form.data.remember}
                            onChange={(e) => form.setData('remember', e.target.checked)}
                        />
                        Recordarme en este dispositivo
                    </label>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="w-full rounded-full bg-[#0B7DB8] py-2.5 text-sm font-semibold text-white hover:bg-[#0E8FC9] disabled:opacity-60"
                    >
                        Ingresar
                    </button>
                </form>
            </div>
        </div>
    );
}
