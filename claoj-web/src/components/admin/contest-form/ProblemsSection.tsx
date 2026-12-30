'use client';

import { useEffect, useRef, useState, type ReactNode, type RefObject } from 'react';
import { useTranslations } from 'next-intl';
import { Reorder, useDragControls } from 'framer-motion';
import { GripVertical, X } from 'lucide-react';
import { EntityPicker, EntityOption } from '../EntityPicker';
import { toast } from 'sonner';
import { Badge } from '@/components/ui/Badge';
import { searchProblems } from '@/lib/adminSearch';
import { apiErrorMessage } from '@/lib/apiError';
import { examApi } from '@/lib/exams';
import type { ContestProblemInput } from '@/types';

/** A result of the search: a problem, or an exam that stands for all its problems. */
type ProblemOrExam = EntityOption & { exam?: { slug: string; name: string } };
const EXAMS_SHOWN = 5;

interface ProblemsSectionProps {
    problems: ContestProblemInput[];
    initialOptions?: EntityOption[];
    onChange: (problems: ContestProblemInput[]) => void;
    /** The contest-wide switch: a problem's pretest mark only counts while it is on. */
    pretestsOnly: boolean;
    onPretestsOnlyChange: (on: boolean) => void;
    /** With delayed results there are no pretests. */
    pretestsHidden?: boolean;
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
export function ProblemsSection({ problems, initialOptions = [], onChange, pretestsOnly, onPretestsOnlyChange, pretestsHidden = false, search, queryKey = 'problems' }: ProblemsSectionProps) {
    const t = useTranslations('Admin');
    const [picked, setPicked] = useState<EntityOption[]>([]);
    const listRef = useRef<HTMLUListElement>(null);
    /** Which exam a problem came with, until the form is closed. */
    const [examOf, setExamOf] = useState<Record<number, string>>({});
    const [addedExam, setAddedExam] = useState<{ name: string; ids: number[]; already: number } | null>(null);
    const [addingExam, setAddingExam] = useState(false);
    // The list may change while an exam is being loaded.
    const latest = useRef(problems);
    useEffect(() => { latest.current = problems; }, [problems]);

    const findProblems = search ?? searchProblems;
    const searchBoth = async (term: string): Promise<ProblemOrExam[]> => {
        const [found, exams] = await Promise.all([
            findProblems(term),
            // Problems can still be added when this fails.
            examApi.list(`?search=${encodeURIComponent(term)}&page_size=${EXAMS_SHOWN}`).then(res => res.data.data).catch(() => []),
        ]);
        const options = exams.map((e, i) => ({
            id: -1 - i, // not the id of a problem
            label: e.name, tag: t('contestForm.examTag', { count: e.problem_count }), exam: { slug: e.slug, name: e.name },
        }));
        // Enter takes the first one, so a typed code comes before any exam.
        const isTyped = (o: EntityOption) => o.label.toLowerCase() === term.toLowerCase();
        return [...found.filter(isTyped), ...options, ...found.filter(o => !isTyped(o))];
    };

    const addExam = async ({ slug, name }: { slug: string; name: string }) => {
        setAddingExam(true);
        try {
            const all = (await examApi.detail(slug)).data.problems;
            const added = all.filter(p => !latest.current.some(x => x.problem_id === p.id));
            setPicked(prev => [...prev, ...added.map(p => ({ id: p.id, label: p.code, detail: p.name }))]);
            setExamOf(prev => ({ ...prev, ...Object.fromEntries(added.map(p => [p.id, name])) }));
            onChange([...latest.current, ...added.map(p => ({ problem_id: p.id, points: Math.round(p.max_score ?? 100) }))]);
            setAddedExam({ name, ids: added.map(p => p.id), already: all.length - added.length });
        } catch (err) {
            toast.error(apiErrorMessage(err, t('contestForm.examAddError')));
        }
        setAddingExam(false);
    };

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
                                        {examOf[p.problem_id] && (
                                            <Badge variant="secondary" className="mt-1 @lg:ml-2 @lg:mt-0">{t('contestForm.fromExam', { name: examOf[p.problem_id] })}</Badge>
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
                                    {!pretestsHidden && <label className="col-span-2 flex min-h-11 cursor-pointer items-center gap-2 text-sm @lg:col-span-1 @lg:min-h-9 @lg:text-xs">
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
                                    </label>}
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
            {!pretestsHidden && pretestsOnly && problems.some(p => p.is_pretested) && (
                <p className="text-sm text-muted-foreground">{t('contestForm.problemPretestHint')}</p>
            )}
            <EntityPicker
                id="contest-problems"
                label={t('contestForm.problemSearchLabel')}
                placeholder={t('contestForm.problemSearchPlaceholder')}
                value={problems.map(p => p.problem_id)}
                onChange={(_ids, option) => {
                    if (!option) return;
                    const { exam } = option as ProblemOrExam;
                    if (exam) { addExam(exam); return; }
                    setAddedExam(null);
                    setPicked(prev => [...prev, option]);
                    onChange([...problems, { problem_id: option.id, points: 100 }]);
                }}
                search={searchBoth}
                queryKey={`${queryKey}-exams`}
                showSelected={false}
                disabled={addingExam}
            />
            <div role="status" className="empty:hidden">
                {addedExam && (
                    <p className="flex flex-wrap items-center gap-x-3 text-sm">
                        <span>
                            {t('contestForm.examAdded', { count: addedExam.ids.length, name: addedExam.name })}
                            {addedExam.already > 0 && ` ${t('contestForm.examAlready', { count: addedExam.already })}`}
                        </span>
                        {addedExam.ids.length > 0 && (
                            <button
                                type="button"
                                onClick={() => {
                                    onChange(problems.filter(p => !addedExam.ids.includes(p.problem_id)));
                                    setAddedExam(null);
                                }}
                                className="inline-flex min-h-10 items-center font-medium text-primary underline-offset-4 hover:underline sm:min-h-8"
                            >
                                {t('contestForm.examUndo')}
                            </button>
                        )}
                    </p>
                )}
            </div>
            {problems.length > 0 && (
                <div className="text-sm text-muted-foreground">
                    {t('contestForm.selectedProblemsCount', { count: problems.length })}
                </div>
            )}
        </div>
    );
}
