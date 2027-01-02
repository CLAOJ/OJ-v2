'use client';

import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { Loader2, Save, Trash2 } from 'lucide-react';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { problemChanged } from '@/components/admin/problem-steps/useProblemSolutions';
import { useLeaveGuard } from '@/hooks/useLeaveGuard';
import { adminProblemDataApi } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';
import { carryOver, CHECKER_GROUPS, extensionOf, FIELDS, languagesFor, parseArgs, setOption, type GradingOptions } from '@/lib/graderArgs';
import { Select } from '@/components/ui/Select';
import { FieldError } from '../FormErrorList';
import { Fold } from '../problem-steps/Fold';
import { AdvancedArgs, hintClass, labelClass, OptionField, ProgramFields } from './CheckerFields';

export interface GradingData {
    checker?: string;
    checker_args?: string;
    custom_checker?: string;
    grader?: string;
    grader_args?: string;
    custom_grader?: string;
    custom_header?: string;
    grading_options?: GradingOptions;
}

interface ConfigTabProps {
    code: string;
    data?: GradingData | null;
    /** An administrator of the organization: nothing that the judges run without a sandbox. */
    organizationOnly?: boolean;
}

// Values tiervnoj runs (claoj/problemdata/grading.go).
const GRADERS = ['standard', 'interactive', 'signature', 'output_only', 'custom_judge'];

const fileInput = 'block w-full text-base sm:text-sm text-muted-foreground file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-sm file:font-semibold file:bg-primary/10 file:text-primary hover:file:bg-primary/20';
const program = '.cpp,.cc,.c,.pas';
const header = `${program},.h,.hpp`;

type GradingFile = 'custom_checker' | 'custom_grader' | 'custom_header';
const FILES: GradingFile[] = ['custom_checker', 'custom_grader', 'custom_header'];
const nameOf = (path?: string) => path?.split('/').pop() ?? '';

const NO_OPTIONS: GradingOptions = { languages: [], kinds: [], interactor_kinds: [] };

const SAVED = ['checker', 'checker_args', 'custom_checker', 'grader', 'grader_args', 'custom_grader', 'custom_header'] as const;

// Remounts the form when the saved config changes or a save completes, so its
// fields (and file inputs) start from the server's values. New tests are no reason.
export function ConfigTab({ code, data, organizationOnly }: ConfigTabProps) {
    const [saves, setSaves] = useState(0);
    return <GradingForm key={`${saves}:${JSON.stringify(SAVED.map(k => data?.[k] ?? ''))}`} code={code} data={data} organizationOnly={organizationOnly} onSaved={() => setSaves((n) => n + 1)} />;
}

function GradingForm({ code, data, organizationOnly, onSaved }: ConfigTabProps & { onSaved: () => void }) {
    const t = useTranslations('Admin.problemData');
    const tSteps = useTranslations('Admin.problemSteps');
    const queryClient = useQueryClient();
    const options = data?.grading_options ?? NO_OPTIONS;
    const savedChecker = data?.checker || 'standard';
    const savedGrader = data?.grader || 'standard';
    const savedCheckerArgs = data?.checker_args ?? '';
    const savedGraderArgs = data?.grader_args ?? '';
    const [checker, setChecker] = useState(savedChecker);
    // The options of each type that was open, so that going back to it brings them back.
    const [checkerTexts, setCheckerTexts] = useState<Record<string, string>>({ [savedChecker]: savedCheckerArgs });
    const checkerArgs = checkerTexts[checker] ?? '';
    const setCheckerArgs = (text: string) => {
        setCheckerTexts(all => ({ ...all, [checker]: text }));
        setOptionWrong(false);
    };
    const pickChecker = (next: string) => {
        setCheckerTexts(all => next in all ? all : { ...all, [next]: carryOver(all[checker] ?? '', next) });
        setChecker(next);
        setOptionWrong(false);
    };
    const [grader, setGrader] = useState(savedGrader);
    const [graderArgs, setGraderArgs] = useState(savedGraderArgs);
    const [files, setFiles] = useState<Record<string, File | null>>({});
    const [optionWrong, setOptionWrong] = useState(false);
    /** The options before a file changed them, to go back to without it. */
    const [adjusted, setAdjusted] = useState<Partial<Record<GradingFile, { from: string; to: string }>>>({});
    const [changedTo, setChangedTo] = useState<Record<string, string>>({});
    const [attempted, setAttempted] = useState(false);

    const dirty = checker !== savedChecker || checkerArgs !== savedCheckerArgs || grader !== savedGrader || graderArgs !== savedGraderArgs
        || Object.values(files).some(Boolean) || optionWrong;
    const invalid = optionWrong || !parseArgs(checkerArgs) || (grader === 'interactive' && !parseArgs(graderArgs));
    useLeaveGuard(dirty, tSteps('leave'));

    const needed: GradingFile[] = [
        ...(checker === 'bridged' ? ['custom_checker' as const] : []),
        ...(['interactive', 'signature', 'custom_judge'].includes(grader) ? ['custom_grader' as const] : []),
        ...(grader === 'signature' ? ['custom_header' as const] : []),
    ];
    const missing = needed.filter(key => !files[key] && !data?.[key]);
    /** The state of the problem too: a new checker makes the results of its codes old. */
    const refresh = () => {
        queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
        problemChanged(queryClient, code);
    };

    /** A program in another language than the chosen one changes the language. */
    const takeFile = (key: GradingFile, file: File | null) => {
        setFiles(f => ({ ...f, [key]: file }));
        setChangedTo(c => ({ ...c, [key]: '' }));
        const interactor = key === 'custom_grader' && grader === 'interactive';
        if (key !== 'custom_checker' && !interactor) return;
        const current = interactor ? graderArgs : checkerArgs;
        const was = adjusted[key];
        const text = was?.to === current ? was.from : current;
        const put = (to: string) => {
            if (to !== current) (interactor ? setGraderArgs : setCheckerArgs)(to);
            setAdjusted(all => ({ ...all, [key]: to === text ? undefined : { from: text, to } }));
        };
        if (!file) return put(text);
        if (!interactor && extensionOf(file.name) === '.py') {
            // The judge hands every option to the Python function, which knows neither.
            return put(['lang', 'type'].reduce((args, name) => setOption(args, name, undefined, savedCheckerArgs), text));
        }
        const args = parseArgs(text);
        const fitting = languagesFor(file.name, options.languages, interactor);
        const now = args?.lang ?? 'CPP17';
        if (!args || !fitting.length || fitting.some(l => l.key === now)) return put(text);
        put(setOption(text, 'lang', fitting[0].key, interactor ? savedGraderArgs : savedCheckerArgs, 'CPP17'));
        setChangedTo(c => ({ ...c, [key]: fitting[0].name }));
    };

    const confirm = useConfirm();

    // Removing changes nothing else that was saved, but what needs the file goes back to standard.
    const remove = useMutation({
        mutationFn: (key: GradingFile) => {
            const checkerOff = key === 'custom_checker' && data?.checker === 'bridged';
            const graderOff = key === 'custom_grader' ? ['interactive', 'signature', 'custom_judge'].includes(data?.grader ?? '')
                : key === 'custom_header' && data?.grader === 'signature';
            const fd = new FormData();
            fd.append('type', 'config');
            fd.append('checker', checkerOff ? 'standard' : data?.checker || 'standard');
            fd.append('checker_args', checkerOff ? '' : data?.checker_args ?? '');
            fd.append('grader', graderOff ? 'standard' : data?.grader || 'standard');
            fd.append('grader_args', graderOff ? '' : data?.grader_args ?? '');
            fd.append('remove', key);
            return adminProblemDataApi.upload(code, fd);
        },
        onSuccess: () => {
            refresh();
            toast.success(t('gradingFileRemoved'));
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('fileDeleteFailed'))),
    });
    // A Python file is not theirs to replace or delete.
    const staffs = (key: GradingFile) => !!organizationOnly && nameOf(data?.[key]).toLowerCase().endsWith('.py');
    const uploaded = FILES.filter((key) => data?.[key]);

    const save = useMutation({
        mutationFn: () => {
            const fd = new FormData();
            fd.append('type', 'config');
            fd.append('checker', checker);
            fd.append('checker_args', checkerArgs);
            fd.append('grader', grader);
            fd.append('grader_args', graderArgs);
            for (const [k, f] of Object.entries(files)) if (f) fd.append(k, f);
            return adminProblemDataApi.upload(code, fd);
        },
        onSuccess: () => {
            onSaved();
            refresh();
            toast.success(t('gradingSaved'));
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('gradingSaveFailed'))),
    });

    const fileRow = (key: GradingFile, label: string) => (
        <div>
            <label htmlFor={`config-file-${key}`} className={labelClass}>{label}</label>
            {data?.[key] && <div className="text-xs text-muted-foreground mb-2">{t('currentFile')}: <code>{nameOf(data[key])}</code></div>}
            <input id={`config-file-${key}`} type="file" disabled={staffs(key)} className={fileInput}
                aria-invalid={attempted && missing.includes(key)} aria-describedby={attempted && missing.includes(key) ? `config-file-${key}-error` : undefined}
                accept={(key === 'custom_header' ? header : program) + (organizationOnly ? '' : ',.py')}
                onChange={(e) => takeFile(key, e.target.files?.[0] || null)} />
            <FieldError id={`config-file-${key}`} message={attempted && missing.includes(key) ? t('fileNeeded') : undefined} />
            {changedTo[key] && <p role="status" className="mt-1 text-xs text-warning">{t('languageChanged', { language: changedTo[key] })}</p>}
        </div>
    );
    const fileName = (key: GradingFile) => files[key]?.name ?? nameOf(data?.[key]);
    const checkers: string[] = Object.values(CHECKER_GROUPS).flat();

    return (
        <div className="space-y-4">
            {organizationOnly && <p className="text-sm text-muted-foreground">{t('sandboxOnly')}</p>}
            <div className="p-4 sm:p-6 border rounded-xl space-y-4">
                <h3 className="font-semibold text-lg">{t('checkerConfigTitle')}</h3>
                <div>
                    <label htmlFor="checker-type" className={labelClass}>{t('checkerTypeLabel')}</label>
                    <Select id="checker-type" value={checker} aria-describedby="checker-type-hint" onChange={(e) => pickChecker(e.target.value)}>
                        {!checkers.includes(savedChecker) && <option value={savedChecker}>{t('notOffered', { value: savedChecker })}</option>}
                        {Object.entries(CHECKER_GROUPS).map(([group, types]) => (
                            <optgroup key={group} label={t(`checkerGroups.${group}`)}>
                                {types.map(c => <option key={c} value={c}>{c === 'bridged' ? t(organizationOnly ? 'ownCheckerCompiled' : 'ownChecker') : `${t(`checkerNames.${c}`)} (${c})`}</option>)}
                            </optgroup>
                        ))}
                    </Select>
                    {checkers.includes(checker) && <p id="checker-type-hint" className={hintClass}>{t(`checkerHints.${checker}`)}</p>}
                </div>
                {checker === 'bridged' ? (
                    <ProgramFields id="checker" file={fileName('custom_checker')} options={options} text={checkerArgs} saved={savedCheckerArgs} onText={setCheckerArgs}>
                        {fileRow('custom_checker', t(organizationOnly ? 'checkerFileCompiled' : 'checkerFileLabel'))}
                    </ProgramFields>
                ) : (
                    <OptionField key={checker} checker={checker} text={checkerArgs} saved={checker === savedChecker ? savedCheckerArgs : ''} onText={setCheckerArgs} onWrong={setOptionWrong} />
                )}
                <AdvancedArgs id="checker-args" label={t('checkerArgsLabel')} fields={FIELDS[checker]} text={checkerArgs} onText={setCheckerArgs} />
            </div>

            <Fold title={t('graderConfigTitle')} set={data?.grader && data.grader !== 'standard' ? t(`graderNames.${data.grader}`) : undefined}>
                <div>
                    <label htmlFor="grader-type" className={labelClass}>{t('graderTypeLabel')}</label>
                    <Select id="grader-type" value={grader} aria-describedby="grader-type-hint" onChange={(e) => setGrader(e.target.value)}>
                        {GRADERS.filter((g) => !organizationOnly || g !== 'custom_judge' || g === data?.grader).map((g) => <option key={g} value={g}>{`${t(`graderNames.${g}`)} (${g})`}</option>)}
                    </Select>
                    <p id="grader-type-hint" className={hintClass}>{t(`graderHints.${grader}`)}</p>
                </div>
                {grader === 'interactive' && (
                    <>
                        <ProgramFields interactor id="grader" file={fileName('custom_grader')} options={options} text={graderArgs} saved={savedGraderArgs} onText={setGraderArgs}>
                            {fileRow('custom_grader', t('interactorFileLabel'))}
                        </ProgramFields>
                        <AdvancedArgs id="grader-args" label={t('graderArgsLabel')} fields={FIELDS.bridged} text={graderArgs} onText={setGraderArgs} />
                    </>
                )}
                {grader === 'custom_judge' && fileRow('custom_grader', t('customJudgeFileLabel'))}
                {grader === 'signature' && fileRow('custom_grader', t('signatureGraderFileLabel'))}
                {grader === 'signature' && fileRow('custom_header', t('headerFileLabel'))}
            </Fold>

            {uploaded.length > 0 && (
                <div className="p-4 sm:p-6 border rounded-xl space-y-2">
                    <h3 className="font-semibold text-lg">{t('gradingFiles')}</h3>
                    <p className="text-xs text-muted-foreground">{t('gradingFilesHint')}</p>
                    <ul className="divide-y">
                        {uploaded.map((key) => (
                            <li key={key} className="flex items-center gap-3 py-2">
                                <span className="min-w-0 flex-1 break-all text-sm"><code>{nameOf(data?.[key])}</code> <span className="text-muted-foreground">({t(`gradingFile.${key}`)})</span></span>
                                {!staffs(key) && <button type="button" disabled={remove.isPending} aria-label={`${t('removeFile')} ${nameOf(data?.[key])}`}
                                    onClick={async () => { if (await confirm(t('removeGradingFile', { name: nameOf(data?.[key]) }), { variant: 'danger' })) remove.mutate(key); }}
                                    className="inline-flex min-h-10 items-center gap-2 rounded-lg px-3 text-sm text-destructive transition-colors hover:bg-destructive/10 disabled:opacity-50">
                                    <Trash2 size={16} />
                                    {t('removeFile')}
                                </button>}
                            </li>
                        ))}
                    </ul>
                </div>
            )}

            <button type="button" onClick={() => { setAttempted(true); if (missing.length === 0) save.mutate(); }} disabled={save.isPending || !dirty || invalid}
                className="min-h-10 px-6 py-2 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 inline-flex items-center gap-2">
                {save.isPending ? <Loader2 size={16} className="animate-spin" /> : <Save size={16} />}
                {t('saveGrading')}
            </button>
        </div>
    );
}
