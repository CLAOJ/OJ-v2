'use client';

import { useId, useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { codeSteps, CPP_ONLY, parseCode, type CodeAlgo, type CodeBox } from '@/lib/codeSteps';
import { cn } from '@/lib/utils';
import { COLORS } from './ArrayVisual';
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

/** The variables: in one row, or with the pointers on the left and their arrows. */
function Memory({ boxes }: { boxes: CodeBox[] }) {
    const arrow = useId();
    const pointers = boxes.filter((b) => b.pointer);
    const others = boxes.filter((b) => !b.pointer);
    const place = (box: CodeBox): [number, number] => {
        if (!pointers.length) return [40 + 72 * boxes.indexOf(box), 40];
        const column = box.pointer ? pointers : others;
        return [box.pointer ? 45 : 235, 40 + 84 * (column.indexOf(box) + (others.length - column.length) / 2)];
    };
    const width = pointers.length ? 280 : 72 * boxes.length + 8;
    const height = pointers.length ? 84 * others.length : 64;
    return (
        <svg
            viewBox={`0 0 ${width} ${height}`}
            style={{ maxWidth: width * 1.15 }}
            className="mx-auto block w-full select-none font-semibold tabular-nums [&_text]:[dominant-baseline:central] [&_text]:[text-anchor:middle]"
        >
            <marker id={arrow} viewBox="0 0 10 10" refX={9} refY={5} markerWidth={6} markerHeight={6} orient="auto">
                <path d="M0 0L10 5L0 10z" className="fill-foreground" />
            </marker>
            {boxes.map((box) => {
                const [x, y] = place(box);
                const target = box.pointer && others.find((o) => String(o.address) === box.value);
                const [tx, ty] = target ? place(target) : [0, 0];
                return (
                    <g key={box.name}>
                        <text x={x} y={y - 29} className="fill-foreground font-mono text-[16px]">{box.name}</text>
                        <rect x={x - WIDTH / 2} y={y - HEIGHT / 2} width={WIDTH} height={HEIGHT} rx={6} className={cn(BOX[box.state], '[stroke-width:2]')} />
                        {box.value !== null && <text x={x} y={y} className="fill-foreground text-[17px]">{box.value}</text>}
                        {box.address && <text x={x} y={y + 29} className="fill-muted-foreground text-[13px] font-normal">địa chỉ {box.address}</text>}
                        {target && <line x1={x + WIDTH / 2 + 3} y1={y} x2={tx - WIDTH / 2 - 4} y2={ty} markerEnd={`url(#${arrow})`} className="stroke-foreground [stroke-width:2]" />}
                    </g>
                );
            })}
        </svg>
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
    const { text, line, part, boxes, out } = steps[player.at];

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
                <pre className="overflow-x-auto rounded border bg-background py-1 font-mono text-[13px] leading-6">
                    {source.split('\n').map((code, i) => {
                        const from = i === line ? code.indexOf(part) : -1;
                        return (
                            <div key={i} className={cn('border-l-4 px-2', from < 0 ? 'border-transparent' : 'border-destructive bg-destructive/10')}>
                                {from < 0 ? code : <>{code.slice(0, from)}<mark className="rounded-sm bg-destructive/25 text-foreground">{part}</mark>{code.slice(from + part.length)}</>}
                            </div>
                        );
                    })}
                </pre>
                <div className="space-y-3">
                    <Memory boxes={boxes} />
                    <div className="text-sm">
                        <p className="text-muted-foreground">Màn hình</p>
                        {/* Room for all that will be printed, so that nothing jumps. */}
                        <pre className="rounded border bg-muted px-2 py-1 font-mono leading-5" style={{ minHeight: 10 + 20 * (steps.at(-1)!.out.split('\n').length - 1) }}>{out}</pre>
                    </div>
                </div>
            </div>
        </StepPlayer>
    );
}
