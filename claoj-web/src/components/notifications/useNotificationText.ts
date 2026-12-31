'use client';

import { useCallback } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { formatDuration } from '@/lib/date';

type Text = { title: string; message: string; source?: string };
type Values = Record<string, string | number>;
type Translate = { (key: string, values?: Values): string; has(key: string): boolean };

// Those whose values are times.
const WITH_TIMES = ['ratedContest', 'organizationContest', 'contestReminder', 'contestMoved', 'contestCancelled', 'contestRestored', 'invitationExpires'];

/**
 * Notifications the server stores as "@<key>" + JSON values
 * (models.TemplatedNotification) are rendered from Notification.templates in
 * the reader's language. Anything else, including older rows, shows as stored.
 */
export function notificationText(
    n: Text,
    t: Translate,
    locale: string,
    kindLabel?: (kind: string) => string
): Text {
    const key = n.title.startsWith('@') ? n.title.slice(1) : '';
    if (!key || !t.has(`${key}.title`)) return n;
    let values: Values;
    try {
        values = JSON.parse(n.message);
    } catch {
        return n;
    }
    if (key === 'achievementUnlocked' || key === 'siteUpdate') {
        values = { ...values, name: locale === 'en' ? values.nameEn : values.nameVi };
    }
    if (WITH_TIMES.includes(key)) {
        const time = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
        const span = (start: string | number, end: string | number, limit: string | number) =>
            formatDuration(Number(limit) > 0 ? Number(limit) / 1000 : Date.parse(String(end)) - Date.parse(String(start)));
        const length = span(values.start, values.end, values.limit);
        const oldLength = span(values.oldStart, values.oldEnd, values.oldLimit);
        values = { ...values, length, oldLength };
        for (const name of ['start', 'end', 'oldStart', 'oldEnd', 'expires']) {
            const at = Date.parse(String(values[name]));
            if (!Number.isNaN(at)) values[name] = time.format(at);
        }
    }
    if (key.startsWith('restriction')) {
        // {kind} is a codename; {until} is "none" for a permanent restriction,
        // which the ICU select in the message turns into nothing.
        const kind = typeof values.kind === 'string' ? values.kind : '';
        values = {
            ...values,
            kind: kindLabel ? kindLabel(kind) : kind,
            until: typeof values.endsAt === 'string'
                ? new Intl.DateTimeFormat(locale, { dateStyle: 'medium' }).format(new Date(values.endsAt))
                : 'none',
        };
    }
    return {
        title: t(`${key}.title`, values),
        message: t(`${key}.message`, values),
        // Optional context line ("Contest announcement · <name>") for templates that define one.
        source: t.has(`${key}.source`) ? t(`${key}.source`, values) : undefined,
    };
}

export function useNotificationText() {
    const t = useTranslations('Notification.templates');
    const tKinds = useTranslations('Restriction.kinds');
    const locale = useLocale();
    const kindLabel = useCallback((kind: string) => (tKinds.has(kind) ? tKinds(kind) : kind), [tKinds]);
    return useCallback(
        (n: Text) => notificationText(n, t as unknown as Translate, locale, kindLabel),
        [t, locale, kindLabel]
    );
}
