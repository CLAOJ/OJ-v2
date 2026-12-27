'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { parseTree, treeSteps, type TreeAlgo, type TreeEdge, type TreeInput, type TreeNode, type TreeState } from '@/lib/treeSteps';
import { cn } from '@/lib/utils';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

const RADIUS = 16;

const NODE: Record<TreeState, string> = {
    idle: 'fill-muted stroke-muted-foreground',
    compare: 'fill-destructive/25 stroke-destructive',
    mark: 'fill-warning/35 stroke-warning',
    done: 'fill-success/25 stroke-success',
    skip: 'fill-muted stroke-muted-foreground [stroke-dasharray:4_3]',
};
const EDGE: Record<TreeState, string> = {
    idle: 'stroke-muted-foreground [stroke-width:1.5]',
    compare: 'stroke-destructive [stroke-width:4]',
    mark: 'stroke-warning [stroke-width:4]',
    done: 'stroke-success [stroke-width:4]',
    skip: 'stroke-muted-foreground/50 [stroke-dasharray:4_5]',
};
const SWATCH: Record<TreeState, string> = {
    idle: 'border-muted-foreground bg-muted',
    compare: 'border-destructive bg-destructive/25',
    mark: 'border-warning bg-warning/35',
    done: 'border-success bg-success/25',
    skip: 'border-dashed border-muted-foreground bg-muted',
};
/** What each colour means, for the colours an algorithm uses. */
const LEGEND: Record<TreeAlgo, TreeState[]> = {
    heap: ['compare', 'mark', 'done'],
    fenwick: ['compare', 'mark', 'done'],
    segment: ['compare', 'mark', 'done', 'skip'],
    lca: ['compare', 'mark', 'done'],
    trie: ['compare', 'mark', 'done'],
    treap: ['compare', 'mark', 'skip'],
    party: ['compare', 'mark', 'done'],
    reroot: ['compare', 'done', 'mark'],
    inout: ['compare', 'mark', 'done'],
    lazy: ['compare', 'mark', 'done', 'skip'],
    choose: ['compare', 'mark', 'done', 'skip'],
    crowd: ['compare', 'mark', 'done'],
    hld: ['compare', 'mark', 'done', 'skip'],
    centroid: ['compare', 'mark', 'done', 'skip'],
    aho: ['mark', 'compare', 'done'],
    persist: ['done', 'mark', 'compare', 'skip'],
};

function Edge({ edge: { from, to, text, state } }: { edge: TreeEdge }) {
    const [x, y] = [(from[0] + to[0]) / 2, (from[1] + to[1]) / 2];
    return (
        <g>
            <line x1={from[0]} y1={from[1]} x2={to[0]} y2={to[1]} className={EDGE[state]} />
            {text && <rect x={x - 8} y={y - 10} width={16} height={20} rx={4} className="fill-card" />}
            {text && <text x={x} y={y} className="fill-foreground text-[16px]">{text}</text>}
        </g>
    );
}

function Node({ node: { x, y, w, text, sub, state } }: { node: TreeNode }) {
    const height = sub ? 40 : 32;
    // The first shape hides the edges that run to the middle of the node.
    return (
        <g>
            {['fill-card', cn(NODE[state], '[stroke-width:2]')].map((color) => (w
                ? <rect key={color} x={x - w / 2} y={y - height / 2} width={w} height={height} rx={6} className={color} />
                : <circle key={color} cx={x} cy={y} r={RADIUS} className={color} />))}
            <text x={x} y={sub ? y - 7 : y} className={cn('fill-foreground', text.length > (w ? 8 : 2) ? 'text-[13px]' : 'text-[16px]')}>{text}</text>
            {sub && <text x={x} y={y + 10} className="fill-foreground text-[14px] font-normal">{sub}</text>}
        </g>
    );
}

/** A tree the reader can build, change and ask, one step at a time. */
export default function TreeVisual({ algo, text: initialText, input: initial }: { algo: TreeAlgo; text: string; input: TreeInput }) {
    const t = useTranslations('Learn');
    const [input, setInput] = useState(initial);
    const steps = useMemo(() => treeSteps(algo, input), [algo, input]);
    const player = usePlayer(steps.length);
    const step = steps[player.at];

    const apply = (text: string) => {
        const next = parseTree(algo, text);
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
                    multiline={initialText.includes('\n')}
                    label={t('visual.yourData')}
                    hint={t(`visual.format.${algo}`)}
                    invalid={`${t('visual.wrongData')} ${t(`visual.format.${algo}`)}`}
                    initial={initialText}
                    onApply={apply}
                />
            )}
        >
            <svg
                viewBox={`-2 0 ${step.width + 4} ${step.height}`}
                aria-hidden="true"
                style={{ maxWidth: step.width * 1.2 }}
                className="mx-auto block w-full select-none font-semibold tabular-nums [&_text]:[dominant-baseline:central] [&_text]:[text-anchor:middle]"
            >
                {step.edges.map((edge, i) => <Edge key={i} edge={edge} />)}
                {step.nodes.map((node, i) => <Node key={i} node={node} />)}
                {step.labels?.map((label) => <text key={label.text} x={label.x} y={label.y} className="fill-muted-foreground text-[13px] font-normal">{label.text}</text>)}
            </svg>
        </StepPlayer>
    );
}
