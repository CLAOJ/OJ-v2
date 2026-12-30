'use client';

import { useEffect, useMemo } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import api from '@/lib/api';
import { usePathname } from '@/navigation';
import { ratingLevel, ratingTierColors } from '@/lib/utils';

export interface NameStyle {
    color: string;
    bold: boolean;
    strike: boolean;
    italic?: boolean;
    underline?: boolean;
    prefix: string;
}

export interface NameStylesData {
    styles: Record<string, NameStyle>;
    /** Of the styles: saving with it fails when somebody else changed them since. */
    version?: string;
    users: Record<string, string>;
    /** Rated users' ratings: their names take the rating colour everywhere. */
    ratings?: Record<string, number>;
}

const COLOR = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i;
const cssString = (s: string) => `"${s.replace(/[\\"]/g, '\\$&').replace(/[\r\n<>]/g, '')}"`;

// nameStylesCss turns the admin-configured rank styles (v1 ranks.scss) into
// rules on every link to a styled user's profile, so no page needs to know
// about display ranks. A link that marks its name with [data-name] (e.g. one
// that also holds an avatar, @handle and organizations) styles only that
// element; avatar links (containing an <img>), menu items (e.g. the user
// menu's own-profile entry) and [data-plain] links (e.g. "back to profile")
// are left alone.
const nameSelectors = (username: string) => {
    const a = `a[href$=${cssString('/user/' + username)}]`;
    return [`${a}:not(:has(img,[data-name])):not([role=menuitem],[data-plain])`, `${a} [data-name]`];
};

export function nameStylesCss({ styles, users, ratings = {} }: NameStylesData): string {
    const byRank: Record<string, string[]> = {};
    for (const [username, rank] of Object.entries(users)) {
        if (!styles[rank]) continue;
        byRank[rank] ??= [];
        byRank[rank].push(...nameSelectors(username));
    }
    const out: string[] = [];
    // Rating colours first and without !important, so a rank's own colour wins.
    const tiers = ratingTierColors();
    const byTier: string[][] = tiers.map(() => []);
    for (const [username, rating] of Object.entries(ratings)) {
        if (typeof rating === 'number') byTier[ratingLevel(rating)].push(...nameSelectors(username));
    }
    if (byTier.some(sels => sels.length)) {
        out.push(`:root{${tiers.map((c, i) => `--rating-${i}:${c.light}`).join(';')}}`);
        out.push(`.dark{${tiers.map((c, i) => `--rating-${i}:${c.dark}`).join(';')}}`);
    }
    byTier.forEach((sels, i) => {
        if (sels.length) out.push(`${sels.flatMap(x => [x, `${x} *`]).join(',')}{color:var(--rating-${i})}`);
    });
    for (const [rank, sels] of Object.entries(byRank)) {
        const s = styles[rank];
        const decl = [
            s.color && COLOR.test(s.color) ? `color:${s.color}!important` : '',
            s.bold ? 'font-weight:700!important' : '',
            // Always set: links inside prose are underlined by default, so a
            // styled name shows exactly the decoration configured here.
            `text-decoration:${[s.underline && 'underline', s.strike && 'line-through'].filter(Boolean).join(' ') || 'none'}!important`,
            s.italic ? 'font-style:italic!important' : '',
        ].filter(Boolean).join(';');
        if (decl) out.push(`${sels.flatMap(x => [x, `${x} *`]).join(',')}{${decl}}`);
        if (s.prefix) out.push(`${sels.map(x => `${x}::before`).join(',')}{content:${cssString(s.prefix)};margin-right:.2em}`);
    }
    return out.join('\n');
}

/** `fresh` asks again when the component mounts, for an editor that starts from the answer. */
export function useNameStyles(fresh = false) {
    return useQuery({
        queryKey: ['name-styles'],
        queryFn: async () => (await api.get<NameStylesData>('/name-styles')).data,
        // With the 30 s that the API keeps its answer, a change shows within a minute.
        staleTime: 30_000,
        refetchOnMount: fresh ? 'always' : true,
    });
}

export function NameStyles() {
    const { data } = useNameStyles();
    const queryClient = useQueryClient();
    const pathname = usePathname();
    // This stays mounted while people move through the site, so it looks again
    // on every page. An unchanged answer comes without a body.
    useEffect(() => {
        queryClient.refetchQueries({ queryKey: ['name-styles'], type: 'active', stale: true });
    }, [pathname, queryClient]);
    // Not on every page: it grows with the number of rated people.
    const css = useMemo(() => (data ? nameStylesCss(data) : ''), [data]);
    return css ? <style>{css}</style> : null;
}
