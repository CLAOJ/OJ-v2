'use client';

import { useCallback } from 'react';
import { useLocale, useTranslations } from 'next-intl';

type Text = { title: string; message: string; source?: string };
type Values = Record<string, string | number>;
type Translate = { (key: string, values?: Values): string; has(key: string): boolean };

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
    if (key === 'achievementUnlocked') {
        values = { ...values, name: locale === 'en' ? values.nameEn : values.nameVi };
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
