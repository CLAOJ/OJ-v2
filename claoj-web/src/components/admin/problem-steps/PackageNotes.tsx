'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { X } from 'lucide-react';
import { useIsClient } from '@/hooks/useIsClient';

const keyOf = (code: string) => `package-notes:${code}`;

/** Keeps what an import has to say, in words, for the page of the new problem in this tab. */
export function keepPackageNotes(code: string, notes: string[]) {
    try {
        if (notes.length > 0) sessionStorage.setItem(keyOf(code), JSON.stringify(notes));
    } catch { /* storage is off: the notes were shown before the import too */ }
}

function read(code: string): string[] {
    try {
        const notes: unknown = JSON.parse(sessionStorage.getItem(keyOf(code)) ?? '[]');
        return Array.isArray(notes) ? notes.filter(n => typeof n === 'string') : [];
    } catch { return []; }
}

/** What the setter should look at after an import, until it is dismissed. */
export function PackageNotes({ code }: { code: string }) {
    const t = useTranslations('Admin.problemSteps');
    const client = useIsClient();
    const [closed, setClosed] = useState(false);
    const notes = client && !closed ? read(code) : [];
    if (notes.length === 0) return null;
    return (
        <section aria-label={t('packageNotes')} className="flex items-start gap-3 rounded-md border border-warning/40 bg-warning/10 py-2 pl-4 pr-2 text-sm">
            <div className="min-w-0 flex-1 py-2">
                <h2 className="font-medium">{t('packageNotes')}</h2>
                <ul className="mt-1 list-disc space-y-1 pl-5 [overflow-wrap:anywhere]">{notes.map((note, i) => <li key={i}>{note}</li>)}</ul>
            </div>
            <button
                type="button"
                aria-label={t('dismissNotes')}
                onClick={() => { try { sessionStorage.removeItem(keyOf(code)); } catch { /* as above */ } setClosed(true); }}
                className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-lg hover:bg-muted"
            ><X size={18} aria-hidden /></button>
        </section>
    );
}
