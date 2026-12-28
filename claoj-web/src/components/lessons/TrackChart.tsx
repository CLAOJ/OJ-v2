'use client';

import { useId, useState, type CSSProperties } from 'react';
import { useTranslations } from 'next-intl';
import { CheckCircle2, CircleDot } from 'lucide-react';
import type { LessonItem } from '@/lib/lessons';
import { buildTrack, trackLessonHref, type LessonTrack, type TrackLevel } from '@/lib/lessonTrack';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';

const COLS = 4;
const NODE = 84;
/** Room for one more line pair: "Learn first: ...". */
const TALL = 136;
const GAP = 44;

interface TrackChartProps {
    track: Pick<LessonTrack, 'slug' | 'after' | 'items'>;
    lessons: LessonItem[];
    requires: Record<string, string[]>;
    level: TrackLevel;
    /** Show the reader's progress. */
    personal: boolean;
}

/** A track as a chart: positioned links with arrows, or a plain list on a phone. */
export default function TrackChart({ track, lessons, requires, level, personal }: TrackChartProps) {
    const t = useTranslations('Learn');
    const arrow = useId();
    const [active, setActive] = useState<string | null>(null);
    const { nodes, rows } = buildTrack(track, lessons, requires, level, COLS);
    const bySlug = new Map(nodes.map((n) => [n.lesson.slug, n]));

    const tops: number[] = [];
    const heights: number[] = [];
    let height = 0;
    for (let row = 0; row < rows; row++) {
        tops.push(height);
        heights.push(nodes.some((n) => n.row === row && n.missing.length > 0) ? TALL : NODE);
        height += heights[row] + GAP;
    }
    const inRow = (row: number) => nodes.filter((n) => n.row === row).length;
    // The centre of a node in percent of the width; rows are centred.
    const centre = (row: number, col: number) => (((COLS - inRow(row)) / 2 + col + 0.5) * 100) / COLS;

    const next = personal ? nodes.find((n) => n.lesson.required_total > 0 && !n.lesson.is_complete)?.lesson.slug : undefined;
    const focus = active === null ? undefined : bySlug.get(active);
    const related = (slug: string) => !focus || slug === active || focus.parents.includes(slug)
        || !!bySlug.get(slug)?.parents.includes(active!);

    return (
        <div className="relative sm:h-[var(--height)]" style={{ '--height': `${height - GAP}px` } as CSSProperties}>
            <svg className="absolute inset-0 hidden h-full w-full sm:block" aria-hidden>
                <defs>
                    <marker id={arrow} viewBox="0 0 8 8" refX="7" refY="4" markerWidth="7" markerHeight="7" orient="auto">
                        <path d="M0 0L8 4L0 8Z" className="fill-muted-foreground" />
                    </marker>
                </defs>
                {nodes.flatMap((n) => n.parents.map((p) => {
                    const from = bySlug.get(p)!;
                    const lit = !!focus && (p === active || n.lesson.slug === active);
                    return (
                        <line
                            key={`${p}-${n.lesson.slug}`}
                            x1={`${centre(from.row, from.col)}%`} y1={tops[from.row] + heights[from.row]}
                            x2={`${centre(n.row, n.col)}%`} y2={tops[n.row] - 2}
                            className={lit ? 'stroke-primary' : 'stroke-muted-foreground'}
                            strokeWidth={lit ? 2.5 : 1.5}
                            opacity={!focus ? 0.55 : lit ? 1 : 0.12}
                            markerEnd={`url(#${arrow})`}
                        />
                    );
                }))}
            </svg>
            <ol className="space-y-2 sm:space-y-0">
                {nodes.map(({ lesson, row, col, parents, missing }) => (
                    <li
                        key={lesson.slug}
                        className={cn(
                            'relative rounded-lg border bg-card transition-opacity sm:absolute sm:left-[var(--x)] sm:top-[var(--y)] sm:h-[var(--h)] sm:w-[calc(25%-0.75rem)]',
                            lesson.slug === next && 'border-2 border-primary',
                            !related(lesson.slug) && 'sm:opacity-40',
                        )}
                        style={{
                            '--x': `calc(${centre(row, col) - 50 / COLS}% + 0.375rem)`,
                            '--y': `${tops[row]}px`,
                            '--h': `${heights[row]}px`,
                        } as CSSProperties}
                        onMouseEnter={() => setActive(lesson.slug)}
                        onMouseLeave={() => setActive(null)}
                        onFocus={() => setActive(lesson.slug)}
                        onBlur={() => setActive(null)}
                    >
                        {/* The link covers the whole box; links to missing lessons lie above it. */}
                        <Link
                            href={trackLessonHref(lesson.slug, track.slug, level)}
                            title={lesson.title}
                            className="block p-2.5 text-sm font-medium leading-snug after:absolute after:inset-0 after:rounded-lg hover:text-primary focus-visible:outline-none focus-visible:after:ring-2 focus-visible:after:ring-ring"
                        >
                            <span className="flex items-center gap-1.5 text-xs font-normal text-muted-foreground">
                                {lesson.number}
                                {personal && lesson.is_complete && <CheckCircle2 size={14} className="text-success" role="img" aria-label={t('complete')} />}
                                {personal && !lesson.is_complete && lesson.required_solved > 0 && <CircleDot size={14} className="text-primary" role="img" aria-label={t('inProgress')} />}
                                {lesson.slug === next && <span className="font-semibold text-primary">{t('trackNext')}</span>}
                            </span>
                            <span className="sm:line-clamp-2">{lesson.title}</span>
                        </Link>
                        {parents.length > 0 && (
                            <p className="px-2.5 pb-2.5 text-xs text-muted-foreground sm:sr-only">
                                {t('trackBefore', { titles: parents.map((p) => bySlug.get(p)!.lesson.title).join(', ') })}
                            </p>
                        )}
                        {missing.length > 0 && (
                            <p className="px-2.5 pb-2.5 text-xs leading-snug text-muted-foreground sm:line-clamp-3" title={missing.map((l) => l.title).join(', ')}>
                                {t('trackMissing')}{' '}
                                {missing.map((l, i) => (
                                    <span key={l.slug}>
                                        {i > 0 && ', '}
                                        <Link href={`/learn/${l.slug}`} className="relative text-primary underline underline-offset-2">{l.title}</Link>
                                    </span>
                                ))}
                            </p>
                        )}
                    </li>
                ))}
            </ol>
        </div>
    );
}
