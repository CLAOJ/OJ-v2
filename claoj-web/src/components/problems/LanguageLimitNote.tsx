'use client';

import { useTranslations } from 'next-intl';
import { Clock } from 'lucide-react';
import { formatMemoryLimit } from '@/lib/utils';
import type { ProblemDetail } from '@/types';

/** The limits that the problem gives to the chosen language alone; nothing when it has none. */
export function LanguageLimitNote({ limits, language }: { limits?: ProblemDetail['language_limits']; language?: { key: string; name: string } }) {
    const t = useTranslations('Problems.languageLimit');
    const own = limits?.find(limit => limit.language === language?.key);

    return (
        // Always there, so that a screen reader hears what changes inside.
        <div role="status" className={own ? 'flex flex-wrap items-center gap-x-2 gap-y-0.5 rounded-md border border-primary/30 bg-primary/5 px-3 py-1.5 text-xs' : 'hidden'}>
            {own && language && <>
                <Clock size={14} aria-hidden className="shrink-0 text-primary" />
                <span className="font-semibold tabular-nums">
                    {t('values', { seconds: String(own.time_limit), memory: formatMemoryLimit(own.memory_limit) })}
                </span>
                {/* For C++ the reader needs no such remark. */}
                {!language.key.startsWith('CPP') && <span className="text-muted-foreground">{t('only', { language: language.name })}</span>}
            </>}
        </div>
    );
}
