import { useState } from 'react';
import type { CSSProperties, KeyboardEvent, PointerEvent, ReactNode } from 'react';

const SHARES_SHOWN = 5;

function percentOf(value: number, peak: number): number {
    return Math.min(Math.max((value / peak) * 100, 0), 100);
}

interface DayBarsProps {
    values: number[];
    lastDay: number;
    label: string;
    tooltip: (day: number) => ReactNode;
    describe: (day: number) => string;
    className?: string;
}

export function DayBars({ values, lastDay, label, tooltip, describe, className = 'h-48' }: DayBarsProps) {
    const [hover, setHover] = useState<number | null>(null);
    const peak = Math.max(...values, 1);
    const active = Math.min(hover ?? values.indexOf(Math.max(...values)), lastDay - 1);
    const at = ((active + 0.5) / values.length) * 100;

    const onMove = (event: PointerEvent<HTMLDivElement>) => {
        const box = event.currentTarget.getBoundingClientRect();
        const day = Math.floor(((event.clientX - box.left) / box.width) * values.length);
        setHover(Math.max(0, Math.min(lastDay - 1, day)));
    };

    const onKeyDown = (event: KeyboardEvent) => {
        const step = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1 }[event.key];
        if (!step) return;
        event.preventDefault();
        setHover(Math.max(0, Math.min(lastDay - 1, active + step)));
    };

    return (
        <div className={`flex min-h-0 flex-col ${className}`}>
            <div
                className="ds-day-bars relative mt-12 min-h-0 flex-1"
                onPointerMove={onMove}
                onPointerDown={onMove}
                onPointerLeave={() => setHover(null)}
                onKeyDown={onKeyDown}
                onBlur={() => setHover(null)}
                tabIndex={0}
                role="slider"
                aria-label={label}
                aria-valuemin={1}
                aria-valuemax={lastDay}
                aria-valuenow={active + 1}
                aria-valuetext={describe(active)}
            >
                <div className="absolute inset-0 flex items-end">
                    {values.map((value, day) => (
                        <span key={day} className="flex h-full min-w-0 flex-1 items-end justify-center px-px">
                            {day < lastDay ? (
                                <span
                                    data-active={day === active || undefined}
                                    className="ds-pill-bar w-full max-w-5"
                                    style={{ height: `max(6px, ${percentOf(value, peak)}%)` }}
                                />
                            ) : (
                                <span className="h-1.5 w-full max-w-5 rounded-full bg-line" />
                            )}
                        </span>
                    ))}
                </div>
                <div
                    className="pointer-events-none absolute rounded-xl bg-fg px-3 py-1.5 text-xs whitespace-nowrap text-white"
                    style={{
                        left: `${at}%`,
                        bottom: `calc(${percentOf(values[active], peak)}% + 8px)`,
                        transform: `translateX(-${at < 15 ? 12 : at > 85 ? 88 : 50}%)`,
                    }}
                >
                    {tooltip(active)}
                </div>
            </div>
            <div className="relative mt-2 h-4 text-xs text-muted tabular-nums" aria-hidden="true">
                {[1, 8, 15, 22, values.length].map((day) => (
                    <span
                        key={day}
                        className="absolute -translate-x-1/2"
                        style={{ left: `${((day - 0.5) / values.length) * 100}%` }}
                    >
                        {day}
                    </span>
                ))}
            </div>
        </div>
    );
}

function runningTotal(values: number[]): number[] {
    let total = 0;
    return values.map((value) => (total += value));
}

interface PaceLineProps {
    current: number[];
    previous: number[];
    lastDay: number;
    projected: number | null;
    label: string;
}

export function PaceLine({ current, previous, lastDay, projected, label }: PaceLineProps) {
    const days = Math.max(current.length, previous.length);
    const now = runningTotal(current).slice(0, lastDay);
    const past = runningTotal(previous);
    const reached = now.at(-1) ?? 0;
    const peak = Math.max(projected ?? 0, ...now, ...past, 1);
    const floor = Math.min(projected ?? 0, ...now, ...past, 0);
    const x = (day: number) => ((day + 0.5) / days) * 100;
    const y = (cents: number) => 100 - percentOf(cents - floor, peak - floor);
    const path = (values: number[]) =>
        values.map((cents, day) => `${day === 0 ? 'M' : 'L'}${x(day)} ${y(cents)}`).join(' ');
    const line = { vectorEffect: 'non-scaling-stroke' as const, strokeLinecap: 'round' as const };

    return (
        <svg
            viewBox="0 0 100 100"
            preserveAspectRatio="none"
            className="min-h-60 w-full flex-1 overflow-visible"
            role="img"
            aria-label={label}
            fill="none"
        >
            <path d={`M0 ${y(0)} H100`} stroke="var(--color-line)" {...line} />
            <path
                d={`${path(now)} L${x(lastDay - 1)} ${y(0)} L${x(0)} ${y(0)} Z`}
                fill="var(--color-accent)"
                opacity="0.25"
            />
            {past.length > 0 && <path d={path(past)} stroke="var(--color-subtle)" strokeWidth="1.5" {...line} />}
            {projected !== null && lastDay < current.length && (
                <path
                    d={`M${x(lastDay - 1)} ${y(reached)} L${x(current.length - 1)} ${y(projected)}`}
                    stroke="var(--color-fg)"
                    strokeWidth="1.5"
                    strokeDasharray="2 6"
                    {...line}
                />
            )}
            <path
                d={`${path(now)} H${x(lastDay - 1)}`}
                stroke="var(--color-fg)"
                strokeWidth={lastDay === 1 ? 10 : 2.5}
                {...line}
            />
        </svg>
    );
}

export function RankBar({ label, value, share }: { label: string; value: ReactNode; share: number }) {
    return (
        <div>
            <div className="flex justify-between gap-3 text-sm">
                <span className="truncate font-medium">{label}</span>
                {value}
            </div>
            <div className="mt-2 h-2 rounded-full bg-line/70">
                <div
                    className="h-full rounded-full bg-accent"
                    style={{ width: `${Math.min(Math.max(share * 100, 0), 100)}%` }}
                />
            </div>
        </div>
    );
}

export function ShareStack({
    shares,
    className = '',
}: {
    shares: { name: string; share_bps: number }[];
    className?: string;
}) {
    const rest = shares.slice(SHARES_SHOWN);
    const shown =
        rest.length > 1
            ? [
                  ...shares.slice(0, SHARES_SHOWN),
                  { name: 'Otros', share_bps: rest.reduce((sum, item) => sum + item.share_bps, 0) },
              ]
            : shares;
    return (
        <ul className={`flex flex-1 flex-col gap-1 ${className}`}>
            {shown.map((item, at) => (
                <li
                    key={`${at}-${item.name}`}
                    className="ds-share flex min-h-5 items-center justify-between gap-2 rounded-xl px-3 text-sm leading-none"
                    style={
                        {
                            flexGrow: Math.max(item.share_bps, 0),
                            flexBasis: 0,
                            '--shade': `${Math.max(100 - at * 24, 12)}%`,
                        } as CSSProperties
                    }
                >
                    <span className="truncate font-medium">{item.name}</span>
                    <span className="tabular-nums">{Math.round(item.share_bps / 100)}%</span>
                </li>
            ))}
        </ul>
    );
}
