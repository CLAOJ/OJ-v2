'use client';

import { useEffect, useId, useMemo, useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { ChevronLeft, ChevronRight, Pause, Play } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { parseValues, sortSteps, type CellState, type Sort } from '@/lib/sortSteps';
import { cn } from '@/lib/utils';

const STEP_MS = 1000;
/** Height of one row of bars, in px; merge and insertion sort use a second row below. */
const ROW = 128;

const COLORS: Record<CellState, string> = {
    idle: 'border-muted-foreground bg-muted',
    compare: 'border-destructive bg-destructive/25',
    mark: 'border-warning bg-warning/35',
    done: 'border-success bg-success/25',
};

/** A sort the reader can step through, play, and try on their own numbers. */
export default function SortVisual({ sort, values: initial }: { sort: Sort; values: number[] }) {
    const t = useTranslations('Learn');
    const id = useId();
    const [values, setValues] = useState(initial);
    const [text, setText] = useState(initial.join(' '));
    const [invalid, setInvalid] = useState(false);
    const [at, setAt] = useState(0);
    const [started, setStarted] = useState(false);

    const steps = useMemo(() => sortSteps(sort, values), [sort, values]);
    const last = steps.length - 1;
    const step = steps[at];
    const playing = started && at < last;
    const highest = Math.max(...values);
    const twoRows = sort === 'merge' || sort === 'insertion';
    const legend: CellState[] = sort === 'selection' || sort === 'quick' ? ['compare', 'mark', 'done'] : ['compare', 'done'];

    useEffect(() => {
        if (!playing) return;
        const timer = setTimeout(() => setAt(at + 1), STEP_MS);
        return () => clearTimeout(timer);
    }, [playing, at]);

    const go = (to: number) => {
        setStarted(false);
        setAt(to);
    };

    const play = () => {
        if (at === last) setAt(0);
        setStarted(!playing);
    };

    const apply = (event: FormEvent) => {
        event.preventDefault();
        const next = parseValues(text);
        setInvalid(!next);
        if (!next) return;
        setValues(next);
        go(0);
    };

    return (
        <div role="group" aria-label={t(`visual.${sort}`)} className="space-y-3 rounded-lg border bg-card p-3 text-card-foreground sm:p-4">
            <div data-testid="bars" aria-hidden="true" className="relative mx-auto max-w-lg" style={{ height: twoRows ? 2 * ROW : ROW }}>
                {values.map((value, i) => {
                    const cell = step.cells[i];
                    return (
                        <div
                            key={i}
                            className={cn(
                                'absolute left-0 top-0 flex flex-col items-center justify-end px-0.5 transition-[transform,opacity] duration-300 motion-reduce:transition-none sm:px-1',
                                (cell.place < step.range[0] || cell.place > step.range[1]) && 'opacity-40',
                            )}
                            style={{
                                height: ROW,
                                width: `${100 / values.length}%`,
                                transform: `translate(${cell.place * 100}%, ${cell.out ? ROW : 0}px)`,
                            }}
                        >
                            <span className="text-sm font-semibold tabular-nums">{value}</span>
                            <div
                                className={cn('w-full max-w-12 rounded-t border-2 transition-colors motion-reduce:transition-none', COLORS[cell.state])}
                                style={{ height: 8 + (value / highest) * (ROW - 40) }}
                            />
                        </div>
                    );
                })}
            </div>

            <p lang="vi" aria-live={playing ? 'off' : 'polite'} className="min-h-12 text-center">{step.text}</p>

            <div className="flex flex-wrap items-center gap-2 print:hidden">
                <Button variant="outline" size="icon" aria-label={t('visual.previous')} title={t('visual.previous')} disabled={at === 0} onClick={() => go(at - 1)}>
                    <ChevronLeft size={18} />
                </Button>
                <Button size="icon" aria-label={t(playing ? 'visual.pause' : 'visual.play')} title={t(playing ? 'visual.pause' : 'visual.play')} onClick={play}>
                    {playing ? <Pause size={18} /> : <Play size={18} />}
                </Button>
                <Button variant="outline" size="icon" aria-label={t('visual.next')} title={t('visual.next')} disabled={at === last} onClick={() => go(at + 1)}>
                    <ChevronRight size={18} />
                </Button>
                <input
                    type="range"
                    min={0}
                    max={last}
                    value={at}
                    onChange={(e) => go(Number(e.target.value))}
                    aria-label={t('visual.step')}
                    aria-valuetext={`${at}/${last}`}
                    className="order-last h-10 w-full min-w-0 accent-primary sm:order-none sm:w-auto sm:flex-1"
                />
                <span aria-hidden="true" className="ml-auto w-14 text-right text-sm tabular-nums text-muted-foreground">{at}/{last}</span>
            </div>

            <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
                {legend.map((state) => (
                    <li key={state} className="flex items-center gap-1.5">
                        <span aria-hidden="true" className={cn('h-4 w-4 rounded border-2', COLORS[state])} />
                        {t(state === 'mark' ? `visual.mark_${sort}` : state === 'compare' && sort === 'insertion' ? 'visual.inserting' : `visual.${state}`)}
                    </li>
                ))}
            </ul>

            <form onSubmit={apply} className="space-y-1 print:hidden">
                <label htmlFor={`${id}-values`} className="text-sm font-medium">{t('visual.yourValues')}</label>
                <div className="flex gap-2">
                    <Input
                        id={`${id}-values`}
                        value={text}
                        onChange={(e) => setText(e.target.value)}
                        aria-invalid={invalid}
                        aria-describedby={`${id}-hint`}
                        autoComplete="off"
                    />
                    <Button type="submit" variant="outline">{t('visual.apply')}</Button>
                </div>
                <p id={`${id}-hint`} role={invalid ? 'alert' : undefined} className={cn('text-sm', invalid ? 'text-destructive' : 'text-muted-foreground')}>
                    {t(invalid ? 'visual.invalid' : 'visual.hint')}
                </p>
            </form>
        </div>
    );
}
