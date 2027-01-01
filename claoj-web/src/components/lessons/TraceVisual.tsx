'use client';

import { useTranslations } from 'next-intl';
import { isIndexed, type Holder, type Trace, type TraceStep } from '@/lib/traceSteps';
import { cn } from '@/lib/utils';
import { COLORS } from './ArrayVisual';
import { Screen, SourceLines } from './CodeVisual';
import { StepPlayer, usePlayer } from './StepPlayer';

/** The words at the two ends of a container. */
const ENDS: Partial<Record<Holder['kind'], [string, string]>> = {
    stack: ['đỉnh', 'đáy'],
    queue: ['đầu', 'cuối'],
    deque: ['đầu', 'cuối'],
    priority_queue: ['ra trước', 'ra sau'],
    heapq: ['ra trước', 'ra sau'],
};

const VALUE = 'min-h-8 min-w-10 max-w-full break-all rounded border-2 px-2 py-1 text-center font-mono text-sm font-semibold transition-colors motion-reduce:transition-none';

function HolderBox({ holder: { kind, name, rows, now } }: { holder: Holder }) {
    const stack = kind === 'stack';
    const [first, last] = ENDS[kind] ?? [];
    const table = rows.length > 1;
    return (
        <div data-testid={`holder-${name}`} className="text-sm">
            <p className="text-muted-foreground"><span className="font-mono">{name}</span> ({kind})</p>
            {rows[0].length === 0 ? <p className="rounded border-2 border-dashed px-2 py-1 text-center text-muted-foreground">(rỗng)</p> : (
                <div className={cn('flex items-center gap-2', stack && 'flex-col gap-0.5')}>
                    {first && <span className="shrink-0 text-xs text-muted-foreground">{first}</span>}
                    <div className="min-w-0 space-y-1 overflow-x-auto">
                        {rows.map((row, r) => {
                            const cells = row.map((value, c) => {
                                const out = c === (stack ? row.length - 1 : 0) && first && kind !== 'deque';
                                const state = now?.[0] === r && now[1] === c ? 'compare' : out ? 'done' : 'idle';
                                return (
                                    <div key={c} className="text-center">
                                        {isIndexed(kind) && r === 0 && <div className="text-xs text-muted-foreground">{c}</div>}
                                        <div data-testid="value" className={cn(VALUE, COLORS[state])}>{value}</div>
                                    </div>
                                );
                            });
                            return (
                                <div key={r} className={cn('flex gap-1', stack ? 'flex-col' : !table && 'flex-wrap')}>
                                    {table && <span className="w-4 shrink-0 self-end pb-1.5 text-xs text-muted-foreground">{r}</span>}
                                    {stack ? cells.reverse() : cells}
                                </div>
                            );
                        })}
                    </div>
                    {last && <span className="shrink-0 text-xs text-muted-foreground">{last}</span>}
                </div>
            )}
        </div>
    );
}

/** The variables, containers and screen after a step. */
function State({ step: { vars, holders, out }, all, shown }: { step: TraceStep; all: string; shown: boolean }) {
    return (
        <div data-shown={shown || undefined} className={cn('min-w-0 space-y-3 [grid-area:1/1]', !shown && 'invisible')}>
            {vars.length > 0 && (
                <div className="flex flex-wrap gap-2">
                    {vars.map(({ name, value, changed }) => (
                        <div key={name} className="max-w-full text-center">
                            <div className="font-mono text-sm">{name}</div>
                            <div data-changed={changed || undefined} className={cn(VALUE, 'whitespace-pre-wrap', COLORS[changed ? 'mark' : 'idle'])}>{value}</div>
                        </div>
                    ))}
                </div>
            )}
            {holders.map((holder) => <HolderBox key={holder.name} holder={holder} />)}
            {all && <Screen out={out} all={all} />}
        </div>
    );
}

/** Any program, run line by line: the lesson holds both the code and what each step did. */
export default function TraceVisual({ trace: { source, steps } }: { trace: Trace }) {
    const t = useTranslations('Learn');
    const player = usePlayer(steps.length);
    const { line, text } = steps[player.at];
    const uses = {
        compare: true,
        mark: steps.some((s) => s.vars.some((v) => v.changed)),
        done: steps.some((s) => s.holders.some((h) => ['stack', 'queue', 'priority_queue', 'heapq'].includes(h.kind))),
    };
    return (
        <StepPlayer
            label={t('visual.trace')}
            player={player}
            text={text}
            steps={steps}
            legend={(['compare', 'mark', 'done'] as const).filter((s) => uses[s]).map((s) => ({ color: COLORS[s], text: t(`visual.legend.trace.${s}`) }))}
        >
            <div aria-hidden="true" lang="vi" className="grid items-start gap-3 md:grid-cols-2">
                <SourceLines source={source} line={line - 1} />
                {/* Every step takes the same place, so that the buttons below do not move. */}
                <div className="grid min-w-0">
                    {steps.map((step, i) => <State key={i} step={step} all={steps.at(-1)!.out} shown={i === player.at} />)}
                </div>
            </div>
        </StepPlayer>
    );
}
