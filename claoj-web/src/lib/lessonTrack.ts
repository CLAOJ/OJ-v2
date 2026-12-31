import type { LessonItem } from '@/lib/lessons';

export type TrackLevel = 1 | 2 | 3;

export interface TrackItem {
    slug: string;
    level: number;
}

// The JSON of LessonTracks in claoj/api/v2/lesson_track.go.
export interface LessonTrack {
    slug: string;
    /** Slug of its course. */
    course: string;
    title: string;
    summary: string;
    /** Markdown: why these lessons, and where to practise. */
    note: string;
    kind: 'exam' | 'topic';
    /** Every lesson up to this one counts as known; null starts from zero. */
    after: string | null;
    items: TrackItem[];
}

export interface LessonTracks {
    tracks: LessonTrack[];
    /** Lesson slug -> the lessons it builds on. */
    requires: Record<string, string[]>;
}

/** The three choices of `?muc=`; anything else is the first. */
export const trackLevel = (value: string | null): TrackLevel => (value === '2' ? 2 : value === '3' ? 3 : 1);

/** The names of the three levels, as keys of the Learn messages. */
export const LEVEL_LABELS = ['trackCore', 'trackMore', 'trackAll'] as const;

export const trackLessonHref = (slug: string, track: string, level: TrackLevel) => `/learn/${slug}?lt=${track}&muc=${level}`;

export interface TrackNode<L> {
    lesson: L;
    row: number;
    /** Place in the row, from 0. */
    col: number;
    /** Lessons of the chart just before this one: the arrows into it. */
    parents: string[];
    /** Lessons it needs that are neither in the chart nor counted as known. */
    missing: L[];
}

/** Lessons done up to a level. Like the course totals, a lesson with nothing to solve is not counted. */
export function trackCount(track: Pick<LessonTrack, 'items'>, lessons: LessonItem[], level: number) {
    const inTrack = new Set(track.items.filter((it) => it.level <= level).map((it) => it.slug));
    const counted = lessons.filter((l) => l.required_total > 0 && inTrack.has(l.slug));
    return { done: counted.filter((l) => l.is_complete).length, total: counted.length };
}

/** What to learn next: the core first, then what each further level adds. */
export function trackNext(track: Pick<LessonTrack, 'after' | 'items'>, lessons: LessonItem[], requires: Record<string, string[]>) {
    for (const level of [1, 2, 3] as const) {
        const node = buildTrack(track, lessons, requires, level).nodes.find((n) => n.lesson.required_total > 0 && !n.lesson.is_complete);
        if (node) return { lesson: node.lesson, level };
    }
    return null;
}

/** Every lesson of the chart to learn before this one, however far up. */
export function lessonsBefore<L extends Pick<LessonItem, 'slug'>>(nodes: TrackNode<L>[], slug: string): Set<string> {
    const parents = new Map(nodes.map((n) => [n.lesson.slug, n.parents]));
    const before = new Set<string>();
    const walk = (of: string) => {
        for (const p of parents.get(of) ?? []) if (!before.has(p)) { before.add(p); walk(p); }
    };
    walk(slug);
    return before;
}

/**
 * Lays a track out for one level. Nodes come in study order and fill rows of
 * `cols`; a new row starts early when a lesson builds on one in the same row,
 * so every arrow points down and reading the rows gives the study order.
 */
export function buildTrack<L extends Pick<LessonItem, 'slug'>>(
    track: Pick<LessonTrack, 'after' | 'items'>,
    lessons: L[],
    requires: Record<string, string[]>,
    level: number,
    cols = 4,
): { nodes: TrackNode<L>[]; rows: number } {
    const bySlug = new Map(lessons.map((l) => [l.slug, l]));
    const inTrack = new Set(track.items.filter((it) => it.level <= level).map((it) => it.slug));
    const start = track.after === null ? -1 : lessons.findIndex((l) => l.slug === track.after);
    const known = new Set(lessons.slice(0, start + 1).map((l) => l.slug));

    // What each lesson of the chart needs. The search stops at lessons that are in
    // the chart or known, and goes on through the others.
    const needs = new Map<string, { parents: Set<string>; missing: L[] }>();
    for (const slug of inTrack) {
        const parents = new Set<string>();
        const missing: L[] = [];
        const seen = new Set([slug]);
        const walk = (of: string) => {
            // hasOwn: "constructor" is a valid slug.
            for (const base of Object.hasOwn(requires, of) ? requires[of] : []) {
                if (seen.has(base)) continue;
                seen.add(base);
                if (inTrack.has(base)) {
                    parents.add(base);
                } else if (!known.has(base)) {
                    const lesson = bySlug.get(base);
                    if (lesson) missing.push(lesson);
                    walk(base);
                }
            }
        };
        walk(slug);
        missing.sort((a, b) => lessons.indexOf(a) - lessons.indexOf(b));
        needs.set(slug, { parents, missing });
    }

    const nodes: TrackNode<L>[] = [];
    const placed = new Map<string, TrackNode<L>>();
    const above = new Map<string, Set<string>>(); // every lesson over a node
    const visited = new Set<string>();
    let row = 0;
    let col = 0;
    const place = (lesson: L) => {
        // Also ends a cycle, which two saves at the same time could leave.
        if (visited.has(lesson.slug)) return;
        visited.add(lesson.slug);
        const { parents, missing } = needs.get(lesson.slug)!;
        for (const l of lessons) if (parents.has(l.slug)) place(l);

        const direct = [...parents].filter((p) => placed.has(p));
        if (col === cols || direct.some((p) => placed.get(p)!.row === row)) {
            row++;
            col = 0;
        }
        const node = {
            lesson, row, col: col++, missing,
            // An arrow that a longer way already says is left out.
            parents: direct.filter((p) => !direct.some((q) => above.get(q)!.has(p))),
        };
        nodes.push(node);
        placed.set(lesson.slug, node);
        above.set(lesson.slug, new Set(direct.flatMap((p) => [p, ...above.get(p)!])));
    };
    for (const l of lessons) if (inTrack.has(l.slug)) place(l);
    return { nodes, rows: nodes.length ? row + 1 : 0 };
}
