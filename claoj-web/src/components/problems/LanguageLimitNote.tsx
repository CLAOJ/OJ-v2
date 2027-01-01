'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { Clock } from 'lucide-react';
import api from '@/lib/api';
import { formatMemoryLimit } from '@/lib/utils';

/** A row of GET /problem/{code}/language-limits; the API names its fields like this. */
interface LanguageLimit {
    TimeLimit: number;
    MemoryLimit: number; // KB
    Language: { Key: string };
}

/**
 * The limits that the problem gives to the chosen language alone. Nothing when it has
 * none, or when they could not be loaded.
 */
export function LanguageLimitNote({ code, language }: { code: string; language?: { key: string; name: string } }) {
    const t = useTranslations('Problems.languageLimit');
    const { data } = useQuery({
        queryKey: ['problem-language-limits', code],
        queryFn: async () => (await api.get<{ data: LanguageLimit[] | null }>(`/problem/${code}/language-limits`)).data.data ?? [],
        staleTime: 60_000,
    });
    const own = Array.isArray(data) ? data.find(limit => limit.Language?.Key === language?.key) : undefined;

    return (
        // Always there, so that a screen reader hears what changes inside.
        <div role="status" className={own ? 'flex flex-wrap items-center gap-x-2 gap-y-0.5 rounded-md border border-primary/30 bg-primary/5 px-3 py-1.5 text-xs' : 'hidden'}>
            {own && language && <>
                <Clock size={14} aria-hidden className="shrink-0 text-primary" />
                <span className="font-semibold tabular-nums">
                    {t('values', { seconds: String(own.TimeLimit), memory: formatMemoryLimit(own.MemoryLimit) })}
                </span>
                {/* For C++ the reader needs no such remark. */}
                {!language.key.startsWith('CPP') && <span className="text-muted-foreground">{t('only', { language: language.name })}</span>}
            </>}
        </div>
    );
}
