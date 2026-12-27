'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { arraySteps, parseArray, type ArrayAlgo, type ArrayCell, type ArrayInput, type ArrayState } from '@/lib/arraySteps';
import { cn } from '@/lib/utils';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

export const COLORS: Record<ArrayState, string> = {
    idle: 'border-muted-foreground/60 bg-background',
    compare: 'border-destructive bg-destructive/25',
    mark: 'border-warning bg-warning/35',
    done: 'border-success bg-success/25',
    skip: 'border-dashed border-muted-foreground/40 bg-muted text-muted-foreground',
};

/** What each colour means, for the colours an algorithm uses. */
const LEGEND: Record<ArrayAlgo, ArrayState[]> = {
    prefix: ['compare', 'done', 'mark'],
    diff: ['compare', 'done'],
    pair: ['compare', 'done', 'skip'],
    window: ['compare', 'mark', 'skip', 'done'],
    bound: ['compare', 'done', 'skip', 'idle'],
    answer: ['mark', 'compare', 'done', 'idle'],
    sieve: ['compare', 'done', 'mark', 'skip'],
    linear: ['compare', 'done', 'mark', 'skip'],
    visible: ['compare', 'mark', 'done', 'skip'],
    maxima: ['compare', 'mark', 'done', 'skip'],
    sparse: ['compare', 'done', 'mark'],
    kmp: ['compare', 'mark', 'done'],
    zfunc: ['compare', 'done', 'mark'],
    mo: ['mark', 'done', 'skip', 'compare'],
};

/** Tallest bar, in px. */
const BAR = 88;

export function Cell({ cell, bar }: { cell: ArrayCell; bar?: number }) {
    if (bar === undefined) {
        return (
            <div className={cn('flex h-9 min-w-0 flex-col items-center justify-center rounded border-2 text-xs font-semibold leading-none tabular-nums transition-colors motion-reduce:transition-none sm:h-10 sm:text-sm', COLORS[cell.state], cell.text.length > 6 && 'text-[10px] tracking-tight sm:text-xs')}>
                {cell.text}
                {cell.sub && <span className="mt-0.5 text-[10px] font-normal sm:text-[11px]">{cell.sub}</span>}
            </div>
        );
    }
    return (
        <div className="flex min-w-0 flex-col items-center justify-end text-xs font-semibold tabular-nums sm:text-sm" style={{ height: BAR + 22 }}>
            {cell.text}
            <div className={cn('w-full rounded-t border-2 transition-colors motion-reduce:transition-none', COLORS[cell.state])} style={{ height: 6 + bar * (BAR - 6) }} />
        </div>
    );
}

/** An algorithm on an array: rows of cells with the code's own indexes and pointers. */
export default function ArrayVisual({ algo, text: initialText, input: initial }: { algo: ArrayAlgo; text: string; input: ArrayInput }) {
    const t = useTranslations('Learn');
    const [input, setInput] = useState(initial);
    const steps = useMemo(() => arraySteps(algo, input), [algo, input]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];
    const highest = Math.max(1, ...input.values);
    // Room for the most pointers that ever share a cell, so that nothing jumps.
    const stacked = useMemo(() => Math.max(0, ...steps.flatMap((s) => s.pointers.map((p) => s.pointers.filter((q) => q.at === p.at).length))), [steps]);
    const columns = Array.from({ length: step.columns }, (_, i) => i);
    const grid = { gridTemplateColumns: `repeat(${step.columns}, minmax(0, 1fr))` };

    const apply = (text: string) => {
        const next = parseArray(algo, text);
        if (!next) return false;
        setInput(next);
        player.go(0);
        return true;
    };

    return (
        <StepPlayer
            label={t(`visual.${algo}`)}
            player={player}
            text={step.text}
            steps={steps}
            list={step.list}
            legend={LEGEND[algo].map((state) => ({ color: COLORS[state], text: t(`visual.legend.${algo}.${state}`) }))}
            form={(
                <OwnDataForm
                    multiline={initialText.includes('\n')}
                    label={t('visual.yourData')}
                    hint={t(`visual.format.${algo}`)}
                    invalid={`${t('visual.wrongData')} ${t(`visual.format.${algo}`)}`}
                    initial={initialText}
                    onApply={apply}
                />
            )}
        >
            <div aria-hidden="true" lang="vi" className="mx-auto space-y-1" style={{ maxWidth: 52 * step.columns }}>
                {step.from !== undefined && (
                    <div className="grid gap-0.5 text-center text-xs tabular-nums text-muted-foreground sm:gap-1" style={grid}>
                        {columns.map((i) => <span key={i}>{step.from! + i}</span>)}
                    </div>
                )}
                {step.rows.map((row, r) => (
                    <div key={r}>
                        {row.name && step.rows.length > 1 && <p className="text-xs text-muted-foreground">{row.name}</p>}
                        <div className="grid min-h-9 gap-0.5 sm:min-h-10 sm:gap-1" style={grid}>
                            {columns.map((i) => {
                                const cell = row.cells[i];
                                return cell ? <Cell key={i} cell={cell} bar={row.bars ? Number(cell.text) / highest : undefined} /> : <span key={i} />;
                            })}
                        </div>
                    </div>
                ))}
                {stacked > 0 && (
                    <div className="grid gap-0.5 text-center text-[11px] font-semibold leading-4 tracking-tighter sm:gap-1 sm:text-xs sm:tracking-normal" style={{ ...grid, minHeight: 16 * (stacked + 1) }}>
                        {columns.map((i) => {
                            const here = step.pointers.filter((p) => p.at === i);
                            return (
                                <div key={i}>
                                    {here.length > 0 && <div className="text-[10px]">▲</div>}
                                    {here.map((p) => <div key={p.name}>{p.name}</div>)}
                                </div>
                            );
                        })}
                    </div>
                )}
            </div>
        </StepPlayer>
    );
}
