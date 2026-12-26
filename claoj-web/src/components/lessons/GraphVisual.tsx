'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import {
    DIRECTED, GRAPH_HEIGHT, GRAPH_WIDTH, graphSteps, HAS_START, labelPlaces, parseGraphInput,
    type GraphAlgo, type GraphInput, type GraphState, type GraphStep,
} from '@/lib/graphSteps';
import { cn } from '@/lib/utils';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

export const RADIUS = 18;

export const NODE: Record<GraphState, string> = {
    idle: 'fill-muted stroke-muted-foreground',
    compare: 'fill-destructive/25 stroke-destructive',
    mark: 'fill-warning/35 stroke-warning',
    done: 'fill-success/25 stroke-success',
    skip: 'fill-muted stroke-muted-foreground [stroke-dasharray:4_3]',
};
/** `text-*` sets the colour that the line and its arrowhead take. */
const EDGE: Record<GraphState, { color: string; width: number; dash?: string }> = {
    idle: { color: 'text-muted-foreground', width: 1.5 },
    compare: { color: 'text-destructive', width: 4 },
    mark: { color: 'text-warning', width: 3 },
    done: { color: 'text-success', width: 4 },
    skip: { color: 'text-muted-foreground/50', width: 1.5, dash: '4 5' },
};
export const SWATCH = {
    compare: 'border-destructive bg-destructive/25',
    mark: 'border-warning bg-warning/35',
    done: 'border-success bg-success/25',
    skip: 'border-dashed border-muted-foreground/50',
};
const LEGEND: Record<GraphAlgo, (keyof typeof SWATCH)[]> = {
    dfs: ['compare', 'mark', 'done'],
    stack: ['compare', 'mark', 'done'],
    bfs: ['compare', 'mark', 'done'],
    dijkstra: ['compare', 'mark', 'done'],
    bellman: ['compare', 'mark', 'done'],
    topo: ['compare', 'mark', 'done', 'skip'],
    kruskal: ['compare', 'done', 'skip'],
    dsu: ['compare', 'done'],
};

/** Where an edge is drawn: from rim to rim, `along` it and `across` to its side. */
function edgeLine(edge: GraphStep['edges'][number], step: GraphStep) {
    const [a, b] = [step.nodes[edge.from - 1], step.nodes[edge.to - 1]];
    const length = Math.hypot(b.x - a.x, b.y - a.y);
    const [dx, dy] = [(b.x - a.x) / length, (b.y - a.y) / length];
    // Two edges in opposite directions move apart, each to its own right; two in the same direction to either side.
    const twin = step.edges.find((e) => e !== edge && e.from === edge.from && e.to === edge.to);
    const opposite = step.edges.some((e) => e.from === edge.to && e.to === edge.from);
    const aside = twin ? (step.edges.indexOf(twin) < step.edges.indexOf(edge) ? -8 : 8) : opposite ? 8 : 0;
    const at = (along: number, across = 0): [number, number] => [a.x + dx * along - dy * (aside + across), a.y + dy * along + dx * (aside + across)];
    return { at, end: length - RADIUS };
}

export function Edges({ step, directed }: { step: GraphStep; directed: boolean }) {
    const lines = step.edges.map((edge) => edgeLine(edge, step));
    const places = labelPlaces(lines.map(({ at, end }) => [...at(RADIUS), ...at(end)]));
    return (
        <>
            {step.edges.map((edge, i) => {
                const { at, end } = lines[i];
                const { color, width, dash } = EDGE[edge.state];
                if (edge.from === edge.to) {
                    // A loop hangs on the outside, where the vertex's label would be.
                    const { x, y, lx, ly } = step.nodes[edge.from - 1];
                    const out = 30 / Math.hypot(lx - x, ly - y);
                    return <circle key={i} cx={x + (lx - x) * out} cy={y + (ly - y) * out} r={12} fill="none" stroke="currentColor" strokeWidth={width} className={color} />;
                }
                const [x1, y1] = at(RADIUS);
                const [x2, y2] = at(directed ? end - 9 : end);
                return (
                    <g key={i} className={color}>
                        <line x1={x1} y1={y1} x2={x2} y2={y2} stroke="currentColor" strokeWidth={width} strokeDasharray={dash} />
                        {directed && <polygon points={[at(end - 1), at(end - 12, 6), at(end - 12, -6)].join(' ')} fill="currentColor" />}
                    </g>
                );
            })}
            {step.edges.map((edge, i) => edge.label && (
                <g key={i}>
                    <rect x={places[i][0] - 5 - 4.5 * edge.label.length} y={places[i][1] - 10} width={10 + 9 * edge.label.length} height={20} rx={4} className="fill-card" />
                    <text x={places[i][0]} y={places[i][1]} className={cn('text-[15px] tabular-nums', edge.state === 'skip' ? 'fill-muted-foreground' : 'fill-foreground')}>{edge.label}</text>
                </g>
            ))}
        </>
    );
}

/** A graph algorithm the reader can step through, start anywhere, and try on their own input. */
export default function GraphVisual({ algo, input: initial }: { algo: GraphAlgo; input: GraphInput }) {
    const t = useTranslations('Learn');
    const [input, setInput] = useState(initial);
    const [start, setStart] = useState(1);
    const steps = useMemo(() => graphSteps(algo, input, start), [algo, input, start]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];
    const canStart = HAS_START.includes(algo);
    const directed = DIRECTED.includes(algo);
    const kind = algo === 'dsu' ? 'events' : algo === 'bellman' ? 'signed' : algo === 'dijkstra' || algo === 'kruskal' ? 'weighted' : 'plain';

    const apply = (text: string) => {
        const next = parseGraphInput(algo, text);
        if (!next) return false;
        setInput(next);
        setStart(1);
        player.go(0);
        return true;
    };
    const startAt = (v: number) => {
        setStart(v);
        player.go(0);
    };

    return (
        <StepPlayer
            label={t(`visual.${algo}`)}
            player={player}
            text={step.text}
            steps={steps}
            list={step.list}
            legend={LEGEND[algo].map((state) => ({ color: SWATCH[state], text: t(`visual.legend.${algo}.${state}`) }))}
            form={(
                <OwnDataForm
                    multiline
                    label={t('visual.yourData')}
                    hint={t(`visual.format.${kind}`)}
                    invalid={`${t('visual.wrongData')} ${t(`visual.format.${kind}`)}`}
                    initial={[[initial.n, initial.rows.length], ...initial.rows].map((r) => r.join(' ')).join('\n')}
                    onApply={apply}
                />
            )}
        >
            {canStart && <p className="text-center text-sm text-muted-foreground print:hidden">{t('visual.pickStart')}</p>}
            <svg
                viewBox={`0 0 ${GRAPH_WIDTH} ${GRAPH_HEIGHT}`}
                aria-hidden={canStart ? undefined : true}
                className="mx-auto block w-full max-w-lg select-none font-semibold [&_text]:[dominant-baseline:central] [&_text]:[text-anchor:middle]"
            >
                <Edges step={step} directed={directed} />
                {step.nodes.map((node, i) => (
                    <g
                        key={i}
                        className={cn(canStart && 'cursor-pointer outline-none [&:focus-visible>circle]:stroke-ring [&:focus-visible>circle]:[stroke-width:5]')}
                        {...(canStart && {
                            role: 'button',
                            tabIndex: 0,
                            'aria-label': t('visual.startAt', { vertex: i + 1 }),
                            onClick: () => startAt(i + 1),
                            onKeyDown: (e: React.KeyboardEvent) => {
                                if (e.key !== 'Enter' && e.key !== ' ') return;
                                e.preventDefault();
                                startAt(i + 1);
                            },
                        })}
                    >
                        <circle cx={node.x} cy={node.y} r={RADIUS} strokeWidth={2.5} className={NODE[node.state]} />
                        <text x={node.x} y={node.y} className="fill-foreground text-[16px]">{i + 1}</text>
                        {node.label && <text x={node.lx} y={node.ly} className="fill-foreground text-[15px] tabular-nums">{node.label}</text>}
                    </g>
                ))}
            </svg>
        </StepPlayer>
    );
}
