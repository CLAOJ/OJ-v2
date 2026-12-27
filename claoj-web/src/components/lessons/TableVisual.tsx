'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import type { ArrayState } from '@/lib/arraySteps';
import { parseTable, tableSteps, type Table, type TableAlgo, type TableInput } from '@/lib/tableSteps';
import { Cell, COLORS } from './ArrayVisual';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

/** What each colour means, for the colours an algorithm uses. */
const LEGEND: Record<TableAlgo, ArrayState[]> = {
    coins: ['compare', 'mark', 'done'],
    mango: ['compare', 'mark', 'done'],
    streak: ['compare', 'mark', 'done'],
    paths: ['compare', 'mark', 'done', 'skip'],
    knapsack: ['compare', 'mark', 'done'],
    assign: ['compare', 'mark', 'done'],
    floyd: ['compare', 'mark', 'done'],
    sos: ['compare', 'mark', 'done'],
    split: ['compare', 'mark', 'done'],
    brackets: ['compare', 'mark', 'done'],
    euclid: ['compare', 'mark'],
    winlose: ['compare', 'mark', 'done'],
    grundy: ['compare', 'mark', 'done'],
    xorbasis: ['compare', 'mark', 'done'],
    gauss: ['compare', 'mark', 'done'],
    suffix: ['compare', 'mark', 'done'],
    digits: ['compare', 'mark', 'done', 'skip'],
    matpow: ['compare', 'mark', 'done'],
    smalllarge: ['compare', 'mark', 'done', 'skip'],
    parallel: ['compare', 'mark', 'done', 'skip'],
    fft: ['compare', 'mark', 'done'],
    lights: ['compare', 'mark', 'done'],
    stairs: ['compare', 'mark', 'done'],
    halves: ['compare', 'mark', 'done', 'skip'],
};

function Rows({ table: { title, head, rows } }: { table: Table }) {
    const columns = Math.max(...rows.map((r) => r.cells.length));
    return (
        <div>
            {title && <p className="mb-1 text-center text-xs text-muted-foreground">{title}</p>}
            <div
                className="mx-auto grid items-center gap-0.5 text-center text-xs tabular-nums text-muted-foreground sm:gap-1"
                style={{ maxWidth: 52 * (columns + 1), gridTemplateColumns: `auto repeat(${columns}, minmax(0, 1fr))` }}
            >
                {head && [<span key="corner" />, ...head.map((name) => <span key={name}>{name}</span>)]}
                {rows.map((row) => [
                    <span key={row.name} className="whitespace-nowrap pr-1 text-right">{row.name}</span>,
                    ...Array.from({ length: columns }, (_, i) => {
                        const cell = row.cells[i];
                        return <div key={`${row.name} ${i}`} className="min-w-0 text-foreground">{cell && <Cell cell={cell} />}</div>;
                    }),
                ])}
            </div>
        </div>
    );
}

/** A dynamic programming table being filled, one cell at a time. */
export default function TableVisual({ algo, text: initialText, input: initial }: { algo: TableAlgo; text: string; input: TableInput }) {
    const t = useTranslations('Learn');
    const [input, setInput] = useState(initial);
    const steps = useMemo(() => tableSteps(algo, input), [algo, input]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];

    const apply = (text: string) => {
        const next = parseTable(algo, text);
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
            <div aria-hidden="true" lang="vi" className="space-y-3">
                {step.tables.map((table, i) => <Rows key={i} table={table} />)}
            </div>
        </StepPlayer>
    );
}
