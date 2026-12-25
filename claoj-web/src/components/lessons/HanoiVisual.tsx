'use client';

import { useMemo, useState } from 'react';
import { useTranslations } from 'next-intl';
import { hanoiSteps, parseDisks, PEGS, type Peg } from '@/lib/hanoiSteps';
import { cn } from '@/lib/utils';
import { COLORS } from './ArrayVisual';
import { OwnDataForm, StepPlayer, usePlayer } from './StepPlayer';

/** Height of a disk, in px. */
const DISK = 26;

/** The Tower of Hanoi: the pegs, and under them the calls that are still open. */
export default function HanoiVisual({ disks: initial }: { disks: number }) {
    const t = useTranslations('Learn');
    const [disks, setDisks] = useState(initial);
    const steps = useMemo(() => hanoiSteps(disks), [disks]);
    const player = usePlayer(steps.length);
    const { text, moves, pegs, states, calls } = steps[player.at];
    const call = calls.at(-1);
    const role = (peg: Peg) => call && (peg === call.from ? 'từ' : peg === call.to ? 'sang' : 'còn lại');

    const apply = (value: string) => {
        const next = parseDisks(value);
        if (!next) return false;
        setDisks(next);
        player.go(0);
        return true;
    };

    return (
        <StepPlayer
            label={t('visual.hanoi')}
            player={player}
            text={text}
            list={`Số lần chuyển: ${moves}`}
            legend={(['compare', 'mark', 'done'] as const).map((state) => ({ color: COLORS[state], text: t(`visual.legend.hanoi.${state}`) }))}
            form={(
                <OwnDataForm
                    label={t('visual.yourData')}
                    hint={t('visual.format.hanoi')}
                    invalid={`${t('visual.wrongData')} ${t('visual.format.hanoi')}`}
                    initial={String(initial)}
                    onApply={apply}
                />
            )}
        >
            <div aria-hidden="true" lang="vi" className="mx-auto max-w-lg space-y-3">
                <div>
                    <div className="relative border-b-4 border-muted-foreground" style={{ height: (disks + 1) * DISK }}>
                        {PEGS.map((name, i) => (
                            <div key={name} className="absolute bottom-0 h-full w-1.5 -translate-x-1/2 rounded-t bg-muted-foreground/60" style={{ left: `${(100 * (2 * i + 1)) / 6}%` }} />
                        ))}
                        {states.map((state, i) => {
                            const peg = pegs.findIndex((p) => p.includes(i + 1));
                            return (
                                <div
                                    key={i}
                                    className="absolute bottom-0 left-0 w-1/3 px-1 transition-transform duration-500 motion-reduce:transition-none"
                                    style={{ height: DISK, transform: `translate(${peg * 100}%, ${-pegs[peg].indexOf(i + 1) * DISK}px)` }}
                                >
                                    {/* The card colour keeps the peg from showing through the disk. */}
                                    <div className="mx-auto h-full rounded-md bg-card" style={{ width: `${30 + (70 * (i + 1)) / disks}%` }}>
                                        <div className={cn('flex h-full items-center justify-center rounded-md border-2 text-sm font-semibold tabular-nums', COLORS[state])}>{i + 1}</div>
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                    <div className="grid grid-cols-3 pt-1 text-center text-sm">
                        {PEGS.map((name, i) => (
                            <div key={name}>
                                <span className="font-semibold">{name}</span>
                                <span className="block h-5 text-muted-foreground">{role(i as Peg)}</span>
                            </div>
                        ))}
                    </div>
                </div>
                {/* One line for each depth, so that nothing jumps. */}
                <ol className="space-y-1 text-sm">
                    {states.map((_, i) => {
                        const open = calls[i];
                        return (
                            <li key={i} className={cn('flex h-7 items-center justify-between gap-2 rounded border px-2', open ? open === call && 'border-primary font-semibold' : 'border-dashed')} style={{ marginLeft: i * 10 }}>
                                {open && <span className="whitespace-nowrap">Chuyển {open.disks} đĩa: {PEGS[open.from]} → {PEGS[open.to]}</span>}
                                {open && open.job > 0 && <span className="whitespace-nowrap text-muted-foreground">việc {open.job}</span>}
                            </li>
                        );
                    })}
                </ol>
            </div>
        </StepPlayer>
    );
}
