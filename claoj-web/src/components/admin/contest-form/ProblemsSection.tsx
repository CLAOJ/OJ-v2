'use client';

import { useRef, useState, type ReactNode, type RefObject } from 'react';
import { useTranslations } from 'next-intl';
import { Reorder, useDragControls } from 'framer-motion';
import { GripVertical, X } from 'lucide-react';
import { EntityPicker, EntityOption } from '../EntityPicker';
import { searchProblems } from '@/lib/adminSearch';
import type { ContestProblemInput } from '@/types';

interface ProblemsSectionProps {
    problems: ContestProblemInput[];
    initialOptions?: EntityOption[];
    onChange: (problems: ContestProblemInput[]) => void;
    /** The contest-wide switch: a problem's pretest mark only counts while it is on. */
    pretestsOnly: boolean;
    onPretestsOnlyChange: (on: boolean) => void;
    /** Override the staff problem search (organization pages). */
    search?: (term: string) => Promise<EntityOption[]>;
    /** Cache namespace for the picker results. */
    queryKey?: string;
}

// The spinner is hidden because Chrome reserves room for it and crops the placeholder.
const fieldClass = 'placeholder:text-sm w-full h-11 sm:h-9 px-2 rounded-md border bg-card text-base sm:text-sm text-foreground [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none focus:outline-none focus:ring-2 focus:ring-ring/40';

/** Only the grip starts a drag, so the inputs and page scrolling keep working. */
function DraggableRow({ id, listRef, handleLabel, onMove, children }: {
    id: number;
    listRef: RefObject<HTMLUListElement | null>;
    handleLabel: string;
    onMove: (by: number) => void;
    children: ReactNode;
}) {
    const controls = useDragControls();
    return (
        <Reorder.Item
            value={id}
            dragListener={false}
            dragControls={controls}
            // Without this, holding a row at the screen edge scrolls past the list forever.
            dragConstraints={listRef}
            dragElastic={0}
            whileDrag={{ boxShadow: '0 4px 16px rgb(0 0 0 / 0.25)' }}
            className="relative grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-2 gap-y-3 bg-card px-4 py-3 @lg:grid-cols-[auto_minmax(0,1fr)_auto_auto] @lg:items-end @lg:gap-x-3 @lg:px-3"
        >
            <button
                type="button"
                aria-label={handleLabel}
                title={handleLabel}
                onPointerDown={e => controls.start(e)}
                onKeyDown={e => {
                    if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return;
                    e.preventDefault();
                    onMove(e.key === 'ArrowUp' ? -1 : 1);
                }}
                className="-ml-2 flex h-11 w-8 cursor-grab touch-none items-center justify-center rounded-md text-muted-foreground hover:text-foreground active:cursor-grabbing sm:h-9"
            >
                <GripVertical size={18} />
            </button>
            {children}
        </Reorder.Item>
    );
}

/** Row order is contest problem order. */
export function ProblemsSection({ problems, initialOptions = [], onChange, pretestsOnly, onPretestsOnlyChange, search, queryKey = 'problems' }: ProblemsSectionProps) {
    const t = useTranslations('Admin');
    const [picked, setPicked] = useState<EntityOption[]>([]);
    const listRef = useRef<HTMLUListElement>(null);

    const patch = (id: number, fields: Partial<ContestProblemInput>) =>
        onChange(problems.map(p => (p.problem_id === id ? { ...p, ...fields } : p)));
    const move = (from: number, to: number) => {
        if (to < 0 || to >= problems.length) return;
        const next = [...problems];
        next.splice(to, 0, ...next.splice(from, 1));
        onChange(next);
    };
    const parse = (value: string) => (value === '' ? undefined : Number(value));

    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-bold">{t('contestForm.problemsTitle')}</h3>
            <p className="text-sm text-muted-foreground">{t('contestForm.problemsDesc')}</p>
            {problems.length > 0 && (
                <div className="@container max-sm:-mx-6">
                <Reorder.Group
                    ref={listRef}
                    axis="y"
                    values={problems.map(p => p.problem_id)}
                    onReorder={ids => onChange(ids.map(id => problems.find(p => p.problem_id === id)!))}
                    className="divide-y rounded-md border max-sm:rounded-none max-sm:border-x-0"
                >
                    {problems.map((p, i) => {
                        const option = [...picked, ...initialOptions].find(o => o.id === p.problem_id);
                        const label = option?.label ?? `#${p.problem_id}`;
                        return (
                            <DraggableRow
                                key={p.problem_id}
                                id={p.problem_id}
                                listRef={listRef}
                                handleLabel={t('contestForm.problemMoveLabel', { label })}
                                onMove={by => move(i, i + by)}
                            >
                                <div className="flex gap-2 text-sm @lg:min-h-9 @lg:items-center">
                                    <span className="tabular-nums text-muted-foreground">{i + 1}.</span>
                                    <div className="min-w-0 [overflow-wrap:anywhere]">
                                        <span className="font-medium">{label}</span>
                                        {option?.detail && (
                                            <span className="block text-xs text-muted-foreground @lg:ml-2 @lg:inline">{option.detail}</span>
                                        )}
                                    </div>
                                </div>
                                {/* Narrow: a full-width second line. Wide: between the name and the remove button. */}
                                <div className="order-last col-span-3 grid grid-cols-[5.5rem_minmax(0,1fr)] gap-3 @lg:order-none @lg:col-span-1 @lg:grid-cols-[6rem_9rem_auto] @lg:items-end">
                                    <label className="space-y-1 text-xs text-muted-foreground">
                                        <span className="block">{t('contestForm.problemPointsLabel')}</span>
                                        <input
                                            type="number"
                                            min={0}
                                            required
                                            value={p.points ?? ''}
                                            onChange={e => patch(p.problem_id, { points: parse(e.target.value) })}
                                            className={fieldClass}
                                        />
                                    </label>
                                    <label className="space-y-1 text-xs text-muted-foreground">
                                        <span className="block">{t('contestForm.problemMaxSubmissionsLabel')}</span>
                                        <input
                                            type="number"
                                            min={1}
                                            placeholder={t('contestForm.problemUnlimited')}
                                            value={p.max_submissions ?? ''}
                                            onChange={e => patch(p.problem_id, { max_submissions: parse(e.target.value) })}
                                            className={fieldClass}
                                        />
                                    </label>
                                    <label className="col-span-2 flex min-h-11 cursor-pointer items-center gap-2 text-sm @lg:col-span-1 @lg:min-h-9 @lg:text-xs">
                                        <input
                                            type="checkbox"
                                            checked={pretestsOnly && !!p.is_pretested}
                                            onChange={e => {
                                                patch(p.problem_id, { is_pretested: e.target.checked });
                                                if (e.target.checked) onPretestsOnlyChange(true);
                                            }}
                                            className="size-5 rounded accent-primary @lg:size-4"
                                        />
                                        {t('contestForm.problemPretestLabel')}
                                    </label>
                                </div>
                                <button
                                    type="button"
                                    aria-label={t('picker.remove', { label })}
                                    onClick={() => onChange(problems.filter(x => x.problem_id !== p.problem_id))}
                                    className="-mr-2 inline-flex size-11 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground sm:size-9 @lg:mr-0"
                                >
                                    <X size={16} />
                                </button>
                            </DraggableRow>
                        );
                    })}
                </Reorder.Group>
                </div>
            )}
            {pretestsOnly && problems.some(p => p.is_pretested) && (
                <p className="text-sm text-muted-foreground">{t('contestForm.problemPretestHint')}</p>
            )}
            <EntityPicker
                id="contest-problems"
                label={t('contestForm.problemsTitle')}
                value={problems.map(p => p.problem_id)}
                onChange={(_ids, option) => {
                    if (!option) return;
                    setPicked(prev => [...prev, option]);
                    onChange([...problems, { problem_id: option.id, points: 100 }]);
                }}
                search={search ?? searchProblems}
                queryKey={queryKey}
                showSelected={false}
            />
            {problems.length > 0 && (
                <div className="text-sm text-muted-foreground">
                    {t('contestForm.selectedProblemsCount', { count: problems.length })}
                </div>
            )}
        </div>
    );
}
