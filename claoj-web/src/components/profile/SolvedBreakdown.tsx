'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { Badge } from '@/components/ui/Badge';
import { Link } from '@/navigation';
import { useTopicName } from '@/lib/topicName';
import type { UserSolvedStats } from '@/types';

type Topic = UserSolvedStats['topics'][number];

// Topics listed before "Show all"; the API sends them most solved first.
const TOPICS_SHOWN = 10;

// Difficulty buckets, in problem points: 0.5 wide from 0.5, the last one
// open-ended. Almost every problem is worth 0.5 to 4 points.
const STEP = 0.5;
const FIRST = 0.5;
const LAST = 3.5;
// Tall enough that this card is a little taller than the folded topics card:
// the topics card stretches to match it, and "Show all" grows only that card.
const BAR_MAX_PX = 220;

/**
 * The topics with the highest share solved, for the profile's one-line
 * "personality". Small topics and a handful of solves would make noise, and
 * Ad hoc means "no particular topic", so it never counts as a strength.
 */
export function strongestTopics(topics: Topic[], n = 3): Topic[] {
    return topics
        .filter(tp => tp.slug !== 'adhoc' && tp.total >= 20 && tp.solved >= 5)
        .sort((a, b) => b.solved / b.total - a.solved / a.total || b.solved - a.solved)
        .slice(0, n);
}

function difficultyBuckets(rows: UserSolvedStats['difficulty']) {
    const buckets: { lo: number; solved: number }[] = [];
    for (let lo = FIRST; lo <= LAST; lo += STEP) buckets.push({ lo, solved: 0 });
    for (const r of rows) {
        const lo = Math.min(LAST, Math.max(FIRST, Math.floor(r.points / STEP) * STEP));
        buckets[Math.round((lo - FIRST) / STEP)].solved += r.solved;
    }
    return buckets;
}

const percent = (tp: Topic) => (tp.total > 0 ? Math.round((tp.solved / tp.total) * 100) : 0);

// The problems list filtered to the topic, the viewer's solved problems first.
// The problems page already offers this filter to everyone, so the link shows
// nothing new about which problem has which topic.
const topicHref = (tp: Topic) => `/problems?type=${tp.id}&sort=solved`;

/** Sidebar tags: the user's strongest topics, if they have any yet. */
export function TopicStrengths({ topics }: { topics: Topic[] }) {
    const t = useTranslations('Users');
    const topicName = useTopicName();
    const top = strongestTopics(topics);
    if (top.length === 0) return null;
    return (
        <div className="pt-2">
            <p className="text-xs font-medium text-muted-foreground" title={t('strongestTopicsHint')}>
                {t('strongestTopics')}
            </p>
            <div className="mt-1.5 flex flex-wrap justify-center gap-1.5">
                {top.map(tp => (
                    <Link
                        key={tp.slug}
                        href={topicHref(tp)}
                        title={`${topicName(tp)}: ${t('topicSolvedOf', { solved: tp.solved, total: tp.total, percent: percent(tp) })}`}
                    >
                        <Badge variant="secondary" className="font-medium hover:text-primary transition-colors">
                            {topicName(tp)}
                        </Badge>
                    </Link>
                ))}
            </div>
        </div>
    );
}

/** Solved tab: solved problems by topic (share of each topic) and by point value. */
export default function SolvedBreakdown({ stats }: { stats: UserSolvedStats }) {
    const t = useTranslations('Users');
    const topicName = useTopicName();
    const [showAll, setShowAll] = useState(false);
    const topics = showAll ? stats.topics : stats.topics.slice(0, TOPICS_SHOWN);
    const buckets = difficultyBuckets(stats.difficulty);
    const maxBucket = Math.max(1, ...buckets.map(b => b.solved));
    const card = 'flex flex-col bg-card border rounded-md p-4 shadow-sm';

    return (
        <div className="grid gap-4 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
            <section className={card}>
                <h3 className="text-base font-semibold tracking-tight">{t('solvedTopics')}</h3>
                <p className="mt-1 text-xs text-muted-foreground">{t('solvedTopicsHint')}</p>
                {/* Two columns of rows, read left to right: most solved first. Each
                    row opens the problems list for that topic. */}
                <ul className="mt-3 grid gap-x-6 gap-y-1 sm:grid-cols-2">
                    {topics.map(tp => {
                        const label = t('topicSolvedOf', { solved: tp.solved, total: tp.total, percent: percent(tp) });
                        return (
                            <li key={tp.slug} className="min-w-0">
                                <Link
                                    href={topicHref(tp)}
                                    title={`${topicName(tp)}: ${label}. ${t('topicOpenProblems')}`}
                                    className="group -mx-1.5 block rounded px-1.5 py-1 hover:bg-muted/50 transition-colors"
                                >
                                    <div className="flex items-baseline justify-between gap-3 text-sm">
                                        <span className="truncate group-hover:text-primary transition-colors">{topicName(tp)}</span>
                                        <span className="shrink-0 text-xs tabular-nums text-muted-foreground">
                                            <span className="font-medium text-foreground">{tp.solved}</span>/{tp.total}
                                            <span className="sr-only"> {label}</span>
                                        </span>
                                    </div>
                                    <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-muted">
                                        <div
                                            className="h-full rounded-full bg-primary transition-opacity group-hover:opacity-80"
                                            style={{ width: `${percent(tp)}%` }}
                                        />
                                    </div>
                                </Link>
                            </li>
                        );
                    })}
                </ul>
                {stats.topics.length > TOPICS_SHOWN && (
                    <button
                        type="button"
                        onClick={() => setShowAll(v => !v)}
                        aria-expanded={showAll}
                        className="mt-4 self-start text-xs font-medium text-muted-foreground hover:text-primary transition-colors"
                    >
                        {showAll ? t('showFewerTopics') : t('showAllTopics', { n: stats.topics.length })}
                    </button>
                )}
            </section>

            {/* lg:self-start: never stretched, so expanding the topics leaves it in place. */}
            <section className={`${card} lg:self-start`}>
                <h3 className="text-base font-semibold tracking-tight">{t('solvedDifficulty')}</h3>
                <p className="mt-1 text-xs text-muted-foreground">{t('solvedDifficultyHint')}</p>
                <div className="pt-4">
                    {/* A histogram: each bar is a 0.5-point range, so they sit edge to edge. */}
                    <ul className="flex items-end gap-0.5" style={{ height: BAR_MAX_PX + 20 }}>
                        {buckets.map((b, i) => {
                            const last = i === buckets.length - 1;
                            const label = last
                                ? t('difficultyRangeTop', { n: b.solved, lo: b.lo })
                                : t('difficultyRange', { n: b.solved, lo: b.lo, hi: b.lo + STEP });
                            return (
                                <li key={b.lo} title={label} className="group flex h-full flex-1 flex-col items-center justify-end gap-1">
                                    <span className="text-xs tabular-nums text-muted-foreground">
                                        {b.solved > 0 && b.solved}
                                        <span className="sr-only">{label}</span>
                                    </span>
                                    <span
                                        className="w-full rounded-t bg-primary transition-opacity group-hover:opacity-80"
                                        style={{ height: Math.round((b.solved / maxBucket) * BAR_MAX_PX) }}
                                    />
                                </li>
                            );
                        })}
                    </ul>
                    <div className="flex gap-0.5 border-t pt-1.5" aria-hidden>
                        {buckets.map((b, i) => (
                            <span key={b.lo} className="flex-1 whitespace-nowrap text-center text-[11px] tabular-nums text-muted-foreground">
                                {i === buckets.length - 1 ? `${b.lo}+` : `${b.lo}–${b.lo + STEP}`}
                            </span>
                        ))}
                    </div>
                </div>
            </section>
        </div>
    );
}
