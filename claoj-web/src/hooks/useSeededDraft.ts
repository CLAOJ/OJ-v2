'use client';

import { useState } from 'react';

/**
 * An editable draft of a value the server owns (a ticket's internal notes).
 *
 * The draft is seeded once per `key` — normally the record id — adjusted
 * during render so a background refetch of the same record (a reply, a status
 * toggle, any mutation invalidating the query) never overwrites what the admin
 * is typing. Call `setValue` after a successful save to keep the draft in sync
 * with the server.
 */
export function useSeededDraft<T>(key: string | number | null | undefined, serverValue: T | null | undefined) {
    const [value, setValue] = useState<T | null>(null);
    const [seededKey, setSeededKey] = useState<string | number | null | undefined>(undefined);

    const hasRecord = key !== null && key !== undefined && (serverValue !== null && serverValue !== undefined);
    if (hasRecord && seededKey !== key) {
        setSeededKey(key);
        setValue(serverValue);
    }

    return { value, setValue };
}