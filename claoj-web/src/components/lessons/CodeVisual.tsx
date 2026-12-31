'use client';

import { useId, useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { codeSteps, CPP_ONLY, parseCode, type CodeAlgo, type CodeBox, type CodeStep } from '@/lib/codeSteps';
import { cn } from '@/lib/utils';
import { Cell, COLORS } from './ArrayVisual';
import { useCodeLang } from './CodeTabs';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

const [WIDTH, HEIGHT] = [64, 36];

const BOX: Record<CodeBox['state'], string> = {
    idle: 'fill-background stroke-muted-foreground',
    compare: 'fill-destructive/25 stroke-destructive',
    mark: 'fill-warning/35 stroke-warning',
    done: 'fill-success/25 stroke-success',
    skip: 'fill-muted stroke-muted-foreground/50 [stroke-dasharray:4_3]',
};

/** The variables: in one row, or in two columns with arrows from the pointers on the left. */
function Memory({ boxes, row }: { boxes: CodeBox[]; row: boolean }) {
    const arrow = useId();
    // The boxes of the function come first, those of its caller last.
    const caller = boxes[boxes.length - 1].frame;
    const left = row ? [] : boxes.filter((b) => (b.frame ? b.frame !== caller : b.pointer));
    const right = boxes.filter((b) => !left.includes(b));
    const frames = left.some((b) => b.frame);
    const gap = (column: CodeBox[]) => (column.some((b) => b.address) ? 84 : 62);
    const top = frames ? 22 : 0;
    const inner = Math.max(left.length * gap(left), right.length * gap(right));
    const place = (box: CodeBox): [number, number] => {
        if (!left.length) return [40 + 72 * boxes.indexOf(box), 40];
        const column = left.includes(box) ? left : right;
        return [column === left ? 45 : 235, top + 40 + gap(column) * column.indexOf(box) + (inner - gap(column) * column.length) / 2];
    };
    const width = left.length ? 280 : 72 * boxes.length + 8;
    const height = left.length ? top + inner : 64;
    return (
        <svg
            viewBox={`0 0 ${width} ${height}`}
            style={{ maxWidth: width * 1.15 }}
            className="mx-auto block w-full select-none font-semibold tabular-nums [&_text]:[dominant-baseline:central] [&_text]:[text-anchor:middle]"
        >
            {frames && [[1, left[0].frame], [191, caller]].map(([x, name]) => (
                <g key={name}>
                    <rect x={x} y={1} width={88} height={height - 2} rx={8} className="fill-muted/50 stroke-border" />
                    <text x={Number(x) + 44} y={13} className="fill-muted-foreground text-[13px] font-normal">{name}</text>
                </g>
            ))}
            <marker id={arrow} viewBox="0 0 10 10" refX={9} refY={5} markerWidth={6} markerHeight={6} orient="auto">
                <path d="M0 0L10 5L0 10z" className="fill-foreground" />
            </marker>
            {boxes.map((box) => {
                const [x, y] = place(box);
                const target = box.pointer && right.find((o) => String(o.address) === box.value);
                const [tx, ty] = target ? place(target) : [0, 0];
                return (
                    <g key={box.name}>
                        <text x={x} y={y - 29} className="fill-foreground font-mono text-[16px]">{box.name}</text>
                        <rect x={x - WIDTH / 2} y={y - HEIGHT / 2} width={WIDTH} height={HEIGHT} rx={6} className={cn(BOX[box.state], '[stroke-width:2]')} />
                        {box.value !== null && <text x={x} y={y} className={cn('fill-foreground', box.value.length > 5 ? 'text-[15px]' : 'text-[17px]')}>{box.value}</text>}
                        {box.address && <text x={x} y={y + 29} className="fill-muted-foreground text-[13px] font-normal">địa chỉ {box.address}</text>}
                        {target && <line x1={x + WIDTH / 2 + 3} y1={y} x2={tx - WIDTH / 2 - 4} y2={ty} markerEnd={`url(#${arrow})`} className="stroke-foreground [stroke-width:2]" />}
                    </g>
                );
            })}
        </svg>
    );
}

/** The array, with its indexes or addresses and the variables that are on a cell. */
function Row({ array: { name, cells, first, pointers }, marks }: { array: NonNullable<CodeStep['array']>; marks: boolean }) {
    const grid = { gridTemplateColumns: `repeat(${cells.length}, minmax(0, 1fr))` };
    return (
        <div>
            <p className="text-sm text-muted-foreground">{name}</p>
            <div className="mx-auto grid gap-0.5 text-center text-xs tabular-nums sm:gap-1" style={{ ...grid, maxWidth: 52 * cells.length }}>
                {cells.map((cell, i) => <span key={i} className="h-4 text-muted-foreground">{cell && (first === undefined ? i : first + 4 * i)}</span>)}
                {cells.map((cell, i) => (cell ? <Cell key={i} cell={cell} /> : <span key={i} className="h-9 sm:h-10" />))}
                {marks && cells.map((_, i) => {
                    const here = pointers.filter((p) => p.at === i);
                    return (
                        <div key={i} className="h-11 font-semibold leading-4">
                            {here.length > 0 && <div className="text-[10px] leading-3">▲</div>}
                            {here.map((p) => <div key={p.name}>{p.name}</div>)}
                        </div>
                    );
                })}
            </div>
        </div>
    );
}

/** The program, with the part of a line that runs; the whole line when no part is given. */
export function SourceLines({ source, line, part = '' }: { source: string; line: number; part?: string }) {
    return (
        <pre className="overflow-x-auto rounded border bg-background py-1 font-mono text-[13px] leading-6">
            {source.split('\n').map((code, i) => {
                const from = i === line ? code.indexOf(part) : -1;
                return (
                    <div key={i} data-running={from >= 0 || undefined} className={cn('min-h-3 border-l-4 px-2', from < 0 ? 'border-transparent' : 'border-destructive bg-destructive/10')}>
                        {from < 0 || !part ? code : <>{code.slice(0, from)}<mark className="rounded-sm bg-destructive/25 text-foreground">{part}</mark>{code.slice(from + part.length)}</>}
                    </div>
                );
            })}
        </pre>
    );
}

/** What is printed so far, with room for all that will be, so that nothing jumps. */
export function Screen({ out, all }: { out: string; all: string }) {
    return (
        <div className="text-sm">
            <p className="text-muted-foreground">Màn hình</p>
            <pre data-screen className="overflow-x-auto rounded border bg-muted px-2 py-1 font-mono leading-5" style={{ minHeight: 10 + 20 * all.trimEnd().split('\n').length }}>{out}</pre>
        </div>
    );
}

/** A short program run line by line: the code, its variables and the screen. */
export default function CodeVisual({ algo, text: initialText, input: initial }: { algo: CodeAlgo; text: string; input: number[] }) {
    const t = useTranslations('Learn');
    const chosen = useCodeLang();
    const lang = CPP_ONLY.includes(algo) ? 'cpp' : chosen;
    const [input, setInput] = useState(initial);
    const { source, steps } = useMemo(() => codeSteps(algo, lang, input), [algo, lang, input]);
    const player = usePlayer(steps.length);
    const { text, line, part, boxes, array, out } = steps[player.at];

    const apply = (value: string) => {
        const next = parseCode(algo, value);
        if (!next) return false;
        setInput(next);
        player.go(0);
        return true;
    };

    return (
        <StepPlayer
            label={t(`visual.${algo}`)}
            player={player}
            text={text}
            steps={steps}
            legend={(['compare', 'mark', 'done', 'skip'] as const).map((state) => ({ color: COLORS[state], text: t(`visual.legend.code.${state}`) }))}
            form={(
                <OwnDataForm
                    label={t('visual.yourData')}
                    hint={t(`visual.format.${algo}`)}
                    invalid={`${t('visual.wrongData')} ${t(`visual.format.${algo}`)}`}
                    initial={initialText}
                    onApply={apply}
                />
            )}
        >
            <div aria-hidden="true" lang="vi" className="grid items-center gap-3 md:grid-cols-2">
                <SourceLines source={source} line={line} part={part} />
                <div className="space-y-3">
                    <Memory boxes={boxes} row={!!array} />
                    {array && <Row array={array} marks={steps.some((s) => s.array!.pointers.length > 0)} />}
                    <Screen out={out} all={steps.at(-1)!.out} />
                </div>
            </div>
        </StepPlayer>
    );
}
