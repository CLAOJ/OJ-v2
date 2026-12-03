/** Burst flags: admin list/detail shapes and the signal table. */
import type { AdminRestriction } from '@/types';
import type { Review } from '@/lib/adminApi';

export type BurstFlagStatus = 'open' | 'dismissed' | 'actioned';

export type BurstSignals = {
    problems: number;
    lifetime_share: number;
    hardness_jump: boolean;
    fingerprint_share: number;
    cascade_indent: number;
    blank_templates: number;
};

export type BurstFlagListItem = {
    id: number;
    user_id: number;
    username: string;
    problems: number;
    window_start: string;
    window_end: string;
    score: number;
    status: BurstFlagStatus;
};

export type BurstFlagListResponse = {
    data: BurstFlagListItem[];
    open_count: number;
};

export type BurstSubmission = {
    id: number;
    problem_id: number;
    problem: string;
    problem_name: string;
    time: string;
    verdict: string;
    language: string;
    source: string;
};

export type BurstReferencePlanEntry = {
    problem_id: number;
    problem: string;
    name: string;
    language: string;
    cached: boolean;
};

export type BurstReferenceReport = {
    problem: string;
    language: string;
    generated: number;
    admin: number;
    note: string;
};

// Stored by the current review run. A failed run also carries error.
export type BurstReviewReport = {
    review: Review;
    references?: BurstReferenceReport[];
    chunks: number;
    error?: string;
};

// Old report shapes (a bare array or {rows}); shown as "run the review again".
export type BurstLegacyReport = unknown[] | { rows?: unknown[]; error?: string };

export type BurstFlagDetail = {
    id: number;
    user_id: number;
    username: string;
    status: BurstFlagStatus;
    window_start: string;
    window_end: string;
    score: number;
    signals: BurstSignals;
    decision_note: string;
    decided_by: number | null;
    decided_at: string | null;
    reference_status: 'none' | 'running' | 'done' | 'failed';
    reference_report: BurstReviewReport | BurstLegacyReport | null;
    created_at: string;
    submissions: BurstSubmission[];
    restrictions: AdminRestriction[];
    reference_plan: BurstReferencePlanEntry[];
    llm_calls: number;
};

/** The review part of a stored report; null when there is none or it is an old shape. */
export function reviewReport(report: BurstFlagDetail['reference_report']): BurstReviewReport | null {
    if (typeof report !== 'object' || report === null || Array.isArray(report) || !('review' in report)) return null;
    return report as BurstReviewReport;
}

/** The error text of a stored report: a failed run's, or an enqueue failure's {error} alone. */
export function reportError(report: BurstFlagDetail['reference_report']): string | null {
    if (typeof report !== 'object' || report === null || Array.isArray(report) || 'rows' in report) return null;
    const { error } = report as { error?: unknown };
    return typeof error === 'string' && error !== '' ? error : null;
}

type Translate = (key: string, values?: Record<string, string | number>) => string;

/** Scores sort the queue only; one decimal keeps the table readable. */
export function formatScore(n: number): string {
    return n.toFixed(1);
}

export type SignalRow = { key: keyof BurstSignals; label: string; value: string };

export function signalRows(signals: BurstSignals, t: Translate): SignalRow[] {
    return [
        { key: 'problems', label: t('signals.problems'), value: String(signals.problems) },
        {
            key: 'lifetime_share',
            label: t('signals.lifetimeShare'),
            value: `${Math.round(signals.lifetime_share * 100)}%`,
        },
        { key: 'hardness_jump', label: t('signals.hardnessJump'), value: t(signals.hardness_jump ? 'yes' : 'no') },
        {
            key: 'fingerprint_share',
            label: t('signals.fingerprintShare'),
            value: `${Math.round(signals.fingerprint_share * 100)}%`,
        },
        { key: 'cascade_indent', label: t('signals.cascadeIndent'), value: String(signals.cascade_indent) },
        { key: 'blank_templates', label: t('signals.blankTemplates'), value: String(signals.blank_templates) },
    ];
}