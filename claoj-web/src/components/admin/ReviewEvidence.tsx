'use client';

import { useTranslations } from 'next-intl';
import { Link } from '@/navigation';
import { adminHref } from '@/lib/adminLinks';
import type { ReviewEvidence as Evidence, ReviewVerdict } from '@/lib/adminApi';

// Same colours as the LLM pair verdicts on the plagiarism page.
const VERDICT_CLASS: Record<ReviewVerdict, string> = {
    likely_cheat: 'bg-destructive/15 text-destructive',
    suspicious: 'bg-warning/15 text-warning',
    clean: 'bg-success/15 text-success',
    error: 'bg-muted text-muted-foreground',
    not_reviewed: 'bg-muted text-muted-foreground',
};

const KINDS = ['ai', 'copy', 'other'] as const;

export function VerdictBadge({ verdict }: { verdict: ReviewVerdict }) {
    const t = useTranslations('Admin.review');
    return (
        <span className={`px-1.5 py-0.5 rounded text-xs font-medium whitespace-nowrap ${VERDICT_CLASS[verdict] ?? VERDICT_CLASS.not_reviewed}`}>
            {t(`verdict.${verdict}`)}
        </span>
    );
}

export function ProblemMark({ verdict }: { verdict: 'own' | 'unclear' | 'not_own' }) {
    const t = useTranslations('Admin.review');
    const cls = verdict === 'not_own' ? 'bg-destructive/15 text-destructive' : verdict === 'unclear' ? 'bg-warning/15 text-warning' : 'bg-success/15 text-success';
    return <span className={`px-1.5 py-0.5 rounded text-xs font-medium whitespace-nowrap ${cls}`}>{t(`problem.${verdict}`)}</span>;
}

export function SubmissionLink({ id }: { id: number }) {
    return (
        <Link href={adminHref.submission(id)} target="_blank" rel="noopener noreferrer" className="text-accent hover:underline tabular-nums">
            #{id}
        </Link>
    );
}

// The LLM writes evidence with inline Markdown: **bold** and `code`. Render just
// those two; everything stays React text, so nothing it echoes becomes HTML.
export function InlineMarkdown({ text }: { text: string }) {
    return (
        <span>
            {text.split(/(`[^`]+`|\*\*[^*]+\*\*)/).map((part, i) =>
                part.startsWith('`') && part.endsWith('`') && part.length > 1
                    ? <code key={i} className="rounded bg-muted px-1 font-mono text-[0.85em]">{part.slice(1, -1)}</code>
                    : part.startsWith('**') && part.endsWith('**') && part.length > 3
                        ? <strong key={i}>{part.slice(2, -2)}</strong>
                        : part,
            )}
        </span>
    );
}

export function EvidenceList({ evidence }: { evidence: Evidence[] | null }) {
    const t = useTranslations('Admin.review');
    if (!evidence?.length) return <p className="text-xs text-muted-foreground">{t('noEvidence')}</p>;
    return (
        <ul className="space-y-1.5 text-sm">
            {evidence.map((ev, i) => (
                <li key={i} className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                    <span className="text-xs rounded bg-muted px-1.5 py-0.5 text-muted-foreground">
                        {t(`kind.${KINDS.includes(ev.kind) ? ev.kind : 'other'}`)}
                    </span>
                    <InlineMarkdown text={ev.text} />
                    {ev.submissions.map(id => <SubmissionLink key={id} id={id} />)}
                </li>
            ))}
        </ul>
    );
}
