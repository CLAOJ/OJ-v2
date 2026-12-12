'use client';

import { useState } from 'react';

/**
 * An editable draft of a value the server owns (a ticket's internal notes, an
 * editorial form).
 *
 * The draft is seeded once per `key` — normally the record id — adjusted
 * during render so a background refetch of the same record (a reply, a status
 * toggle, any mutation invalidating the query) never overwrites what the admin
 * is typing.
 *
 * `seeded` is the value the draft started from, so a caller can tell a draft
 * the admin actually edited from a stale, untouched one. `commit(value)` marks
 * a saved value as the new baseline (call it after a successful save) without
 * touching the draft: keystrokes typed while the request was in flight stay.
 */
export function useSeededDraft<T>(key: string | number | null | undefined, serverValue: T | null | undefined) {
    const [value, setValue] = useState<T | null>(null);
    const [seeded, setSeeded] = useState<T | null>(null);
    const [seededKey, setSeededKey] = useState<string | number | null | undefined>(undefined);

    const hasRecord = key !== null && key !== undefined && serverValue !== null && serverValue !== undefined;
    if (hasRecord && seededKey !== key) {
        setSeededKey(key);
        setValue(serverValue);
        setSeeded(serverValue);
    }

    /** The saved value is the new baseline; the draft keeps any newer typing. */
    const commit = (next: T) => {
        setSeeded(next);
    };

    return { value, seeded, setValue, commit };
}
