/**
 * Restrictions (partial and timed bans): the banner text, the appeal call and
 * the shape GET /user/me returns.
 */
import api from '@/lib/api';

export type RestrictionKind =
    | 'submit'
    | 'contest'
    | 'comment'
    | 'post'
    | 'no_rewards'
    | 'full'
    | 'warning';

export type Restriction = {
    id: number;
    kind: RestrictionKind;
    reason: string;
    ends_at: string | null;
};

type Translate = {
    (key: string, values?: Record<string, string | number>): string;
    has?(key: string): boolean;
};

/** "Submitting: AI pastes (until 9 Dec 2026)" in the reader's language. */
export function restrictionMessage(r: Restriction, t: Translate, locale = 'en'): string {
    const kind = t(`kinds.${r.kind}`);
    const when = r.ends_at
        ? t('until', { date: new Date(r.ends_at).toLocaleString(locale, { dateStyle: 'medium', timeStyle: 'short' }) })
        : t('permanently');
    return t('banner', { kind, reason: r.reason, when });
}

/** POST /me/restrictions/:id/appeal; returns the ticket id to open. */
export async function appeal(id: number, body: string): Promise<number> {
    const res = await api.post<{ ticket_id: number }>(`/me/restrictions/${id}/appeal`, { body });
    return res.data.ticket_id;
}