import type { AdminProblemDetail, Missing } from '@/types';

/** The parts that making a problem has, in order. */
export const PARTS = ['statement', 'settings', 'tests', 'sample', 'publish'] as const;
export type Part = typeof PARTS[number];

export const isPart = (value: unknown): value is Part => PARTS.includes(value as Part);

/** Where something that is missing can be added. */
export const PART_OF: Record<Missing, Part> = { statement: 'statement', languages: 'settings', tests: 'tests' };

type Steps = Pick<AdminProblemDetail, 'is_public' | 'missing' | 'sample' | 'is_manually_managed'>;

/** The parts of this problem; a server from before the sample code has none for it. */
export const partsOf = (problem: Steps): Part[] => PARTS.filter(part => part !== 'sample' || problem.sample);

/** An unfinished problem opens where something is missing, a ready one at its statement. */
export const firstPart = (problem: Steps): Part => PART_OF[problem.missing?.[0] ?? 'statement'];

/** The state of a part: the key of its words, and how much it matters. */
export function partState(part: Part, problem: Steps): { words: string; kind: 'done' | 'missing' | 'look' | 'plain' } {
    const lacks = problem.missing?.find(what => PART_OF[what] === part);
    if (lacks) return { words: `lacks_${lacks}`, kind: 'missing' };
    if (part === 'sample') {
        const sample = problem.sample ?? 'none';
        return { words: `sample_${sample}`, kind: sample === 'ok' ? 'done' : 'look' };
    }
    if (part === 'publish') return { words: problem.is_public ? 'public' : 'hidden', kind: problem.is_public ? 'done' : 'plain' };
    if (part === 'tests' && problem.is_manually_managed) return { words: 'byHand', kind: 'plain' };
    return { words: 'done', kind: 'done' };
}

/** What a new problem is worth; the guidance beside the field is in the messages. */
export const DEFAULT_POINTS = 2;
