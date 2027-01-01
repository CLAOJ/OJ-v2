'use client';

import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';
import { useMutation } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { AlertTriangle, FileUp, Loader2, Play, Save } from 'lucide-react';
import { apiErrorMessage } from '@/lib/apiError';
import CodeEditor from '@/components/ui/CodeEditor';
import { Select } from '@/components/ui/Select';
import { useLeaveGuard } from '@/hooks/useLeaveGuard';
import { problemSolutionsApi, type Expected, type ProblemSolution, type ProblemSolutions } from '@/lib/problemSolutions';
import { preferredLanguage } from '@/lib/codeDraft';
import { inputClass } from './Fold';

const MAX_SOURCE = 65536; // claoj/service/solution
const EXPECTED: Expected[] = ['TLE', 'WA', 'AC'];
type Draft = { name: string; language_id: number; source: string; expected: Expected };

const draftOf = (s: ProblemSolution): Draft => ({ name: s.name, language_id: s.language.id, source: s.source, expected: s.expected });
const same = (a: Draft, b: Draft) => a.name === b.name && a.language_id === b.language_id && a.source === b.source && a.expected === b.expected;

/** Writes one code of a problem: the sample code, or a check code with its name and what is expected of it. */
export function SolutionForm({ code, main, solution, languages, canRun, onChange, onDone, onClose, onDirty, children }: {
    code: string;
    main?: boolean;
    /** What is stored; nothing for a new one. */
    solution?: ProblemSolution;
    languages: ProblemSolutions['languages'];
    /** False while there is no test to run it on. */
    canRun: boolean;
    /** The codes as the server answers after every step. */
    onChange: (all: ProblemSolutions) => void;
    /** After a save. */
    onDone?: () => void;
    /** Closes the form of a check code. */
    onClose?: () => void;
    /** Whether something is typed that is not stored. */
    onDirty?: (dirty: boolean) => void;
    children?: ReactNode;
}) {
    const t = useTranslations('Admin.problemSample');
    const tRestriction = useTranslations('Restriction');
    const id = useId();
    const fileRef = useRef<HTMLInputElement>(null);
    const goRef = useRef<HTMLButtonElement>(null);
    const [base, setBase] = useState(solution);
    const [draft, setDraft] = useState<Draft>(solution ? draftOf(solution) : { name: '', language_id: preferredLanguage(languages)?.id ?? 0, source: '', expected: main ? 'AC' : 'TLE' });
    // The editor keeps its own text: another document is another editor.
    const [doc, setDoc] = useState(0);
    const edit = (change: Partial<Draft>) => setDraft(d => ({ ...d, ...change }));

    const dirty = base ? !same(draft, draftOf(base)) : draft.source !== '' || draft.name !== '';
    useEffect(() => { onDirty?.(dirty); });
    // Somebody saved meanwhile: take it over, unless that would lose what is typed here.
    const theirs = solution && solution.version !== base?.version ? solution : undefined;
    if (theirs && (!dirty || same(draft, draftOf(theirs)))) take(theirs);
    function take(from: ProblemSolution) {
        setBase(from);
        setDraft(draftOf(from));
        if (from.source !== draft.source) setDoc(n => n + 1);
    }

    const failed = (error: unknown) => {
        const reason = (error as { response?: { data?: { code?: string } } }).response?.data?.code;
        toast.error(reason && t.has(`refusals.${reason}`) ? t(`refusals.${reason}`) : apiErrorMessage(error, t('tryAgain'), tRestriction));
    };
    const save = useMutation({
        mutationFn: async ({ run, over }: { run: boolean; over?: ProblemSolution }) => {
            let stored = over ?? base;
            if (!stored || dirty || over) {
                const input = { ...draft, is_main: main, version: stored?.version };
                const all = stored ? await problemSolutionsApi.change(code, stored.id, input) : await problemSolutionsApi.add(code, input);
                // A new check code is the last one.
                stored = all.data.find(s => stored ? s.id === stored.id : main ? s.is_main : s === all.data[all.data.length - 1]);
                setBase(stored);
                onChange(all);
            }
            if (run && stored) onChange(await problemSolutionsApi.run(code, [stored.id]));
        },
        onSuccess: () => onDone?.(),
        onError: async error => {
            failed(error);
            // Who was late sees what is stored now.
            await problemSolutionsApi.list(code).then(onChange, () => {});
        },
    });
    useLeaveGuard(dirty && !save.isPending, t('leave'));

    const ready = draft.source.trim() !== '' && (main || draft.name.trim() !== '') && draft.language_id > 0;
    const go = () => { if (ready && !save.isPending && !theirs) save.mutate({ run: canRun }); };
    const onKey = (e: KeyboardEvent) => {
        if (!(e.ctrlKey || e.metaKey) || e.key.toLowerCase() !== 's') return;
        e.preventDefault();
        // The letter typed just before may still be on its way into the draft.
        setTimeout(() => goRef.current?.click(), 50);
    };
    const open = async (file?: File) => {
        if (!file) return;
        if (file.size > MAX_SOURCE) { toast.error(t('refusals.solution_source')); return; }
        const source = (await file.text()).replace(/\r\n/g, '\n');
        edit({ source });
        setDoc(n => n + 1);
    };

    // A language that is no longer allowed stays in view until another one is chosen.
    const gone = base && draft.language_id === base.language.id && !languages.some(l => l.id === base.language.id) ? base.language : undefined;
    const key = [...languages, ...(gone ? [gone] : [])].find(l => l.id === draft.language_id)?.key ?? '';
    return (
        <div className="space-y-4" onKeyDown={onKey}>
            {!main && (
                <div className="grid gap-4 sm:grid-cols-2">
                    <div>
                        <label htmlFor={`${id}-name`} className="mb-2 block text-sm font-medium">{t('name')}</label>
                        <input id={`${id}-name`} className={inputClass} maxLength={60} value={draft.name} placeholder={t('nameExample')} onChange={e => edit({ name: e.target.value })} />
                    </div>
                    <div>
                        <label htmlFor={`${id}-expected`} className="mb-2 block text-sm font-medium">{t('expected')}</label>
                        <Select id={`${id}-expected`} value={draft.expected} onChange={e => edit({ expected: e.target.value as Expected })}>
                            {EXPECTED.map(e => <option key={e} value={e}>{t(`expect.${e}`)}</option>)}
                        </Select>
                    </div>
                </div>
            )}
            {theirs && (
                <div role="alert" className="flex flex-wrap items-center gap-x-4 gap-y-1 rounded-md border border-warning/40 bg-warning/10 px-4 py-2.5 text-sm">
                    <AlertTriangle size={16} aria-hidden className="shrink-0 text-warning" />
                    <p className="min-w-0 flex-1 basis-60">{t('conflict')}</p>
                    <button type="button" onClick={() => take(theirs)} className="min-h-10 font-medium text-primary underline underline-offset-4 sm:min-h-8">{t('takeTheirs')}</button>
                    <button type="button" onClick={() => save.mutate({ run: canRun, over: theirs })} disabled={save.isPending} className="min-h-10 font-medium text-primary underline underline-offset-4 sm:min-h-8">{t('keepMine')}</button>
                </div>
            )}
            <div className="flex flex-wrap items-center gap-2">
                <div className="min-w-40 flex-1 sm:max-w-56">
                    <Select aria-label={t('language')} value={draft.language_id} onChange={e => edit({ language_id: Number(e.target.value) })}>
                        {gone && <option value={gone.id}>{t('languageGone', { name: gone.name })}</option>}
                        {languages.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}
                    </Select>
                </div>
                <button type="button" onClick={() => fileRef.current?.click()} className="inline-flex min-h-10 items-center gap-2 rounded-lg border px-3 text-sm font-medium hover:bg-muted">
                    <FileUp size={16} aria-hidden />{t('open')}
                </button>
                <input ref={fileRef} type="file" hidden data-testid="solution-file" onChange={e => { void open(e.target.files?.[0]); e.target.value = ''; }} />
                <div className="flex flex-wrap items-center gap-2 sm:ml-auto">
                    {onClose && <button type="button" onClick={onClose} className="min-h-10 rounded-lg px-3 text-sm font-medium hover:bg-muted">{t('close')}</button>}
                    <button
                        ref={goRef}
                        type="button"
                        onClick={go}
                        disabled={!ready || save.isPending || !!theirs || (!canRun && !dirty)}
                        className="inline-flex min-h-10 items-center gap-2 rounded-lg bg-primary px-5 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
                    >
                        {save.isPending ? <Loader2 size={16} aria-hidden className="animate-spin" /> : canRun ? <Play size={16} aria-hidden /> : <Save size={16} aria-hidden />}
                        {t(!canRun ? 'save' : dirty || !base ? 'saveRun' : 'runAgain')}
                    </button>
                </div>
            </div>
            {!canRun && <p className="text-sm text-muted-foreground">{t('noTests')}</p>}
            {children}
            <div role="group" aria-label={t('source')} className="h-96 resize-y overflow-hidden rounded-md border">
                <CodeEditor key={doc} value={draft.source} onChange={value => edit({ source: value ?? '' })} language={key} />
            </div>
        </div>
    );
}
