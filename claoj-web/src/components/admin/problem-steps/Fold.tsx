'use client';

import type { ReactNode } from 'react';
import { ChevronDown } from 'lucide-react';

/** Fields that few problems need. Closed, it still says what is set in it. */
export function Fold({ title, set, children }: { title: string; set?: string; children: ReactNode }) {
    return (
        <details className="group rounded-md border bg-card">
            <summary className="flex min-h-12 cursor-pointer list-none flex-wrap items-center gap-x-3 px-4 py-2 font-medium [&::-webkit-details-marker]:hidden">
                <ChevronDown size={18} aria-hidden className="shrink-0 -rotate-90 text-muted-foreground transition-transform group-open:rotate-0 motion-reduce:transition-none" />
                <span className="max-w-[calc(100%-2rem)]">{title}</span>
                {set && <span className="min-w-0 truncate text-sm font-normal text-muted-foreground group-open:hidden">{set}</span>}
            </summary>
            <div className="space-y-4 border-t p-4 sm:p-6">{children}</div>
        </details>
    );
}

/** The title and the purpose of a part. */
export function PartHead({ title, purpose }: { title: string; purpose: string }) {
    return (
        <div>
            <h2 className="text-xl font-semibold">{title}</h2>
            <p className="mt-1 text-sm text-muted-foreground">{purpose}</p>
        </div>
    );
}

export const inputClass = 'w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base aria-[invalid=true]:border-destructive';
export const labelClass = 'text-sm font-medium text-muted-foreground block mb-2';
