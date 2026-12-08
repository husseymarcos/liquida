import type { InertiaFormProps } from '@inertiajs/react';

import type { RepFormData } from '../types/domain';
import { Field, inputClass } from './ui';

export default function RepForm({ form }: { form: InertiaFormProps<RepFormData> }) {
    const { data, setData, errors } = form;

    return (
        <div className="grid gap-5 sm:grid-cols-2">
            <Field
                label="Código"
                htmlFor="code"
                error={errors.code}
                hint="Identifica al vendedor en las importaciones."
            >
                <input
                    id="code"
                    name="code"
                    type="text"
                    value={data.code}
                    onChange={(event) => setData('code', event.target.value)}
                    className={inputClass}
                    required
                />
            </Field>

            <Field label="Nombre" htmlFor="name" error={errors.name}>
                <input
                    id="name"
                    name="name"
                    type="text"
                    value={data.name}
                    onChange={(event) => setData('name', event.target.value)}
                    className={inputClass}
                    required
                />
            </Field>

            <Field
                label="Correo electrónico"
                htmlFor="email"
                error={errors.email}
                hint="Opcional. Se usa para avisarle sus liquidaciones."
            >
                <input
                    id="email"
                    name="email"
                    type="email"
                    value={data.email}
                    onChange={(event) => setData('email', event.target.value)}
                    className={inputClass}
                />
            </Field>

            <div className="flex items-end pb-1">
                <label className="flex cursor-pointer items-center gap-2 text-sm font-medium text-ink">
                    <input
                        type="checkbox"
                        name="active"
                        checked={data.active}
                        onChange={(event) => setData('active', event.target.checked)}
                        className="h-4 w-4 rounded border-gray-300 accent-brand-deep"
                    />
                    Vendedor activo
                </label>
                {errors.active && <p className="text-sm text-red-700">{errors.active}</p>}
            </div>
        </div>
    );
}
