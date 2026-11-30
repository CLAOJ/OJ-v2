import type { Contest } from '@/types';

// The API has no status filter; it returns { results } sorted by recency, so the
// homepage splits the list by time window itself.
export function splitContests(contests: Contest[], now: number) {
    const ongoing: Contest[] = [];
    const upcoming: Contest[] = [];

    for (const contest of contests) {
        const start = new Date(contest.start_time).getTime();
        if (start <= now && now <= new Date(contest.end_time).getTime()) ongoing.push(contest);
        else if (start > now) upcoming.push(contest);
    }

    return { ongoing: ongoing.slice(0, 5), upcoming: upcoming.slice(0, 5) };
}
