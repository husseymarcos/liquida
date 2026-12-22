import { Link } from '@inertiajs/react';
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import type { ButtonHTMLAttributes, InputHTMLAttributes, KeyboardEvent, ReactNode } from 'react';

import liquidaIcon from '../../images/liquida-icon.webp';

function cx(...classes: Array<string | false | null | undefined>): string {
    return classes.filter(Boolean).join(' ');
}

export type ButtonVariant = 'primary' | 'secondary' | 'accent' | 'danger' | 'ghost';
export type Size = 'sm' | 'md' | 'lg';

const finishes: Record<ButtonVariant, string> = {
    primary: 'ds-gloss-dark',
    secondary: 'ds-gloss-light',
    accent: 'ds-gloss-accent',
    danger: 'ds-gloss-danger',
    ghost: 'ds-ghost',
};

export function buttonClass(variant: ButtonVariant = 'primary', size: Size = 'md'): string {
    return cx('ds-btn', finishes[variant], size !== 'md' && `ds-btn--${size}`);
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: Size;
    icon?: ReactNode;
    trailing?: ReactNode;
    loading?: boolean;
}

export function Button({
    variant = 'primary',
    size = 'md',
    icon,
    trailing,
    loading = false,
    disabled,
    className,
    children,
    type = 'button',
    ...props
}: ButtonProps) {
    return (
        <button
            type={type}
            disabled={disabled || loading}
            aria-busy={loading || undefined}
            className={cx(buttonClass(variant, size), loading && 'min-w-28 disabled:opacity-100', className)}
            {...props}
        >
            {loading ? (
                <Spinner />
            ) : (
                <>
                    {icon}
                    {children}
                    {trailing}
                </>
            )}
        </button>
    );
}

export function Spinner() {
    return <span role="status" aria-label="Cargando" className="ds-spinner" />;
}

interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    label: string;
    variant?: ButtonVariant;
    size?: Size;
}

export function IconButton({
    label,
    variant = 'secondary',
    size = 'md',
    className,
    children,
    type = 'button',
    ...props
}: IconButtonProps) {
    return (
        <button
            type={type}
            aria-label={label}
            title={label}
            className={cx('ds-icon-btn', finishes[variant], size !== 'md' && `ds-icon-btn--${size}`, className)}
            {...props}
        >
            {children}
        </button>
    );
}

export type Tone = 'ok' | 'warn' | 'alert' | 'accent' | 'neutral';

export function Gem({ tone, live = false }: { tone: Tone; live?: boolean }) {
    return <span aria-hidden="true" data-tone={tone} className={cx('ds-gem', live && 'ds-gem--live')} />;
}

const toneIcons: Record<Tone, ReactNode> = {
    ok: <path d="m4.5 8.3 2.3 2.2 4.7-5" />,
    warn: (
        <>
            <circle cx="8" cy="8" r="5.5" />
            <path d="M8 5v3.2l2 1.3" />
        </>
    ),
    alert: (
        <>
            <path d="M8 2.5 14 13H2z" />
            <path d="M8 6.5v3M8 11.3v.2" />
        </>
    ),
    accent: (
        <>
            <circle cx="8" cy="8" r="5.5" />
            <path d="M8 2.5a5.5 5.5 0 0 1 0 11z" fill="currentColor" />
        </>
    ),
    neutral: <circle cx="8" cy="8" r="5.5" strokeDasharray="2.2 2" />,
};

export function Badge({ tone = 'neutral', children }: { tone?: Tone; children: ReactNode }) {
    return (
        <span data-tone={tone} className="ds-badge">
            <svg
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                strokeWidth={1.8}
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
            >
                {toneIcons[tone]}
            </svg>
            {children}
        </span>
    );
}

export function CelebrationSticker({ children }: { children: ReactNode }) {
    return (
        <span className="ds-sticker">
            <img src={liquidaIcon} alt="" />
            {children}
        </span>
    );
}

const checkIcon = (
    <svg viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth={2} aria-hidden="true">
        <path d="m2.5 6.2 2.3 2.3 4.7-5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
);

export function Chip({
    pressed,
    onPressedChange,
    children,
}: {
    pressed: boolean;
    onPressedChange: (pressed: boolean) => void;
    children: ReactNode;
}) {
    return (
        <button type="button" aria-pressed={pressed} onClick={() => onPressedChange(!pressed)} className="ds-chip">
            <span className="ds-chip__check">{checkIcon}</span>
            {children}
        </button>
    );
}

export function RemovableChip({ children, onRemove }: { children: ReactNode; onRemove: () => void }) {
    return (
        <span className="ds-chip cursor-default">
            {children}
            <button type="button" aria-label="Quitar" onClick={onRemove} className="ds-chip__remove">
                <svg
                    viewBox="0 0 12 12"
                    width="10"
                    height="10"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth={2}
                    aria-hidden="true"
                >
                    <path d="m3 3 6 6M9 3 3 9" strokeLinecap="round" />
                </svg>
            </button>
        </span>
    );
}

export function Count({ children, tone = 'light' }: { children: ReactNode; tone?: 'light' | 'dark' | 'accent' }) {
    return <span className={cx('ds-count', tone !== 'light' && `ds-count--${tone}`)}>{children}</span>;
}

export function Kbd({ children, pressed = false }: { children: ReactNode; pressed?: boolean }) {
    return (
        <kbd className="ds-kbd" data-pressed={pressed || undefined}>
            {children}
        </kbd>
    );
}

export interface Segment<T extends string> {
    value: T;
    label: string;
    count?: number;
    tone?: Tone;
}

interface SegmentedControlProps<T extends string> {
    label: string;
    segments: Segment<T>[];
    value: T;
    onChange: (value: T) => void;
}

type Rect = { x: number; w: number };

export function SegmentedControl<T extends string>({ label, segments, value, onChange }: SegmentedControlProps<T>) {
    const items = useRef(new Map<T, HTMLButtonElement>());
    const [marker, setMarker] = useState<Rect | null>(null);

    useLayoutEffect(() => {
        const measure = () => {
            const el = items.current.get(value);
            setMarker(el ? { x: el.offsetLeft, w: el.offsetWidth } : null);
        };
        measure();
        void document.fonts.ready.then(measure);
        window.addEventListener('resize', measure);
        return () => window.removeEventListener('resize', measure);
    }, [value, segments]);

    const move = (event: KeyboardEvent, index: number) => {
        const step = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0;
        if (!step) {
            return;
        }
        event.preventDefault();
        const next = segments[(index + step + segments.length) % segments.length];
        onChange(next.value);
        items.current.get(next.value)?.focus();
    };

    return (
        <div role="tablist" aria-label={label} className="ds-seg">
            {marker && (
                <span
                    aria-hidden="true"
                    className="ds-seg__thumb"
                    style={{ width: marker.w, transform: `translateX(${marker.x}px)` }}
                />
            )}
            {segments.map((segment, index) => {
                const active = segment.value === value;
                return (
                    <button
                        key={segment.value}
                        ref={(el) => {
                            if (el) {
                                items.current.set(segment.value, el);
                            } else {
                                items.current.delete(segment.value);
                            }
                        }}
                        type="button"
                        role="tab"
                        aria-selected={active}
                        tabIndex={active ? 0 : -1}
                        onClick={() => onChange(segment.value)}
                        onKeyDown={(event) => move(event, index)}
                        className="ds-seg__item"
                    >
                        {segment.tone && <Gem tone={segment.tone} />}
                        {segment.label}
                        {segment.count !== undefined && <span className="ds-seg__count">{segment.count}</span>}
                    </button>
                );
            })}
        </div>
    );
}

export interface Option<T extends string> {
    value: T;
    label: string;
    tone?: Tone;
}

interface SelectProps<T extends string> {
    label: string;
    id?: string;
    options: Option<T>[];
    value: T;
    onChange: (value: T) => void;
    disabled?: boolean;
    className?: string;
}

const chevron = (
    <svg
        viewBox="0 0 24 24"
        className="ds-select__chevron"
        fill="none"
        stroke="currentColor"
        strokeWidth={2}
        aria-hidden="true"
    >
        <path d="m6 9 6 6 6-6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
);

export function Select<T extends string>({
    label,
    id: triggerId,
    options,
    value,
    onChange,
    disabled = false,
    className,
}: SelectProps<T>) {
    const id = useId();
    const root = useRef<HTMLDivElement>(null);
    const trigger = useRef<HTMLButtonElement>(null);
    const [open, setOpen] = useState(false);
    const [active, setActive] = useState(0);
    const selectedIndex = options.findIndex((option) => option.value === value);
    const selected = options[selectedIndex];

    useEffect(() => {
        if (!open) {
            return;
        }
        const close = (event: PointerEvent) => {
            if (!root.current?.contains(event.target as Node)) {
                setOpen(false);
            }
        };
        document.addEventListener('pointerdown', close);
        return () => document.removeEventListener('pointerdown', close);
    }, [open]);

    const show = () => {
        setActive(Math.max(0, selectedIndex));
        setOpen(true);
    };

    useEffect(() => {
        if (open) {
            document.getElementById(`${id}-${active}`)?.scrollIntoView({ block: 'nearest' });
        }
    }, [open, active, id]);

    const pick = (index: number) => {
        const option = options[index];
        if (!option) {
            return;
        }
        onChange(option.value);
        setOpen(false);
        trigger.current?.focus();
    };

    const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
        if (!open) {
            if (['Enter', ' ', 'ArrowDown', 'ArrowUp'].includes(event.key)) {
                event.preventDefault();
                show();
            }
            return;
        }
        if (event.key === 'Escape') {
            event.preventDefault();
            setOpen(false);
        } else if (event.key === 'Tab') {
            setOpen(false);
        } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
            event.preventDefault();
            const step = event.key === 'ArrowDown' ? 1 : -1;
            setActive((index) => (index + step + options.length) % options.length);
        } else if (event.key === 'Home' || event.key === 'End') {
            event.preventDefault();
            setActive(event.key === 'Home' ? 0 : options.length - 1);
        } else if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault();
            pick(active);
        } else if (event.key.length === 1) {
            const letter = event.key.toLowerCase();
            const match = options.findIndex((option) => option.label.toLowerCase().startsWith(letter));
            if (match >= 0) {
                setActive(match);
            }
        }
    };

    return (
        <div ref={root} className={cx('ds-select', className)} data-open={open || undefined}>
            <button
                ref={trigger}
                id={triggerId}
                type="button"
                role="combobox"
                aria-label={triggerId ? undefined : label}
                aria-haspopup="listbox"
                aria-expanded={open}
                aria-controls={`${id}-list`}
                aria-activedescendant={open ? `${id}-${active}` : undefined}
                disabled={disabled || options.length === 0}
                onClick={() => (open ? setOpen(false) : show())}
                onKeyDown={onKeyDown}
                className="ds-select__trigger ds-gloss-light"
            >
                {selected?.tone && <Gem tone={selected.tone} />}
                <span className="truncate">{selected?.label ?? label}</span>
                {chevron}
            </button>
            {open && (
                <ul id={`${id}-list`} role="listbox" aria-label={label} className="ds-select__menu">
                    {options.map((option, index) => (
                        <li
                            key={option.value}
                            id={`${id}-${index}`}
                            role="option"
                            aria-selected={option.value === value}
                            data-active={index === active || undefined}
                            onPointerEnter={() => setActive(index)}
                            onPointerDown={(event) => event.preventDefault()}
                            onClick={() => pick(index)}
                            className="ds-select__option"
                        >
                            {option.tone && <Gem tone={option.tone} />}
                            {option.label}
                            {option.value === value && (
                                <svg
                                    viewBox="0 0 12 12"
                                    className="ds-select__tick"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth={1.8}
                                    aria-hidden="true"
                                >
                                    <path d="m2.5 6.2 2.3 2.3 4.7-5" strokeLinecap="round" strokeLinejoin="round" />
                                </svg>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return (
        <div className={cx('ds-field', className ?? 'w-full')}>
            <input {...props} />
        </div>
    );
}

export function SearchInput({
    shortcut,
    className,
    ...props
}: InputHTMLAttributes<HTMLInputElement> & { shortcut?: string }) {
    return (
        <label className={cx('ds-field', className ?? 'w-full')}>
            <svg
                viewBox="0 0 24 24"
                className="h-4 w-4 shrink-0 text-subtle"
                fill="none"
                stroke="currentColor"
                strokeWidth={2}
                aria-hidden="true"
            >
                <circle cx="11" cy="11" r="6.5" />
                <path d="m20 20-4-4" strokeLinecap="round" />
            </svg>
            <input type="search" {...props} />
            {shortcut && <Kbd>{shortcut}</Kbd>}
        </label>
    );
}

export function Money({ cents, hidden = false, className }: { cents: number; hidden?: boolean; className?: string }) {
    if (hidden) {
        return <span className={cx('tabular-nums whitespace-nowrap', className)}>$ ••••••</span>;
    }
    const abs = Math.abs(cents);
    const whole = Math.trunc(abs / 100).toLocaleString('es-AR');
    const rest = String(abs % 100).padStart(2, '0');
    return (
        <span className={cx('tabular-nums', className)}>
            {cents < 0 ? '− ' : ''}$ {whole}
            <span className="opacity-40">,{rest}</span>
        </span>
    );
}

export interface SectionMenuItem {
    label: string;
    href: string;
    icon: ReactNode;
    current: boolean;
}

export function SectionMenu({ title, subtitle, items }: { title: string; subtitle: string; items: SectionMenuItem[] }) {
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);
    const trigger = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        if (!open) return;
        const links = root.current?.querySelectorAll<HTMLElement>('nav a');
        const current = root.current?.querySelector<HTMLElement>('nav a[aria-current]');
        (current ?? links?.[0])?.focus();
        const onPointer = (event: PointerEvent) => {
            if (!root.current?.contains(event.target as Node)) setOpen(false);
        };
        window.addEventListener('pointerdown', onPointer);
        return () => window.removeEventListener('pointerdown', onPointer);
    }, [open]);

    const onKeyDown = (event: KeyboardEvent) => {
        if (!open) return;
        if (event.key === 'Escape') {
            event.stopPropagation();
            setOpen(false);
            trigger.current?.focus();
        }
        if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
        event.preventDefault();
        const links = [...(root.current?.querySelectorAll<HTMLElement>('nav a') ?? [])];
        const at = links.indexOf(document.activeElement as HTMLElement);
        const next = event.key === 'ArrowDown' ? at + 1 : Math.max(at, 0) - 1;
        links[(next + links.length) % links.length]?.focus();
    };

    return (
        <div
            ref={root}
            className="ds-menu"
            onKeyDown={onKeyDown}
            onBlur={(event) => {
                if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) setOpen(false);
            }}
        >
            <button
                ref={trigger}
                type="button"
                aria-expanded={open}
                aria-label={`${title}, cambiar de sección`}
                onClick={() => setOpen(!open)}
                className="ds-menu__trigger"
            >
                <img src={liquidaIcon} alt="" className="h-11 w-11 shrink-0 drop-shadow-sm" />
                <span className="min-w-0">
                    <span className="flex items-center gap-1 text-2xl leading-tight font-medium tracking-tight">
                        {title}
                        {chevron}
                    </span>
                    <span className="block truncate text-xs text-muted">{subtitle}</span>
                </span>
            </button>
            {open && (
                <nav aria-label="Secciones" className="ds-menu__list">
                    {items.map(({ label, href, icon, current }) => (
                        <Link
                            key={href}
                            href={href}
                            aria-current={current ? 'page' : undefined}
                            onClick={() => setOpen(false)}
                            className="ds-menu__item"
                        >
                            {icon}
                            {label}
                        </Link>
                    ))}
                </nav>
            )}
        </div>
    );
}

export function Card({ children, className }: { children: ReactNode; className?: string }) {
    return <section className={cx('ds-card min-w-0 p-5 sm:p-6', className)}>{children}</section>;
}
