import type { InertiaFormProps } from '@inertiajs/react';

import type { CategoryRuleFormData, MatchType } from '../types/domain';
import { Field, inputClass } from './ui';

const MATCH_OPTIONS: { value: MatchType; label: string; hint: string }[] = [
    { value: 'exact', label: 'Exacto', hint: 'Coincide solo si el texto es idéntico (sin importar mayúsculas).' },
    { value: 'contains', label: 'Contiene', hint: 'Coincide si el texto contiene el patrón.' },
    { value: 'regex', label: 'Expresión regular', hint: 'Expresión regular (RE2), ej.: ^ACME.*' },
];

export default function CategoryRuleForm({ form }: { form: InertiaFormProps<CategoryRuleFormData> }) {
    const { data, setData, errors } = form;
    const selected = MATCH_OPTIONS.find((option) => option.value === data.match_type);

    return (
        <div className="grid gap-5 sm:grid-cols-2">
            <Field label="Tipo de coincidencia" htmlFor="match_type" error={errors.match_type} hint={selected?.hint}>
                <select
                    id="match_type"
                    name="match_type"
                    value={data.match_type}
                    onChange={(event) => setData('match_type', event.target.value as MatchType)}
                    className={inputClass}
                >
                    {MATCH_OPTIONS.map((option) => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
            </Field>

            <Field
                label="Prioridad"
                htmlFor="priority"
                error={errors.priority}
                hint="Menor primero. Las reglas exactas siempre ganan."
            >
                <input
                    id="priority"
                    name="priority"
                    type="number"
                    min="0"
                    step="1"
                    value={data.priority}
                    onChange={(event) => setData('priority', Number.parseInt(event.target.value || '0', 10))}
                    className={inputClass}
                />
            </Field>

            <Field label="Patrón" htmlFor="pattern" error={errors.pattern}>
                <input
                    id="pattern"
                    name="pattern"
                    type="text"
                    value={data.pattern}
                    onChange={(event) => setData('pattern', event.target.value)}
                    className={inputClass}
                    required
                />
            </Field>

            <Field label="Categoría" htmlFor="category_name" error={errors.category_name}>
                <input
                    id="category_name"
                    name="category_name"
                    type="text"
                    value={data.category_name}
                    onChange={(event) => setData('category_name', event.target.value)}
                    className={inputClass}
                    required
                />
            </Field>
        </div>
    );
}
