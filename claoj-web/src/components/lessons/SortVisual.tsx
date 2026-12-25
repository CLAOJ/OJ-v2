'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { parseValues, sortSteps, type CellState, type Sort } from '@/lib/sortSteps';
import { cn } from '@/lib/utils';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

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
    const [values, setValues] = useState(initial);
    const steps = useMemo(() => sortSteps(sort, values), [sort, values]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];
    const highest = Math.max(...values);
    const twoRows = sort === 'merge' || sort === 'insertion';
    const legend = [
        { color: COLORS.compare, text: t(sort === 'insertion' ? 'visual.inserting' : 'visual.compare') },
        ...(sort === 'selection' || sort === 'quick' ? [{ color: COLORS.mark, text: t(`visual.mark_${sort}`) }] : []),
        { color: COLORS.done, text: t('visual.done') },
    ];

    const apply = (text: string) => {
        const next = parseValues(text);
        if (!next) return false;
        setValues(next);
        player.go(0);
        return true;
    };

    return (
        <StepPlayer
            label={t(`visual.${sort}`)}
            player={player}
            text={step.text}
            legend={legend}
            form={<OwnDataForm label={t('visual.yourValues')} hint={t('visual.hint')} invalid={t('visual.invalid')} initial={initial.join(' ')} onApply={apply} />}
        >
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
        </StepPlayer>
    );
}
