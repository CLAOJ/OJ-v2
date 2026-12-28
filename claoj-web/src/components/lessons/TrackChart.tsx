'use client';

import { useId, useState, type CSSProperties } from 'react';
import { useTranslations } from 'next-intl';
import { CheckCircle2, CircleDot } from 'lucide-react';
import type { LessonItem } from '@/lib/lessons';
import { buildTrack, lessonsBefore, trackLessonHref, trackNext, type LessonTrack, type TrackLevel } from '@/lib/lessonTrack';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';

const COLS = 4;
const NODE = 96;
/** Room for one more line pair: "Learn first: ...". */
const TALL = 148;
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
    const [hovered, setHovered] = useState<string | null>(null);
    const [focused, setFocused] = useState<string | null>(null);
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

    const next = personal ? trackNext(track, lessons, requires)?.lesson.slug : undefined;
    const active = hovered ?? focused;
    // Changing the level can take the lesson pointed at away.
    const focus = active !== null && bySlug.has(active) ? active : null;
    const before = focus === null ? new Set<string>() : lessonsBefore(nodes, focus);
    const after = new Set(nodes.filter((n) => focus !== null && n.parents.includes(focus)).map((n) => n.lesson.slug));
    const related = (slug: string) => focus === null || slug === focus || before.has(slug) || after.has(slug);

    return (
        <div className="relative md:h-[var(--height)]" style={{ '--height': `${height - GAP}px` } as CSSProperties}>
            <svg className="absolute inset-0 hidden h-full w-full md:block" aria-hidden>
                <defs>
                    {['', '-lit'].map((kind) => (
                        <marker key={kind} id={arrow + kind} markerUnits="userSpaceOnUse" viewBox="0 0 8 8" refX="7" refY="4" markerWidth={kind ? 10 : 7} markerHeight={kind ? 10 : 7} orient="auto">
                            <path d="M0 0L8 4L0 8Z" className={kind ? 'fill-primary' : 'fill-muted-foreground'} />
                        </marker>
                    ))}
                </defs>
                {nodes.flatMap((n) => n.parents.map((p) => {
                    const from = bySlug.get(p)!;
                    // A longer arrow would run behind other boxes: the box names that
                    // lesson, and the pointer brings the labels.
                    if (n.row - from.row > 1) return null;
                    const lit = focus !== null && (p === focus || n.lesson.slug === focus || before.has(n.lesson.slug));
                    if (focus !== null && !lit) return null;
                    return (
                        <line
                            key={`${p}-${n.lesson.slug}`}
                            x1={`${centre(from.row, from.col)}%`} y1={tops[from.row] + heights[from.row]}
                            x2={`${centre(n.row, n.col)}%`} y2={tops[n.row] - 2}
                            className={lit ? 'stroke-primary' : 'stroke-muted-foreground'}
                            strokeWidth={lit ? 2 : 1.5}
                            opacity={lit ? 1 : 0.55}
                            markerEnd={`url(#${arrow}${lit ? '-lit' : ''})`}
                        />
                    );
                }))}
            </svg>
            <ol className="space-y-2 md:space-y-0" onMouseLeave={() => setHovered(null)}>
                {nodes.map(({ lesson, row, col, parents, missing }) => {
                    const titles = (slugs: string[]) => t('trackBefore', { titles: slugs.map((p) => bySlug.get(p)!.lesson.title).join(', ') });
                    const far = parents.filter((p) => row - bySlug.get(p)!.row > 1);
                    return <li
                        key={lesson.slug}
                        className={cn(
                            'relative rounded-lg border bg-card transition-opacity md:absolute md:left-[var(--x)] md:top-[var(--y)] md:h-[var(--h)] md:w-[calc(25%-0.75rem)]',
                            lesson.slug === next && 'border-2 border-primary',
                            !related(lesson.slug) && 'md:opacity-40',
                        )}
                        style={{
                            '--x': `calc(${centre(row, col) - 50 / COLS}% + 0.375rem)`,
                            '--y': `${tops[row]}px`,
                            '--h': `${heights[row]}px`,
                        } as CSSProperties}
                        onMouseEnter={() => setHovered(lesson.slug)}
                        // Not after a click, which also leaves the link focused.
                        onFocus={(e) => { if (e.target.matches(':focus-visible')) setFocused(lesson.slug); }}
                        onBlur={() => setFocused(null)}
                    >
                        {/* The link covers the whole box; links to missing lessons lie above it. */}
                        <Link
                            href={trackLessonHref(lesson.slug, track.slug, level)}
                            title={lesson.title}
                            className="block p-2.5 text-sm md:pb-1 font-medium leading-snug after:absolute after:inset-0 after:rounded-lg hover:text-primary focus-visible:outline-none focus-visible:after:ring-2 focus-visible:after:ring-ring"
                        >
                            <span className="flex items-center gap-1.5 text-xs font-normal text-muted-foreground">
                                {lesson.number}
                                {personal && lesson.is_complete && <CheckCircle2 size={14} className="text-success" role="img" aria-label={t('complete')} />}
                                {personal && !lesson.is_complete && lesson.required_solved > 0 && <CircleDot size={14} className="text-primary" role="img" aria-label={t('inProgress')} />}
                                {lesson.slug === next && <span className="font-semibold text-primary">{t('trackNext')}</span>}
                                {(before.has(lesson.slug) || after.has(lesson.slug)) && (
                                    <span
                                        aria-hidden
                                        className={cn(
                                            'ml-auto hidden whitespace-nowrap rounded px-1.5 font-medium md:block',
                                            before.has(lesson.slug) ? 'bg-primary text-primary-foreground' : 'text-primary ring-1 ring-inset ring-primary',
                                        )}
                                    >
                                        {t(before.has(lesson.slug) ? 'trackFirst' : 'trackThen')}
                                    </span>
                                )}
                            </span>
                            <span className="md:line-clamp-2">{lesson.title}</span>
                        </Link>
                        {parents.length > 0 && (
                            <p className="px-2.5 pb-2.5 text-xs text-muted-foreground md:sr-only">
                                {titles(parents)}
                            </p>
                        )}
                        {far.length > 0 && (
                            <p aria-hidden title={titles(far)} className="hidden truncate px-2.5 text-xs text-muted-foreground md:block">{titles(far)}</p>
                        )}
                        {missing.length > 0 && (
                            <p className="px-2.5 pb-2.5 text-xs leading-snug text-muted-foreground md:line-clamp-3" title={missing.map((l) => l.title).join(', ')}>
                                {t('trackMissing')}{' '}
                                {missing.map((l, i) => (
                                    <span key={l.slug}>
                                        {i > 0 && ', '}
                                        <Link href={`/learn/${l.slug}`} className="relative text-primary underline underline-offset-2">{l.title}</Link>
                                    </span>
                                ))}
                            </p>
                        )}
                    </li>;
                })}
            </ol>
        </div>
    );
}
