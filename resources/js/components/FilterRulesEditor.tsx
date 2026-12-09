import { LOGICAL_FIELDS, OPERATORS } from '../types/imports';
import type { ExclusionOperator, ExclusionRule } from '../types/imports';
import { Select } from './system';

export default function FilterRulesEditor({
    rules,
    onChange,
}: {
    rules: ExclusionRule[];
    onChange: (rules: ExclusionRule[]) => void;
}) {
    const update = (index: number, patch: Partial<ExclusionRule>) => {
        onChange(rules.map((rule, i) => (i === index ? { ...rule, ...patch } : rule)));
    };

    return (
        <div>
            <div className="space-y-2">
                {rules.map((rule, index) => (
                    <div key={index} className="flex flex-wrap items-center gap-2">
                        <span className="text-sm text-fg">Excluir si</span>
                        <Select
                            label="Campo de la regla"
                            value={rule.field}
                            onChange={(value) => update(index, { field: value })}
                            options={LOGICAL_FIELDS.map((field) => ({ value: field.key, label: field.label }))}
                        />
                        <Select
                            label="Operador de la regla"
                            value={rule.operator}
                            onChange={(value) => update(index, { operator: value as ExclusionOperator })}
                            options={OPERATORS.map((op) => ({ value: op.value, label: op.label }))}
                        />
                        <input
                            aria-label="Valor de la regla"
                            className="ds-input w-44!"
                            value={rule.value}
                            placeholder="DEMO"
                            onChange={(e) => update(index, { value: e.target.value })}
                        />
                        <button
                            type="button"
                            className="rounded-lg px-2 py-2 text-sm font-medium text-red-700 hover:bg-red-50"
                            onClick={() => onChange(rules.filter((_, i) => i !== index))}
                        >
                            Quitar
                        </button>
                    </div>
                ))}
                {rules.length === 0 ? (
                    <p className="text-sm text-gray-500">Sin reglas: se importan todas las filas del archivo.</p>
                ) : null}
            </div>
            <button
                type="button"
                className="mt-3 ds-btn ds-btn--sm ds-gloss-light"
                onClick={() => onChange([...rules, { field: 'status', operator: 'eq', value: '' }])}
            >
                + Agregar exclusión
            </button>
            <p className="mt-2 text-xs text-gray-500">
                Las comparaciones no distinguen mayúsculas. Ejemplo: excluir las filas cuyo estado es igual a DEMO, o no
                es igual a confirmada.
            </p>
        </div>
    );
}
