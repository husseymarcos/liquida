import type { InertiaFormProps } from '@inertiajs/react';

import type { IvaMode, PlanFormData, PromoInput, RateRuleInput, RepOption } from '../types/domain';
import { Field, ghostButtonClass, inputClass, secondaryButtonClass } from './ui';

function pctValue(bps: number): string {
    return String(bps / 100);
}

function bpsFromPct(value: string): number {
    const parsed = Number.parseFloat(value);
    return Number.isNaN(parsed) ? 0 : Math.round(parsed * 100);
}

const IVA_OPTIONS: { value: IvaMode; label: string }[] = [
    { value: 'included', label: 'Incluido en las tasas' },
    { value: 'excluded', label: 'Excluido (se resta el IVA)' },
    { value: 'none', label: 'Sin IVA' },
];

interface PlanFormProps {
    form: InertiaFormProps<PlanFormData>;
    reps: RepOption[];
}

export default function PlanForm({ form, reps }: PlanFormProps) {
    const { data, setData, errors } = form;

    function updateRateRule(index: number, patch: Partial<RateRuleInput>) {
        setData(
            'rate_rules',
            data.rate_rules.map((rule, i) => (i === index ? { ...rule, ...patch } : rule)),
        );
    }

    function removeRateRule(index: number) {
        setData(
            'rate_rules',
            data.rate_rules.filter((_, i) => i !== index),
        );
    }

    function addRateRule() {
        setData('rate_rules', [...data.rate_rules, { payment_method: '', category: '', rate_bps: 0, split_bps: null }]);
    }

    function updatePromo(index: number, patch: Partial<PromoInput>) {
        setData(
            'promos',
            data.promos.map((promo, i) => (i === index ? { ...promo, ...patch } : promo)),
        );
    }

    function removePromo(index: number) {
        setData(
            'promos',
            data.promos.filter((_, i) => i !== index),
        );
    }

    function addPromo() {
        setData('promos', [
            ...data.promos,
            { payment_method: '', category: '', extra_bps: 0, start_date: '', end_date: '' },
        ]);
    }

    return (
        <div className="flex flex-col gap-8">
            <div className="grid gap-5 sm:grid-cols-2">
                <Field label="Nombre del plan" htmlFor="name" error={errors.name}>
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
                    label="Vendedor"
                    htmlFor="rep_id"
                    error={errors.rep_id}
                    hint="Sin vendedor, el plan aplica a todo el espacio."
                >
                    <select
                        id="rep_id"
                        name="rep_id"
                        value={data.rep_id ?? ''}
                        onChange={(event) =>
                            setData('rep_id', event.target.value === '' ? null : Number(event.target.value))
                        }
                        className={inputClass}
                    >
                        <option value="">Predeterminado del espacio</option>
                        {reps.map((rep) => (
                            <option key={rep.id} value={rep.id}>
                                {rep.name} ({rep.code})
                            </option>
                        ))}
                    </select>
                </Field>

                <Field
                    label="Vigente desde"
                    htmlFor="valid_from"
                    error={errors.valid_from}
                    hint="Mes desde el que aplica este plan. Los meses anteriores conservan su plan."
                >
                    <input
                        id="valid_from"
                        name="valid_from"
                        type="month"
                        value={data.valid_from}
                        onChange={(event) => setData('valid_from', event.target.value)}
                        className={inputClass}
                        required
                    />
                </Field>

                <Field label="Modo IVA" htmlFor="iva_mode" error={errors.iva_mode}>
                    <select
                        id="iva_mode"
                        name="iva_mode"
                        value={data.iva_mode}
                        onChange={(event) => setData('iva_mode', event.target.value as IvaMode)}
                        className={inputClass}
                    >
                        {IVA_OPTIONS.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                </Field>

                <Field
                    label="Tasa de IVA %"
                    htmlFor="iva_rate_bps"
                    error={errors.iva_rate_bps}
                    hint={
                        data.iva_mode === 'excluded'
                            ? 'Se resta de cada venta antes de calcular.'
                            : 'Solo aplica en modo Excluido.'
                    }
                >
                    <input
                        id="iva_rate_bps"
                        name="iva_rate_bps"
                        type="number"
                        min="0"
                        step="0.01"
                        value={pctValue(data.iva_rate_bps)}
                        onChange={(event) => setData('iva_rate_bps', bpsFromPct(event.target.value))}
                        className={inputClass}
                        disabled={data.iva_mode !== 'excluded'}
                    />
                </Field>

                <Field
                    label="Reparto %"
                    htmlFor="split_bps"
                    error={errors.split_bps}
                    hint="100% es todo para el vendedor."
                >
                    <input
                        id="split_bps"
                        name="split_bps"
                        type="number"
                        min="0"
                        max="100"
                        step="0.01"
                        value={pctValue(data.split_bps)}
                        onChange={(event) => setData('split_bps', bpsFromPct(event.target.value))}
                        className={inputClass}
                        required
                    />
                </Field>

                <Field
                    label="Tasa predeterminada %"
                    htmlFor="default_rate_bps"
                    error={errors.default_rate_bps}
                    hint="Aplica cuando ninguna tasa específica coincide."
                >
                    <input
                        id="default_rate_bps"
                        name="default_rate_bps"
                        type="number"
                        min="0"
                        max="100"
                        step="0.01"
                        value={pctValue(data.default_rate_bps)}
                        onChange={(event) => setData('default_rate_bps', bpsFromPct(event.target.value))}
                        className={inputClass}
                        required
                    />
                </Field>
            </div>

            <section className="flex flex-col gap-3">
                <div className="flex items-center justify-between">
                    <div>
                        <h2 className="text-base font-semibold text-ink">Tasas por método o categoría</h2>
                        <p className="text-sm text-gray-500">
                            Tasas específicas: gana la que combina método y categoría; después categoría; después
                            método.
                        </p>
                    </div>
                    <button type="button" onClick={addRateRule} className={secondaryButtonClass}>
                        Agregar tasa
                    </button>
                </div>

                {data.rate_rules.length === 0 && (
                    <p className="rounded-xl border border-dashed border-gray-300 px-4 py-3 text-sm text-gray-500">
                        Sin tasas específicas: todo se calcula con la tasa predeterminada.
                    </p>
                )}

                {data.rate_rules.map((rateRule, index) => (
                    <div
                        key={index}
                        className="grid items-start gap-3 rounded-xl border border-gray-200 p-4 sm:grid-cols-[1fr_1fr_120px_120px_auto]"
                    >
                        <Field
                            label="Método de pago"
                            htmlFor={`rate-${index}-method`}
                            error={errors[`rate_rules.${index}.payment_method`]}
                        >
                            <input
                                id={`rate-${index}-method`}
                                type="text"
                                placeholder="Tarjeta de crédito"
                                value={rateRule.payment_method}
                                onChange={(event) => updateRateRule(index, { payment_method: event.target.value })}
                                className={inputClass}
                            />
                        </Field>
                        <Field
                            label="Categoría"
                            htmlFor={`rate-${index}-category`}
                            error={errors[`rate_rules.${index}.category`]}
                        >
                            <input
                                id={`rate-${index}-category`}
                                type="text"
                                placeholder="Electrodomésticos"
                                value={rateRule.category}
                                onChange={(event) => updateRateRule(index, { category: event.target.value })}
                                className={inputClass}
                            />
                        </Field>
                        <Field
                            label="Tasa %"
                            htmlFor={`rate-${index}-rate`}
                            error={errors[`rate_rules.${index}.rate_bps`]}
                        >
                            <input
                                id={`rate-${index}-rate`}
                                type="number"
                                min="0"
                                max="100"
                                step="0.01"
                                value={pctValue(rateRule.rate_bps)}
                                onChange={(event) =>
                                    updateRateRule(index, { rate_bps: bpsFromPct(event.target.value) })
                                }
                                className={inputClass}
                                required
                            />
                        </Field>
                        <Field
                            label="Reparto %"
                            htmlFor={`rate-${index}-split`}
                            error={errors[`rate_rules.${index}.split_bps`]}
                            hint="Vacío = reparto del plan."
                        >
                            <input
                                id={`rate-${index}-split`}
                                type="number"
                                min="0"
                                max="100"
                                step="0.01"
                                value={rateRule.split_bps === null ? '' : pctValue(rateRule.split_bps)}
                                onChange={(event) =>
                                    updateRateRule(index, {
                                        split_bps: event.target.value === '' ? null : bpsFromPct(event.target.value),
                                    })
                                }
                                className={inputClass}
                            />
                        </Field>
                        <button
                            type="button"
                            onClick={() => removeRateRule(index)}
                            className={`${ghostButtonClass} mt-6`}
                        >
                            Quitar
                        </button>
                    </div>
                ))}
            </section>

            <section className="flex flex-col gap-3">
                <div className="flex items-center justify-between">
                    <div>
                        <h2 className="text-base font-semibold text-ink">Promociones</h2>
                        <p className="text-sm text-gray-500">
                            Extras de tasa por método o categoría durante un período.
                        </p>
                    </div>
                    <button type="button" onClick={addPromo} className={secondaryButtonClass}>
                        Agregar promoción
                    </button>
                </div>

                {data.promos.length === 0 && (
                    <p className="rounded-xl border border-dashed border-gray-300 px-4 py-3 text-sm text-gray-500">
                        Sin promociones activas en este plan.
                    </p>
                )}

                {data.promos.map((promo, index) => (
                    <div
                        key={index}
                        className="grid items-start gap-3 rounded-xl border border-gray-200 p-4 sm:grid-cols-[1fr_1fr_110px_150px_150px_auto]"
                    >
                        <Field
                            label="Método de pago"
                            htmlFor={`promo-${index}-method`}
                            error={errors[`promos.${index}.payment_method`]}
                        >
                            <input
                                id={`promo-${index}-method`}
                                type="text"
                                placeholder="Tarjeta de crédito"
                                value={promo.payment_method}
                                onChange={(event) => updatePromo(index, { payment_method: event.target.value })}
                                className={inputClass}
                            />
                        </Field>
                        <Field
                            label="Categoría"
                            htmlFor={`promo-${index}-category`}
                            error={errors[`promos.${index}.category`]}
                        >
                            <input
                                id={`promo-${index}-category`}
                                type="text"
                                placeholder="Electrodomésticos"
                                value={promo.category}
                                onChange={(event) => updatePromo(index, { category: event.target.value })}
                                className={inputClass}
                            />
                        </Field>
                        <Field
                            label="Extra %"
                            htmlFor={`promo-${index}-extra`}
                            error={errors[`promos.${index}.extra_bps`]}
                        >
                            <input
                                id={`promo-${index}-extra`}
                                type="number"
                                min="0"
                                max="100"
                                step="0.01"
                                value={pctValue(promo.extra_bps)}
                                onChange={(event) => updatePromo(index, { extra_bps: bpsFromPct(event.target.value) })}
                                className={inputClass}
                                required
                            />
                        </Field>
                        <Field
                            label="Desde"
                            htmlFor={`promo-${index}-start`}
                            error={errors[`promos.${index}.start_date`]}
                            hint="Vacío = sin inicio."
                        >
                            <input
                                id={`promo-${index}-start`}
                                type="date"
                                value={promo.start_date}
                                onChange={(event) => updatePromo(index, { start_date: event.target.value })}
                                className={inputClass}
                            />
                        </Field>
                        <Field
                            label="Hasta"
                            htmlFor={`promo-${index}-end`}
                            error={errors[`promos.${index}.end_date`]}
                            hint="Vacío = sin fin."
                        >
                            <input
                                id={`promo-${index}-end`}
                                type="date"
                                value={promo.end_date}
                                onChange={(event) => updatePromo(index, { end_date: event.target.value })}
                                className={inputClass}
                            />
                        </Field>
                        <button type="button" onClick={() => removePromo(index)} className={`${ghostButtonClass} mt-6`}>
                            Quitar
                        </button>
                    </div>
                ))}
            </section>
        </div>
    );
}
