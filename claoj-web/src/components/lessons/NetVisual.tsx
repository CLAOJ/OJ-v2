'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { GRAPH_HEIGHT, GRAPH_WIDTH } from '@/lib/graphSteps';
import { netSteps, parseNet, type NetAlgo, type NetInput } from '@/lib/netSteps';
import { Edges, NODE, RADIUS, SWATCH } from './GraphVisual';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

/** What each colour means, for the colours an algorithm uses. */
const LEGEND: Record<NetAlgo, (keyof typeof SWATCH)[]> = {
    scc: ['compare', 'mark', 'done', 'skip'],
    bridge: ['compare', 'mark', 'done', 'skip'],
    matching: ['compare', 'mark', 'done'],
    flow: ['compare', 'mark', 'done', 'skip'],
    euler: ['compare', 'mark', 'done'],
    twosat: ['compare', 'mark', 'done', 'skip'],
    truck: ['compare', 'mark', 'done', 'skip'],
};
const DIRECTED: readonly NetAlgo[] = ['scc', 'flow', 'twosat'];

/** An algorithm on a graph with more to show than a search, on the lesson's sample or the reader's own data. */
export default function NetVisual({ algo, text: initialText, input: initial }: { algo: NetAlgo; text: string; input: NetInput }) {
    const t = useTranslations('Learn');
    const [input, setInput] = useState(initial);
    const steps = useMemo(() => netSteps(algo, input), [algo, input]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];

    const apply = (text: string) => {
        const next = parseNet(algo, text);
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
            legend={LEGEND[algo].map((state) => ({ color: SWATCH[state], text: t(`visual.legend.${algo}.${state}`) }))}
            form={(
                <OwnDataForm
                    multiline
                    label={t('visual.yourData')}
                    hint={t(`visual.format.${algo}`)}
                    invalid={`${t('visual.wrongData')} ${t(`visual.format.${algo}`)}`}
                    initial={initialText}
                    onApply={apply}
                />
            )}
        >
            <svg
                viewBox={`0 0 ${GRAPH_WIDTH} ${GRAPH_HEIGHT}`}
                aria-hidden="true"
                className="mx-auto block w-full max-w-lg select-none font-semibold [&_text]:[dominant-baseline:central] [&_text]:[text-anchor:middle]"
            >
                <Edges step={step} directed={DIRECTED.includes(algo)} />
                {step.nodes.map((node, i) => (
                    <g key={i}>
                        <circle cx={node.x} cy={node.y} r={RADIUS} strokeWidth={2.5} className={NODE[node.state]} />
                        <text x={node.x} y={node.y} className="fill-foreground text-[16px]">{node.text}</text>
                        {/* The outline keeps the label readable where an edge passes. */}
                        {node.label && <text x={node.lx} y={node.ly} className="fill-foreground stroke-card text-[15px] tabular-nums [paint-order:stroke] [stroke-width:4]">{node.label}</text>}
                    </g>
                ))}
                {step.captions?.map(({ x, text }) => <text key={text} x={x} y={10} className="fill-muted-foreground text-[14px] font-normal">{text}</text>)}
            </svg>
        </StepPlayer>
    );
}
