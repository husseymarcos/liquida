import { LOGICAL_FIELDS, OPERATORS } from '../types/imports';
import type { ExclusionOperator, ExclusionRule } from '../types/imports';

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
                        <span className="text-sm text-[#0B3B4D]">Excluir si</span>
                        <select
                            aria-label="Campo de la regla"
                            className="rounded-lg border border-gray-300 px-2 py-2 text-sm text-[#0B3B4D] focus:border-[#14A3D4] focus:outline-none"
                            value={rule.field}
                            onChange={(e) => update(index, { field: e.target.value })}
                        >
                            {LOGICAL_FIELDS.map((field) => (
                                <option key={field.key} value={field.key}>
                                    {field.label}
                                </option>
                            ))}
                        </select>
                        <select
                            aria-label="Operador de la regla"
                            className="rounded-lg border border-gray-300 px-2 py-2 text-sm text-[#0B3B4D] focus:border-[#14A3D4] focus:outline-none"
                            value={rule.operator}
                            onChange={(e) => update(index, { operator: e.target.value as ExclusionOperator })}
                        >
                            {OPERATORS.map((op) => (
                                <option key={op.value} value={op.value}>
                                    {op.label}
                                </option>
                            ))}
                        </select>
                        <input
                            aria-label="Valor de la regla"
                            className="w-44 rounded-lg border border-gray-300 px-3 py-2 text-sm text-[#0B3B4D] placeholder:text-gray-400 focus:border-[#14A3D4] focus:outline-none"
                            value={rule.value}
                            placeholder="DEMO"
                            onChange={(e) => update(index, { value: e.target.value })}
                        />
                        <button
                            type="button"
                            className="rounded-lg px-2 py-2 text-sm font-medium text-[#B3261E] hover:bg-red-50"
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
                className="mt-3 rounded-lg border border-[#14A3D4] px-3 py-1.5 text-sm font-medium text-[#0B7DB8] hover:bg-[#E4F6FD]"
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
