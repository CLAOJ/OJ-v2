'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { labelPlaces } from '@/lib/graphSteps';
import { crossing, lineSteps, parseStations, threeLines, valueAt, type Line, type LineAlgo, type LineState, type Station, type TreeNode } from '@/lib/lineSteps';
import { letter } from '@/lib/pointSteps';
import { cn } from '@/lib/utils';
import { Handle } from './Handle';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

const WIDTH = 360;
const PLOT = 220;
const LEFT = 14;
const TOP = 12;
const ROW = 30;

const STROKE: Record<Exclude<LineState, 'hidden'>, string> = {
    idle: 'stroke-muted-foreground',
    compare: 'stroke-destructive',
    done: 'stroke-success',
    skip: 'stroke-muted-foreground/50',
};
const SWATCH = {
    mark: 'border-warning bg-warning/35',
    compare: 'border-destructive bg-destructive/25',
    done: 'border-success bg-success/25',
    idle: 'border-muted-foreground bg-muted',
    skip: 'border-dashed border-muted-foreground/50',
};

/** The box x from 0 to `right`, y from 0 to `top`, and the part of a line inside it. */
function plane(right: number, top: number) {
    const place = (x: number, y: number): [number, number] => [LEFT + (x / right) * (WIDTH - 2 * LEFT), TOP + PLOT - (y / top) * PLOT];
    const inside = (line: Line) => {
        const x1 = line.b < 0 ? -line.b / line.k : 0;
        const x2 = line.k > 0 ? Math.min(right, (top - line.b) / line.k) : right;
        return [...place(x1, valueAt(line, x1)), ...place(x2, valueAt(line, x2))];
    };
    return { place, inside };
}

function PlotLine({ at: [x1, y1, x2, y2], state }: { at: number[]; state: Exclude<LineState, 'hidden'> }) {
    return (
        <line
            x1={x1} y1={y1} x2={x2} y2={y2}
            strokeWidth={state === 'compare' || state === 'done' ? 4 : 2}
            strokeDasharray={state === 'skip' ? '4 5' : undefined}
            className={STROKE[state]}
        />
    );
}

const Axes = () => (
    <path d={`M ${LEFT} ${TOP} V ${TOP + PLOT} H ${WIDTH - LEFT}`} fill="none" strokeWidth={2} className="stroke-muted-foreground/40" />
);

/** The car rental example, one line for each station; Li Chao shows its tree below. */
export function LinesVisual({ algo, stations: initial }: { algo: LineAlgo; stations: Station[] }) {
    const t = useTranslations('Learn');
    const [stations, setStations] = useState(initial);
    const { steps, lines } = useMemo(() => lineSteps(algo, stations), [algo, stations]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];

    const right = stations[stations.length - 1].x;
    // High enough for every line where it starts, and for the lowest one at the end.
    const top = 1.1 * Math.max(...stations.slice(0, -1).map((s, i) => valueAt(lines[i], s.x)), Math.min(...lines.map((line) => valueAt(line, right))), 1);
    const { place, inside } = plane(right, top);
    const drawn = lines.map(inside);
    // The stations count as lines too, so that no label hides a value being read there.
    const labels = labelPlaces([...drawn, ...stations.map((s) => [...place(s.x, 0), ...place(s.x, top)])]).slice(0, lines.length);
    const depth = step.tree ? Math.max(...step.tree.map((node) => node.depth)) + 1 : 0;
    const bottom = TOP + PLOT + 24;

    const apply = (text: string) => {
        const next = parseStations(algo, text);
        if (!next) return false;
        setStations(next);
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
            legend={[
                ...(['compare', 'done', 'idle', 'skip'] as const).map((state) => ({ color: SWATCH[state], text: t(`visual.legend.${algo}.${state}`) })),
                ...(algo === 'lichao' ? [{ color: SWATCH.mark, text: t('visual.legend.lichao.mark') }] : []),
            ]}
            form={(
                <OwnDataForm
                    multiline
                    label={t('visual.yourData')}
                    hint={t(`visual.format.${algo}`)}
                    invalid={`${t('visual.wrongData')} ${t(`visual.format.${algo}`)}`}
                    initial={[initial.length, ...initial.map((s) => `${s.x} ${s.t} ${s.p}`)].join('\n')}
                    onApply={apply}
                />
            )}
        >
            <svg viewBox={`0 0 ${WIDTH} ${bottom + depth * ROW}`} aria-hidden="true" className="mx-auto block w-full max-w-lg select-none font-semibold [&_text]:[dominant-baseline:central] [&_text]:[text-anchor:middle]">
                <Axes />
                {stations.map((s) => {
                    const [x] = place(s.x, 0);
                    const asked = s.x === step.x;
                    return (
                        <g key={s.x}>
                            <line x1={x} x2={x} y1={TOP} y2={TOP + PLOT} strokeWidth={asked ? 2.5 : 1} strokeDasharray={asked ? undefined : '3 4'} className={asked ? 'stroke-warning' : 'stroke-muted-foreground/40'} />
                            <text x={x} y={TOP + PLOT + 11} className={cn('text-[13px] tabular-nums', asked ? 'fill-foreground' : 'fill-muted-foreground')}>{s.x}</text>
                        </g>
                    );
                })}
                {drawn.map((at, i) => {
                    const state = step.states[i];
                    return state !== 'hidden' && <PlotLine key={i} at={at} state={state} />;
                })}
                {step.x !== undefined && lines.map((line, i) => {
                    const [x, y] = place(step.x!, valueAt(line, step.x!));
                    return (step.states[i] === 'compare' || step.states[i] === 'done') && y >= TOP && y <= TOP + PLOT && <circle key={i} cx={x} cy={y} r={5} className="fill-foreground" />;
                })}
                {step.crossings.map(([x, y]) => {
                    const [cx, cy] = place(x, y);
                    return x >= 0 && x <= right && y >= 0 && y <= top && <circle key={x} cx={cx} cy={cy} r={6} strokeWidth={3} className="fill-card stroke-foreground" />;
                })}
                {labels.map(([x, y], i) => step.states[i] !== 'hidden' && (
                    <g key={i}>
                        <circle cx={x} cy={y} r={10} strokeWidth={1.5} className={cn('fill-card', STROKE[step.states[i] as Exclude<LineState, 'hidden'>])} />
                        <text x={x} y={y} className="fill-foreground text-[13px]">{i + 1}</text>
                    </g>
                ))}
                {step.tree?.map((node) => <Node key={`${node.l} ${node.r}`} node={node} stations={stations} top={bottom + node.depth * ROW} />)}
            </svg>
        </StepPlayer>
    );
}

const NODE: Record<TreeNode['state'], string> = {
    idle: 'fill-muted stroke-muted-foreground/60',
    compare: 'fill-destructive/25 stroke-destructive',
    mark: 'fill-warning/35 stroke-warning',
};

/** A tree node as a bar over its stations, with the line it holds. */
function Node({ node: { l, r, line, state }, stations, top }: { node: TreeNode; stations: Station[]; top: number }) {
    const each = (WIDTH - 2 * LEFT) / stations.length;
    const x = LEFT + each * l;
    const width = each * (r - l + 1);
    const range = l === r ? stations[l].x : `${stations[l].x}–${stations[r].x}`;
    return (
        <>
            <rect x={x + 1.5} y={top} width={width - 3} height={ROW - 5} rx={5} strokeWidth={1.5} className={NODE[state]} />
            <text x={x + width / 2} y={top + ROW / 2 - 2} className="fill-foreground text-[12px] tabular-nums">
                <tspan className="fill-muted-foreground">{range}: </tspan>
                {line === undefined ? '–' : line + 1}
            </text>
        </>
    );
}

const THREE_RIGHT = 10;
const THREE_TOP = 24;
/** Where the handles of A, B and C sit, apart so that they never cover each other. */
const HANDLE_X = [1, 5, 9];

/** Lines A, B and C to drag up and down, to see when B is never the lowest. */
export function ThreeLinesVisual({ lines: initial }: { lines: Line[] }) {
    const t = useTranslations('Learn');
    const [lines, setLines] = useState(initial);
    const { useful, text } = threeLines(lines);
    const { place, inside } = plane(THREE_RIGHT, THREE_TOP);
    const [a, b, c] = lines;
    const lowest = (x: number) => Math.min(...lines.map((line) => valueAt(line, x)));
    const bends = (useful ? [crossing(a, b), crossing(b, c)] : [crossing(a, c)]).filter((x) => x > 0 && x < THREE_RIGHT);
    const tint = [0, ...bends, THREE_RIGHT].map((x) => place(x, lowest(x)));

    const move = (i: number, to: number) => {
        const next = Math.max(0, Math.min(20, to));
        if (next !== lines[i].b) setLines(lines.map((line, j) => (j === i ? { ...line, b: next } : line)));
    };

    return (
        <StepPlayer
            label={t('visual.three')}
            text={text}
            list={lines.map(({ k, b: height }, i) => `${letter(i)}: y = ${k === 0 ? '' : k === 1 ? 'x + ' : `${k}x + `}${height}`).join(' · ')}
            legend={(['done', 'idle', 'skip'] as const).map((state) => ({ color: SWATCH[state], text: t(`visual.legend.three.${state}`) }))}
        >
            <p className="text-center text-sm text-muted-foreground print:hidden">{t('visual.dragLine')}</p>
            <svg viewBox={`0 0 ${WIDTH} ${TOP + PLOT + 24}`} className="mx-auto block w-full max-w-lg select-none font-semibold [&_text]:[dominant-baseline:central] [&_text]:[text-anchor:middle]">
                <Axes />
                {Array.from({ length: THREE_RIGHT + 1 }, (_, x) => (
                    <text key={x} x={place(x, 0)[0]} y={TOP + PLOT + 11} className="fill-muted-foreground text-[13px] tabular-nums">{x}</text>
                ))}
                <polyline points={tint.join(' ')} fill="none" strokeWidth={10} strokeLinejoin="round" className="stroke-success/40" />
                {lines.map((line, i) => <PlotLine key={i} at={inside(line)} state={i === 1 && !useful ? 'skip' : 'idle'} />)}
                {[crossing(a, b), crossing(a, c)].filter((x) => x >= 0 && x <= THREE_RIGHT && valueAt(a, x) <= THREE_TOP).map((x, i) => {
                    const [cx, cy] = place(x, valueAt(a, x));
                    return <circle key={i} cx={cx} cy={cy} r={5} className="fill-foreground" />;
                })}
                {lines.map((line, i) => {
                    // A steep line leaves the picture before its handle: hold it at the top.
                    const x = line.k ? Math.min(HANDLE_X[i], (THREE_TOP - 1 - line.b) / line.k) : HANDLE_X[i];
                    const [cx, cy] = place(x, valueAt(line, x));
                    return (
                        <Handle
                            key={i}
                            x={cx}
                            y={cy}
                            label={t('visual.line', { name: letter(i), b: line.b })}
                            onDrag={(px, py) => move(i, Math.round(((TOP + PLOT - py) / PLOT) * THREE_TOP - line.k * x))}
                            onNudge={(_, dy) => move(i, line.b + dy)}
                        >
                            <circle cx={cx} cy={cy} r={12} strokeWidth={2} className={cn('fill-card', STROKE[i === 1 && !useful ? 'skip' : 'idle'])} />
                            <text x={cx} y={cy} className="fill-foreground text-[14px]">{letter(i)}</text>
                        </Handle>
                    );
                })}
            </svg>
        </StepPlayer>
    );
}
