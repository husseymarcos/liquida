export function formatCents(cents: number): string {
    const sign = cents < 0 ? '-' : '';
    const digits = String(Math.abs(cents)).padStart(3, '0');
    const intPart = digits.slice(0, -2).replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    const fracPart = digits.slice(-2);
    return `${sign}$ ${intPart},${fracPart}`;
}

export function formatBps(bps: number): string {
    return `${(bps / 100).toLocaleString('es-AR')}%`;
}

export function formatChangeBps(bps: number | null): string {
    if (bps === null) {
        return '—';
    }
    const value = formatBps(bps);
    return bps > 0 ? `+${value}` : value;
}
