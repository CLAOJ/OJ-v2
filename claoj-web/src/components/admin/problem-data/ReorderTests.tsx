'use client';

import { useLayoutEffect, useRef, useState, type KeyboardEvent } from 'react';
import { useTranslations } from 'next-intl';
import { ArrowDown, ArrowUp, Loader2 } from 'lucide-react';
import { cn } from '@/lib/utils';
import { move, toOrder, type Block, type TestRow } from '@/lib/testOrder';

interface Row extends TestRow {
    order: number;
    input_file: string;
    output_file: string;
    points?: number | null;
}

interface ReorderTestsProps {
    initial: Block<Row>[];
    onSave: (order: { id: number; order: number }[]) => void;
    onCancel: () => void;
    saving: boolean;
    /** Why the last order was not saved. */
    error?: string;
}

/** Puts tests and subtasks in another order; nothing is sent before saving. */
export function ReorderTests({ initial: given, onSave, onCancel, saving, error }: ReorderTestsProps) {
    const t = useTranslations('Admin.problemData');
    // The list may be loaded again meanwhile; the changes are to what was there at the start.
    const [initial] = useState(given);
    const [blocks, setBlocks] = useState(initial);
    const [said, setSaid] = useState('');
    const rootRef = useRef<HTMLDivElement>(null);
    // Moving a row in the page takes the focus from it.
    const focus = useRef<string | null>(null);
    useLayoutEffect(() => {
        if (focus.current) rootRef.current?.querySelector<HTMLElement>(`[data-move="${focus.current}"]`)?.focus();
        focus.current = null;
    }, [blocks]);

    // Subtasks are named by their number before the changes, like tests by their files.
    const numbers = new Map(initial.filter(b => b.subtask).map((b, i) => [b.id, i + 1]));
    const nameOf = (b: Block<Row>) => b.subtask ? t('reorder.subtask', { number: numbers.get(b.id) ?? 0, count: b.tests.length }) : fileOf(b.tests[0]);
    const fileOf = (row: Row) => `${row.input_file || '—'} → ${row.output_file || '—'}`;

    const moved = (id: number, control: string, name: string, to: number, count: number) => {
        focus.current = `${id}-${control}`;
        setSaid(t('reorder.moved', { name, place: Math.min(Math.max(to, 0), count - 1) + 1, count }));
    };
    const moveBlock = (from: number, to: number, control: string) => {
        moved(blocks[from].id, control, nameOf(blocks[from]), to, blocks.length);
        setBlocks(move(blocks, from, to));
    };
    const moveTest = (at: number, from: number, to: number, control: string) => {
        const { tests } = blocks[at];
        moved(tests[from].id, control, fileOf(tests[from]), to, tests.length);
        setBlocks(blocks.map((b, i) => i === at ? { ...b, tests: move(tests, from, to) } : b));
    };
    const changed = blocks.some((b, i) => b.id !== initial[i].id || b.tests.some((test, j) => test.id !== initial[i].tests[j].id));

    return (
        <div ref={rootRef}>
            <div className="sticky top-0 z-10 space-y-2 border-b bg-card p-4">
                <p className="text-sm text-muted-foreground">{t('reorder.hint')}</p>
                {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
                <div className="flex flex-wrap gap-2">
                    <button
                        type="button"
                        onClick={() => onSave(toOrder(blocks))}
                        disabled={!changed || saving}
                        className="inline-flex min-h-10 items-center gap-2 rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
                    >
                        {saving && <Loader2 size={16} className="animate-spin" />}
                        {t('reorder.save')}
                    </button>
                    <button type="button" onClick={onCancel} disabled={saving} className="min-h-10 rounded-lg border px-4 text-sm font-medium hover:bg-muted disabled:opacity-50">
                        {t('reorder.discard')}
                    </button>
                </div>
                <p role="status" className="sr-only">{said}</p>
            </div>
            <ol className="divide-y">
                {blocks.map((block, i) => (
                    <li key={block.id}>
                        <Line id={block.id} name={nameOf(block)} strong={!!block.subtask} place={i} count={blocks.length} onMove={(to, control) => moveBlock(i, to, control)} />
                        {block.subtask && (
                            <ol className="divide-y border-t bg-muted/20 pl-6">
                                {block.tests.map((test, j) => (
                                    <li key={test.id}>
                                        <Line id={test.id} name={fileOf(test)} place={j} count={block.tests.length} onMove={(to, control) => moveTest(i, j, to, control)} />
                                    </li>
                                ))}
                            </ol>
                        )}
                    </li>
                ))}
            </ol>
        </div>
    );
}

function Line({ id, name, strong, place, count, onMove }: {
    id: number;
    name: string;
    strong?: boolean;
    place: number;
    count: number;
    onMove: (to: number, control: string) => void;
}) {
    const t = useTranslations('Admin.problemData');
    const [typed, setTyped] = useState<string | null>(null);
    const commit = () => {
        const to = Number(typed);
        setTyped(null);
        if (typed && Number.isInteger(to) && to - 1 !== place) onMove(to - 1, 'place');
    };
    const onKey = (e: KeyboardEvent) => {
        if (e.key === 'Enter') { e.preventDefault(); commit(); }
        if (e.key === 'Escape') setTyped(null);
    };
    // Not `disabled`: at either end the button must keep the focus.
    const arrow = (control: 'up' | 'down', to: number, off: boolean) => (
        <button
            type="button"
            data-move={`${id}-${control}`}
            aria-disabled={off}
            onClick={() => { if (!off) onMove(to, control); }}
            aria-label={t(`reorder.${control}`, { name })}
            title={t(`reorder.${control}`, { name })}
            className={cn('inline-flex size-10 items-center justify-center rounded-md hover:bg-muted', off && 'opacity-30 hover:bg-transparent')}
        >
            {control === 'up' ? <ArrowUp size={16} /> : <ArrowDown size={16} />}
        </button>
    );
    if (count === 1) return <div className="flex min-h-10 items-center px-4"><Name name={name} strong={strong} /></div>;
    return (
        <div className="flex items-center gap-2 px-4 py-1">
            <input
                type="text"
                inputMode="numeric"
                data-move={`${id}-place`}
                value={typed ?? String(place + 1)}
                onFocus={(e) => e.target.select()}
                onChange={(e) => setTyped(e.target.value)}
                onBlur={commit}
                onKeyDown={onKey}
                aria-label={t('reorder.place', { name, count })}
                className="h-10 w-14 shrink-0 rounded-md border bg-background text-center text-base tabular-nums outline-none focus-visible:ring-2 focus-visible:ring-ring sm:text-sm"
            />
            <Name name={name} strong={strong} />
            {arrow('up', place - 1, place === 0)}
            {arrow('down', place + 1, place === count - 1)}
        </div>
    );
}

function Name({ name, strong }: { name: string; strong?: boolean }) {
    return <span className={cn('min-w-0 flex-1', strong ? 'text-sm font-medium' : 'truncate font-mono text-xs')} title={name}>{name}</span>;
}
