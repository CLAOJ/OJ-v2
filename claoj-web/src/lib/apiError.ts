import { restrictionMessage, type Restriction } from '@/lib/restriction';

type Translate = { (key: string, values?: Record<string, string | number>): string };

/** The body auth.RestrictedJSON refuses a write with. */
export type RestrictedError = {
    error: 'restricted';
    kind: Restriction['kind'];
    reason: string;
    ends_at: string | null;
};

type ErrorBody = { error?: string } & Partial<Omit<RestrictedError, 'error'>>;

/**
 * Reads the API's { error } message from a failed axios request. A restriction
 * refusal (`error: "restricted"`) becomes the localized banner sentence when a
 * translator for the Restriction namespace is supplied.
 */
export function apiErrorMessage(error: unknown, fallback: string, t?: Translate, locale?: string): string {
    const data = (error as { response?: { data?: ErrorBody } })?.response?.data;
    if (data?.error === 'restricted' && t && data.kind) {
        return restrictionMessage(
            { id: 0, kind: data.kind, reason: data.reason ?? '', ends_at: data.ends_at ?? null },
            t,
            locale
        );
    }
    return typeof data?.error === 'string' && data.error !== '' ? data.error : fallback;
}