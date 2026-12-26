'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { Home } from 'lucide-react';
import { gridSteps, hasStarts, type GridState } from '@/lib/gridSteps';
import { cn } from '@/lib/utils';
import { StepPlayer, usePlayer } from './StepPlayer';

const COLORS: Record<GridState | 'wall', string> = {
    idle: 'border-muted-foreground/60 bg-background',
    compare: 'border-destructive bg-destructive/25',
    mark: 'border-warning bg-warning/35',
    done: 'border-success bg-success/25',
    path: 'border-primary bg-primary text-primary-foreground',
    wall: 'border-muted-foreground bg-muted-foreground',
};

/** BFS on a garden the reader can step through, planting and clearing walls. */
export default function GridVisual({ rows: initial }: { rows: string[] }) {
    const t = useTranslations('Learn');
    const [rows, setRows] = useState(initial);
    const steps = useMemo(() => gridSteps(rows), [rows]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];
    const starts = hasStarts(rows);
    const lastRow = rows.length - 1;
    const lastColumn = rows[0].length - 1;

    const toggle = (x: number, y: number) => {
        const cell = rows[x][y] === '#' ? '.' : '#';
        setRows(rows.map((r, i) => (i === x ? r.slice(0, y) + cell + r.slice(y + 1) : r)));
        player.go(0);
    };

    return (
        <StepPlayer
            label={t('visual.grid')}
            player={player}
            text={step.text}
            steps={steps}
            list={step.list}
            legend={(['compare', 'mark', 'done', ...(starts ? [] : ['path' as const]), 'wall'] as const).map((state) => ({ color: COLORS[state], text: t(`visual.legend.grid.${state}`) }))}
        >
            <p className="text-center text-sm text-muted-foreground print:hidden">{t('visual.pickWall')}</p>
            <div className="mx-auto grid gap-1" style={{ gridTemplateColumns: `repeat(${lastColumn + 1}, minmax(0, 1fr))`, maxWidth: 52 * (lastColumn + 1) }}>
                {rows.flatMap((row, x) => [...row].map((c, y) => {
                    const { kc, state } = step.cells[x][y];
                    const home = !starts && x === lastRow && y === lastColumn;
                    const fixed = c === 'S' || home || (!starts && x + y === 0);
                    const wall = c === '#';
                    return (
                        <button
                            key={`${x} ${y}`}
                            type="button"
                            disabled={fixed}
                            aria-pressed={wall}
                            aria-label={t(home ? 'visual.home' : 'visual.cell', { row: x, column: y, distance: kc ?? '-' })}
                            onClick={() => toggle(x, y)}
                            className={cn(
                                'flex aspect-square items-center justify-center rounded border-2 font-semibold tabular-nums focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-card',
                                COLORS[wall ? 'wall' : state],
                            )}
                        >
                            {kc ?? (home && <Home size={18} aria-hidden="true" />)}
                        </button>
                    );
                }))}
            </div>
        </StepPlayer>
    );
}
