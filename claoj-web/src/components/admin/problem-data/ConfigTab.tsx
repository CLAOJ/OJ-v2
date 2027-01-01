'use client';

import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { Loader2, Save, Trash2 } from 'lucide-react';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { adminProblemDataApi, type JudgeSync } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';

export interface GradingData {
    checker?: string;
    checker_args?: string;
    custom_checker?: string;
    grader?: string;
    grader_args?: string;
    custom_grader?: string;
    custom_header?: string;
}

interface ConfigTabProps {
    code: string;
    data?: GradingData | null;
    /** An administrator of the organization: nothing that the judges run without a sandbox. */
    organizationOnly?: boolean;
    /** Tells the page whether the judges got a change; false when they did not. */
    onSynced?: (res: { data?: JudgeSync }) => boolean;
}

// Values tiervnoj runs (claoj/problemdata/grading.go).
const CHECKERS = ['standard', 'floats', 'floatsabs', 'floatsrel', 'rstripped', 'sorted', 'unordered', 'identical', 'linecount', 'easy', 'bridged'];
const GRADERS = ['standard', 'interactive', 'signature', 'output_only', 'custom_judge'];

const field = 'w-full px-3 py-2 rounded-lg border bg-background text-base sm:text-sm';
const fileInput = 'block w-full text-base sm:text-sm text-muted-foreground file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-sm file:font-semibold file:bg-primary/10 file:text-primary hover:file:bg-primary/20';
const compiled = '.cpp,.cc,.c,.h,.hpp,.pas,.java';

type GradingFile = 'custom_checker' | 'custom_grader' | 'custom_header';
const FILES: GradingFile[] = ['custom_checker', 'custom_grader', 'custom_header'];
const nameOf = (path?: string) => path?.split('/').pop() ?? '';

const argsOf = (s?: string) => (s && s !== '{}' ? s : '');

// Remounts the form when the saved config changes or a save completes, so its
// fields (and file inputs) start from the server's values.
export function ConfigTab({ code, data, organizationOnly, onSynced = () => true }: ConfigTabProps) {
    const [saves, setSaves] = useState(0);
    return <GradingForm key={`${saves}:${JSON.stringify(data ?? {})}`} code={code} data={data} organizationOnly={organizationOnly} onSynced={onSynced} onSaved={() => setSaves((n) => n + 1)} />;
}

function GradingForm({ code, data, organizationOnly, onSynced, onSaved }: ConfigTabProps & Required<Pick<ConfigTabProps, 'onSynced'>> & { onSaved: () => void }) {
    const t = useTranslations('Admin.problemData');
    const queryClient = useQueryClient();
    const [checker, setChecker] = useState(data?.checker || 'standard');
    const [checkerArgs, setCheckerArgs] = useState(argsOf(data?.checker_args));
    const [grader, setGrader] = useState(data?.grader || 'standard');
    const [graderArgs, setGraderArgs] = useState(argsOf(data?.grader_args));
    const [files, setFiles] = useState<Record<string, File | null>>({});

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
        onSuccess: (res) => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            if (onSynced(res)) toast.success(t('gradingFileRemoved'));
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
        onSuccess: (res) => {
            onSaved();
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            if (onSynced(res)) toast.success(t('gradingSaved'));
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('gradingSaveFailed'))),
    });

    const fileRow = (key: GradingFile, label: string) => (
        <div>
            <label htmlFor={`config-file-${key}`} className="block text-sm font-medium mb-2">{label}</label>
            {data?.[key] && <div className="text-xs text-muted-foreground mb-2">{t('currentFile')}: <code>{nameOf(data[key])}</code></div>}
            <input id={`config-file-${key}`} type="file" disabled={staffs(key)} accept={organizationOnly ? compiled : `${compiled},.py`} className={fileInput}
                onChange={(e) => setFiles((f) => ({ ...f, [key]: e.target.files?.[0] || null }))} />
        </div>
    );

    return (
        <div className="space-y-6">
            {organizationOnly && <p className="text-sm text-muted-foreground">{t('sandboxOnly')}</p>}
            <div className="p-6 border rounded-xl space-y-4">
                <h3 className="font-semibold text-lg">{t('checkerConfigTitle')}</h3>
                <div>
                    <label htmlFor="checker-type" className="block text-sm font-medium mb-2">{t('checkerTypeLabel')}</label>
                    <select id="checker-type" className={field} value={checker} onChange={(e) => setChecker(e.target.value)}>
                        {CHECKERS.map((c) => <option key={c} value={c}>{c === 'bridged' ? t(organizationOnly ? 'customCheckerCompiled' : 'customCheckerOption') : c}</option>)}
                    </select>
                    <p className="text-xs text-muted-foreground mt-1">{t(`checkerHints.${checker}`)}</p>
                </div>
                {checker === 'bridged' && fileRow('custom_checker', t(organizationOnly ? 'checkerFileCompiled' : 'checkerFileLabel'))}
                <div>
                    <label htmlFor="checker-args" className="block text-sm font-medium mb-2">{t('checkerArgsLabel')}</label>
                    <input id="checker-args" className={`${field} font-mono`} value={checkerArgs} onChange={(e) => setCheckerArgs(e.target.value)}
                        placeholder={checker === 'bridged' ? '{"lang": "CPP17", "type": "testlib"}' : checker.startsWith('floats') ? '{"precision": 6}' : '{}'} />
                    <p className="text-xs text-muted-foreground mt-1">{t('checkerArgsHint')}</p>
                </div>
            </div>

            <div className="p-6 border rounded-xl space-y-4">
                <h3 className="font-semibold text-lg">{t('graderConfigTitle')}</h3>
                <div>
                    <label htmlFor="grader-type" className="block text-sm font-medium mb-2">{t('graderTypeLabel')}</label>
                    <select id="grader-type" className={field} value={grader} onChange={(e) => setGrader(e.target.value)}>
                        {GRADERS.filter((g) => !organizationOnly || g !== 'custom_judge' || g === data?.grader).map((g) => <option key={g} value={g}>{g}</option>)}
                    </select>
                    <p className="text-xs text-muted-foreground mt-1">{t(`graderHints.${grader}`)}</p>
                </div>
                {grader === 'interactive' && fileRow('custom_grader', t('interactorFileLabel'))}
                {grader === 'custom_judge' && fileRow('custom_grader', t('customJudgeFileLabel'))}
                {grader === 'signature' && fileRow('custom_grader', t('signatureGraderFileLabel'))}
                {grader === 'signature' && fileRow('custom_header', t('headerFileLabel'))}
                {grader === 'interactive' && (
                    <div>
                        <label htmlFor="grader-args" className="block text-sm font-medium mb-2">{t('graderArgsLabel')}</label>
                        <input id="grader-args" className={`${field} font-mono`} value={graderArgs} onChange={(e) => setGraderArgs(e.target.value)}
                            placeholder='{"lang": "CPP17", "type": "testlib"}' />
                    </div>
                )}
            </div>

            {uploaded.length > 0 && (
                <div className="p-6 border rounded-xl space-y-2">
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

            <button onClick={() => save.mutate()} disabled={save.isPending}
                className="px-6 py-2 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 inline-flex items-center gap-2">
                {save.isPending ? <Loader2 size={16} className="animate-spin" /> : <Save size={16} />}
                {t('saveGrading')}
            </button>
        </div>
    );
}
