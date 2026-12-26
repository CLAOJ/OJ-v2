'use client';

import { useMemo, useState, type ReactNode } from 'react';
import { useTranslations } from 'next-intl';
import { cross, hullSteps, letter, parsePoints, turnText, type HullStep, type Point } from '@/lib/pointSteps';
import { Handle } from './Handle';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

const WIDTH = 360;
const HEIGHT = 280;
const EDGE = 26;
const RADIUS = 11;

type Color = 'idle' | 'compare' | 'mark' | 'done';
const FILL: Record<Color, string> = {
    idle: 'fill-muted stroke-muted-foreground',
    compare: 'fill-destructive/25 stroke-destructive',
    mark: 'fill-warning/35 stroke-warning',
    done: 'fill-success/25 stroke-success',
};
const SWATCH = {
    compare: 'border-destructive bg-destructive/25',
    mark: 'border-warning bg-warning/35',
    done: 'border-success bg-success/25',
};

/** How many grid lines the first points need; it stays the same while they are dragged. */
const gridFor = (points: Point[]) => ({
    columns: Math.max(8, ...points.map((p) => p.x + 1)),
    rows: Math.max(6, ...points.map((p) => p.y + 1)),
});

/** A grid of whole coordinates with points to drag; `draw` gets the place of a point. */
function PointPlane({ points, grid: { columns, rows }, color, onMove, draw }: {
    points: Point[];
    grid: ReturnType<typeof gridFor>;
    color: (i: number) => Color;
    onMove: (points: Point[]) => void;
    draw: (place: (p: Point) => [number, number]) => ReactNode;
}) {
    const t = useTranslations('Learn');
    const unit = Math.min((WIDTH - 2 * EDGE) / columns, (HEIGHT - 2 * EDGE) / rows);
    const left = (WIDTH - unit * columns) / 2;
    const bottom = (HEIGHT + unit * rows) / 2;
    const place = (p: Point): [number, number] => [left + unit * p.x, bottom - unit * p.y];
    const move = (i: number, x: number, y: number) => {
        const next = { x: Math.max(0, Math.min(columns, x)), y: Math.max(0, Math.min(rows, y)) };
        if (next.x !== points[i].x || next.y !== points[i].y) onMove(points.map((p, j) => (j === i ? next : p)));
    };
    return (
        <>
            <p className="text-center text-sm text-muted-foreground print:hidden">{t('visual.dragPoint')}</p>
            <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} className="mx-auto block w-full max-w-lg select-none font-semibold">
                <g className="stroke-muted-foreground/25">
                    {Array.from({ length: columns + 1 }, (_, i) => <line key={`x${i}`} x1={left + unit * i} x2={left + unit * i} y1={bottom} y2={bottom - unit * rows} strokeWidth={i ? 1 : 2.5} />)}
                    {Array.from({ length: rows + 1 }, (_, i) => <line key={`y${i}`} x1={left} x2={left + unit * columns} y1={bottom - unit * i} y2={bottom - unit * i} strokeWidth={i ? 1 : 2.5} />)}
                </g>
                <g textAnchor="middle" dominantBaseline="central" className="fill-muted-foreground text-[12px] font-normal tabular-nums">
                    {Array.from({ length: columns + 1 }, (_, i) => <text key={`x${i}`} x={left + unit * i} y={bottom + 18}>{i}</text>)}
                    {Array.from({ length: rows + 1 }, (_, i) => <text key={`y${i}`} x={left - 18} y={bottom - unit * i}>{i}</text>)}
                </g>
                {draw(place)}
                {points.map((p, i) => {
                    const [x, y] = place(p);
                    return (
                        <Handle
                            key={i}
                            x={x}
                            y={y}
                            label={t('visual.point', { name: letter(i), x: p.x, y: p.y })}
                            onDrag={(px, py) => move(i, Math.round((px - left) / unit), Math.round((bottom - py) / unit))}
                            onNudge={(dx, dy) => move(i, p.x + dx, p.y + dy)}
                        >
                            {/* The card's colour under the fill hides the lines that end here. */}
                            <circle cx={x} cy={y} r={RADIUS} className="fill-card" />
                            <circle cx={x} cy={y} r={RADIUS} strokeWidth={2} className={FILL[color(i)]} />
                            <text x={x} y={y} textAnchor="middle" dominantBaseline="central" className="fill-foreground text-[13px]">{letter(i)}</text>
                        </Handle>
                    );
                })}
            </svg>
        </>
    );
}

/** Three points to drag, to see which way A, B, C turns. */
export function TurnVisual({ points: initial }: { points: Point[] }) {
    const t = useTranslations('Learn');
    const [points, setPoints] = useState(initial);
    const area = cross(points[0], points[1], points[2]);
    const color = area > 0 ? 'done' : area < 0 ? 'compare' : 'mark';
    return (
        <StepPlayer
            label={t('visual.turn')}
            text={turnText(points)}
            list={`Diện tích tam giác ABC: |T| / 2 = ${String(Math.abs(area) / 2).replace('.', ',')}`}
            legend={(['done', 'compare', 'mark'] as const).map((state) => ({ color: SWATCH[state], text: t(`visual.legend.turn.${state}`) }))}
        >
            <PointPlane
                points={points}
                grid={gridFor(initial)}
                color={() => color}
                onMove={setPoints}
                draw={(place) => {
                    const [a, b, c] = points.map(place);
                    return (
                        <g className={{ done: 'text-success', compare: 'text-destructive', mark: 'text-warning' }[color]}>
                            <polygon points={[a, b, c].join(' ')} fill="currentColor" fillOpacity={0.12} />
                            <Arrow from={a} to={b} />
                            <Arrow from={b} to={c} />
                        </g>
                    );
                }}
            />
        </StepPlayer>
    );
}

function Arrow({ from: [x1, y1], to: [x2, y2] }: { from: [number, number]; to: [number, number] }) {
    const length = Math.hypot(x2 - x1, y2 - y1);
    // Points this close leave no room for an arrow.
    if (length < 2 * RADIUS + 4) return null;
    const [dx, dy] = [(x2 - x1) / length, (y2 - y1) / length];
    const at = (along: number, across = 0) => [x1 + dx * along - dy * across, y1 + dy * along + dx * across];
    const end = length - RADIUS - 1;
    const [ex, ey] = at(end - 8);
    return (
        <>
            <line x1={x1} y1={y1} x2={ex} y2={ey} stroke="currentColor" strokeWidth={4} />
            <polygon points={[at(end), at(end - 12, 7), at(end - 12, -7)].join(' ')} fill="currentColor" />
        </>
    );
}

/** Andrew's algorithm the reader can step through, on points they can drag. */
export function HullVisual({ points: initial }: { points: Point[] }) {
    const t = useTranslations('Learn');
    const [data, setData] = useState(initial);
    const [points, setPoints] = useState(initial);
    const steps = useMemo(() => hullSteps(points), [points]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];

    const move = (next: Point[]) => {
        setPoints(next);
        // At the end the reader watches the finished hull follow the point.
        player.go(player.at === player.last ? Infinity : 0);
    };
    const apply = (text: string) => {
        const next = parsePoints(text);
        if (!next) return false;
        setData(next);
        setPoints(next);
        player.go(0);
        return true;
    };
    const color = (i: number): Color => (step.turn.includes(i) ? 'compare' : !step.path.includes(i) ? 'idle' : step.closed ? 'done' : 'mark');

    return (
        <StepPlayer
            label={t('visual.hull')}
            player={player}
            text={step.text}
            steps={steps}
            list={step.list}
            legend={(['compare', 'mark', 'done'] as const).map((state) => ({ color: SWATCH[state], text: t(`visual.legend.hull.${state}`) }))}
            form={(
                <OwnDataForm
                    multiline
                    label={t('visual.yourData')}
                    hint={t('visual.format.points')}
                    invalid={`${t('visual.wrongData')} ${t('visual.format.points')}`}
                    initial={[initial.length, ...initial.map((p) => `${p.x} ${p.y}`)].join('\n')}
                    onApply={apply}
                />
            )}
        >
            <PointPlane points={points} grid={gridFor(data)} color={color} onMove={move} draw={(place) => <HullLines step={step} places={points.map(place)} />} />
        </StepPlayer>
    );
}

function HullLines({ step: { path, turn, closed }, places }: { step: HullStep; places: [number, number][] }) {
    const line = (all: number[]) => all.map((i) => places[i]).join(' ');
    if (closed) return <polygon points={line(path)} strokeWidth={4} strokeLinejoin="round" className="fill-success/15 stroke-success" />;
    return (
        <>
            <polyline points={line(path)} fill="none" strokeWidth={4} strokeLinejoin="round" className="stroke-warning" />
            <polyline points={line(turn)} fill="none" strokeWidth={4} strokeDasharray="7 5" className="stroke-destructive" />
        </>
    );
}
