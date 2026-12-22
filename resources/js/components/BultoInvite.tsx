import { router } from '@inertiajs/react';
import { useState } from 'react';

import { Button, Card, buttonClass } from './system';

const url = '/invitaciones/bulto';

export function BultoInvite() {
    const [dismissed, setDismissed] = useState(false);
    if (dismissed) return null;

    const dismiss = () => {
        setDismissed(true);
        router.delete(url, { preserveScroll: true });
    };

    return (
        <Card className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between sm:gap-6">
            <div className="flex flex-col gap-1">
                <h2 className="text-base font-semibold text-fg">¿Tus vendedores pasan la lista de precios en PDF?</h2>
                <p className="text-sm text-muted">
                    Con Bulto, nuestra otra app, comparten un catálogo mayorista por WhatsApp y reciben los pedidos ahí
                    mismo. Es gratis.
                </p>
            </div>
            <div className="flex shrink-0 flex-wrap gap-2">
                <a href={url} target="_blank" rel="noopener" className={buttonClass('secondary')}>
                    Conocer Bulto
                </a>
                <Button variant="ghost" onClick={dismiss}>
                    No mostrar más
                </Button>
            </div>
        </Card>
    );
}
