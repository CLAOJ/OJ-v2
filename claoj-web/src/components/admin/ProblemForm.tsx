'use client';

import { useEffect, useImperativeHandle, useRef, useState, type ReactNode, type Ref } from 'react';
import { useForm } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { useQuery } from '@tanstack/react-query';
import { Loader2 } from 'lucide-react';
import api from '@/lib/api';
import { NO_OWN_LIMIT, ownLimitWrong, problemFormToUpdate, type OwnLimit } from '@/lib/adminForms';
import { fetchPublicLicenses } from '@/lib/publicSearch';
import { suggestCode } from '@/lib/problemCode';
import { DEFAULT_POINTS, type Part } from '@/lib/problemSteps';
import { FORM_FIELDS, problemRefusal, type FormField } from '@/lib/problemRefusal';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useLeaveGuard } from '@/hooks/useLeaveGuard';
import type { AdminLicense, SubmissionSourceVisibilityMode, TestcaseVisibilityMode } from '@/types';
import type { EntityOption } from './EntityPicker';
import { FormErrorList, type FormErrorEntry } from './FormErrorList';
import { AudienceFields, type PeopleOptions } from './problem-steps/AudienceFields';
import { PartHead } from './problem-steps/Fold';
import { SettingsFields } from './problem-steps/SettingsFields';
import { StatementFields, type StatementKind } from './problem-steps/StatementFields';

export interface ProblemFormData {
    code: string;
    name: string;
    description: string;
    points: number;
    partial: boolean;
    time_limit: number;
    memory_limit: number;
    group_id?: number;
    type_ids?: number[];
    author_ids?: number[];
    allowed_lang_ids?: number[];
    /** Only for a new problem whose files are on the server already. */
    is_manually_managed?: boolean;
    pdf_url?: string;
    /** Only for a new problem: the statement is a PDF that is uploaded next. */
    pdf_later?: boolean;
    source?: string;
    /** `datetime-local` value, converted to ISO on submit. */
    date?: string;
    license_id?: number;
    og_image?: string;
    summary?: string;
    is_full_markup?: boolean;
    submission_source_visibility_mode?: SubmissionSourceVisibilityMode;
    testcase_visibility_mode?: TestcaseVisibilityMode;
    is_organization_private?: boolean;
    organization_ids?: number[];
    banned_user_ids?: number[];
    suggester_id?: number;
    curator_ids?: number[];
    tester_ids?: number[];
    /** By the id of the language. */
    language_limits?: Record<number, OwnLimit>;
}

/** What other parts of a problem may do with the fields of the form. */
export interface ProblemFormActions {
    /** False when it was not saved; the form shows why. */
    save: () => Promise<boolean>;
    /** Fills in the limit of the problem or of one language, unsaved. */
    setTimeLimit: (seconds: number, language?: number) => void;
}

export interface ProblemFormProps {
    actions?: Ref<ProblemFormActions>;
    initialData?: ProblemFormData;
    initialAuthors?: EntityOption[];
    /** Chips for users/organizations already linked to the problem. */
    initialOptions?: PeopleOptions;
    /**
     * Rejects when it was not saved: the form shows why. `saved` holds the values the form was
     * opened with, or last saved. A new problem gets its `file` once it is there.
     */
    onSubmit: (data: ProblemFormData, saved: ProblemFormData, file?: File) => Promise<void>;
    /** Stores the PDF of a stored problem, and gives its pdf_url. */
    onPdf?: (file: File) => Promise<string>;
    isLoading?: boolean;
    /** False for who may create a problem but not edit it: a PDF could not follow. */
    canUploadPdf?: boolean;
    /** Leave out what the suggester of a draft does not decide on. */
    draftOnly?: boolean;
    /** Leave out what site staff decides on for a problem of an organization. */
    organizationOnly?: boolean;
    /** false for a new problem that starts with some fields filled in. */
    editing?: boolean;
    /** May say that the files of a new problem are on the server already. */
    canManageByHand?: boolean;
    /** The part that shows. Without it all fields do: for who cannot come back to the problem. */
    part?: Part;
    /** Leads to the part of an error. */
    onPart?: (part: Part) => void;
    /** Where "save and continue" leads; only while the problem is unfinished. */
    onContinue?: () => void;
    onDirty?: (dirty: boolean) => void;
    /** Solvers can see it: taking its last language asks first. */
    isPublic?: boolean;
    /** The pdf_url as it is stored now: others may change it. */
    pdfUrl?: string;
    /** What stands in a part above the fields of this form. */
    children?: ReactNode;
}

interface Named { id: number; full_name: string }
interface Language { id: number; name: string; key: string }

const FIELD_LABELS: Record<FormField, string> = {
    code: 'problemCodeLabel', name: 'problemNameLabel', description: 'descriptionLabel', points: 'pointsLabel',
    time_limit: 'timeLimitLabel', memory_limit: 'memoryLimitLabel', source: 'sourceLabel', date: 'dateLabel',
    og_image: 'ogImageLabel', pdf_url: 'pdfUrlLabel', language_limits: 'languageLimitsLabel',
};
const FIELD_IDS: Record<FormField, string[]> = {
    code: ['problem-code'], name: ['problem-name'],
    // Which box there is depends on the kind of the statement and the mode of the editor; the preview has none.
    description: ['problem-pdf', 'problem-story', 'problem-description', 'problem-statement'],
    points: ['problem-points'], time_limit: ['problem-time-limit'], memory_limit: ['problem-memory-limit'],
    source: ['problem-source'], date: ['publish-date'], og_image: ['problem-og-image'], pdf_url: ['pdf-url'],
    language_limits: [], // the box that is wrong, see below
};
const FIELD_PARTS: Record<FormField, Part> = {
    name: 'statement', code: 'statement', description: 'statement', og_image: 'statement', pdf_url: 'statement',
    points: 'settings', time_limit: 'settings', memory_limit: 'settings', source: 'settings', language_limits: 'settings',
    date: 'publish',
};

const useList = <T,>(key: string, load: () => Promise<T[]>) => useQuery({ queryKey: [key], queryFn: async () => ({ data: await load() }) }).data?.data;
const publicList = (path: string) => async () => (await api.get(path)).data.data;

export default function ProblemForm({
    initialData, initialAuthors, initialOptions, onSubmit, onPdf, isLoading, draftOnly, organizationOnly, canUploadPdf = true,
    editing = !!initialData?.code, canManageByHand, actions, part, onPart, onContinue, onDirty, isPublic, pdfUrl, children,
}: ProblemFormProps) {
    const t = useTranslations('Admin.problemForm');
    const tSteps = useTranslations('Admin.problemSteps');
    const confirm = useConfirm();
    const form = useForm<ProblemFormData>({
        shouldFocusError: false, // the list of errors is where to go
        defaultValues: {
            code: initialData?.code || '',
            name: initialData?.name || '',
            description: initialData?.description || '',
            points: initialData?.points ?? DEFAULT_POINTS,
            partial: initialData?.partial ?? true,
            time_limit: initialData?.time_limit ?? 1,
            // memory_limit is stored in KB but presented/edited in MB (see inKb). Not
            // rounded: 64000 KB is 62.5 MB.
            memory_limit: (initialData?.memory_limit ?? 262144) / 1024,
            is_manually_managed: false,
            pdf_url: initialData?.pdf_url || '',
            group_id: initialData?.group_id,
            type_ids: initialData?.type_ids ?? [],
            author_ids: initialData?.author_ids ?? initialAuthors?.map(a => a.id) ?? [],
            allowed_lang_ids: initialData?.allowed_lang_ids ?? [],
            source: initialData?.source || '',
            date: initialData?.date || '',
            license_id: initialData?.license_id ?? undefined,
            og_image: initialData?.og_image || '',
            summary: initialData?.summary || '',
            is_full_markup: initialData?.is_full_markup ?? false,
            submission_source_visibility_mode: initialData?.submission_source_visibility_mode || 'F',
            testcase_visibility_mode: initialData?.testcase_visibility_mode || 'C',
            is_organization_private: initialData?.is_organization_private ?? false,
            organization_ids: initialData?.organization_ids ?? [],
            banned_user_ids: initialData?.banned_user_ids ?? [],
            suggester_id: initialData?.suggester_id,
            curator_ids: initialData?.curator_ids ?? [],
            tester_ids: initialData?.tester_ids ?? [],
            language_limits: initialData?.language_limits ?? {},
        }
    });
    const { register, handleSubmit, formState: { errors, isSubmitted }, setValue, setError, trigger, getValues, reset, watch } = form;

    // Problem taxonomy is read from the public /problem-groups and
    // /problem-types lists: the admin lists are staff-only, and organization
    // admins create problems through this same form.
    const groups = useList<Named>('problem-groups', publicList('/problem-groups'));
    const types = useList<Named>('problem-types', publicList('/problem-types'));
    const languages = useList<Language>('languages', publicList('/languages'));
    const { data: licenses } = useQuery<{ data: AdminLicense[] }>({ queryKey: ['public-licenses'], queryFn: fetchPublicLicenses });

    // The form field is in MB; storage/judge expect KB. Convert on the way out.
    const inKb = (data: ProblemFormData) => ({ ...data, memory_limit: Math.round((Number(data.memory_limit) || 0) * 1024) });
    // Kept apart from initialData, which is fetched again in the background: a change
    // that somebody else made must not look like one made here.
    const [saved, setSaved] = useState(() => inKb(getValues()));
    const [attempt, setAttempt] = useState(0);
    const [filesExist, setFilesExist] = useState(false);

    // A new problem accepts every language: with none ticked nobody could submit.
    const languagesSet = useRef(editing);
    useEffect(() => {
        if (languagesSet.current || !languages) return;
        languagesSet.current = true;
        const allowed_lang_ids = languages.map(l => l.id);
        setValue('allowed_lang_ids', allowed_lang_ids);
        setSaved(was => ({ ...was, allowed_lang_ids }));
    }, [languages, setValue]);

    // Until somebody picks one it follows what is stored, which others may change.
    const [picked, setPicked] = useState<StatementKind | null>(null);
    const kind = picked ?? (saved.pdf_url ? 'pdf' : 'text');
    const [file, setFile] = useState<File | null>(null);
    const [sending, setSending] = useState(false);
    const busy = isLoading || sending;
    /** What is to be stored: text that was written takes the place of the PDF. */
    const chosen = kind === 'pdf' ? file : null;
    const toStore = (values: ProblemFormData) => ({ ...inKb(values), pdf_url: kind === 'pdf' ? values.pdf_url : '' });

    // Somebody else, or this form, stored another one.
    useEffect(() => {
        if (pdfUrl === undefined) return;
        setValue('pdf_url', pdfUrl);
        setSaved(was => was.pdf_url === pdfUrl ? was : { ...was, pdf_url: pdfUrl });
    }, [pdfUrl, setValue]);

    // By value: a field that is typed back to what it was is no change.
    const dirty = !!chosen || Object.keys(problemFormToUpdate(toStore(watch()), saved)).length > 0;
    useLeaveGuard(dirty && !isLoading, tSteps('leave'));
    useEffect(() => onDirty?.(dirty), [dirty, onDirty]);

    const goOn = useRef(false);
    /** Whether the values are stored, under the same code. */
    const submit = async (values: ProblemFormData, publishing = false): Promise<boolean> => {
        let data = toStore(values);
        let before = saved;
        const then = goOn.current ? onContinue : undefined;
        goOn.current = false;
        if (editing && !dirty) {
            then?.();
            return true;
        }
        if (isPublic && saved.allowed_lang_ids?.length && !data.allowed_lang_ids?.length
            && !(await confirm(tSteps('lastLanguage'), { variant: 'danger' }))) return false;
        if (editing && chosen && onPdf) {
            // The file first: a public problem is never without a statement.
            setSending(true);
            try {
                const pdf_url = await onPdf(chosen);
                data = { ...data, pdf_url };
                before = { ...before, pdf_url };
                setValue('pdf_url', pdf_url);
                setSaved(before);
                setFile(null);
            } catch (error) {
                setError('description', { type: 'server', message: problemRefusal(error, t, t('pdf.notSent')).message });
                setAttempt(n => n + 1);
                return false;
            } finally {
                setSending(false);
            }
        }
        try {
            if (!editing) await onSubmit({ ...data, pdf_later: !!chosen }, before, chosen ?? undefined);
            else if (Object.keys(problemFormToUpdate(data, before)).length > 0) await onSubmit(data, before);
            else toast.success(t('pdf.saved'));
        } catch (error) {
            // What was typed is still to be saved.
            const refusal = problemRefusal(error, t, t('notSaved'));
            const field = refusal.field;
            const message = editing && chosen ? `${t('pdf.restNotSaved')} ${refusal.message}` : refusal.message;
            setFilesExist((error as { response?: { data?: { code?: string } } }).response?.data?.code === 'code_files');
            setError(field ?? 'root.server', { type: 'server', message });
            setAttempt(n => n + 1);
            return false;
        }
        setSaved(data);
        setPicked(null);
        setValue('pdf_url', data.pdf_url);
        if (data.code !== saved.code) { // the page moves to the new address
            if (publishing) toast.info(tSteps('movedNotPublished'));
            return false;
        }
        then?.();
        return true;
    };
    const refused = () => { goOn.current = false; setAttempt(n => n + 1); };
    useImperativeHandle(actions, () => ({
        save: () => new Promise<boolean>((resolve, reject) => {
            handleSubmit(async values => resolve(await submit(values, true)), () => { refused(); resolve(false); })().catch(reject);
        }),
        setTimeLimit: (seconds, language) => {
            if (!language) return setValue('time_limit', seconds, { shouldValidate: true });
            const own = getValues('language_limits') ?? {};
            setValue('language_limits', { ...own, [language]: { ...NO_OWN_LIMIT, ...own[language], time: String(seconds) } });
        },
    }));
    const undo = () => {
        reset({ ...saved, memory_limit: saved.memory_limit / 1024 });
        setOpened(n => n + 1);
        setFile(null);
        setPicked(null);
    };
    const [opened, setOpened] = useState(0); // the editor of the statement splits its text only once

    // These are not inputs that the form library reads itself.
    register('description', {
        validate: (text, all) => {
            if (kind === 'pdf') return !!file || !!all.pdf_url || t('pdf.needed');
            if (text.trim() || (editing && !saved.pdf_url && text === saved.description)) return true;
            return t(saved.pdf_url ? 'pdf.textNeeded' : 'statementRequiredNow');
        },
    });
    useEffect(() => {
        if (isSubmitted) void trigger('description');
        // eslint-disable-next-line react-hooks/exhaustive-deps -- after a submit it would take away what the server said
    }, [kind, file]);
    register('date', {
        validate: () => !(document.getElementById('publish-date') as HTMLInputElement | null)?.validity?.badInput || t('dateInvalid'),
    });
    const wrongLimits = () => Object.entries(getValues('language_limits') ?? {}).flatMap(([id, limit]) => {
        const box = ownLimitWrong(limit, saved.language_limits?.[Number(id)]);
        return box ? [{ id: `own-${box}-${id}`, box }] : [];
    });
    register('language_limits', {
        validate: () => {
            const [wrong] = wrongLimits();
            return !wrong || t(wrong.box === 'time' ? 'timeLimitInvalid' : 'memoryLimitInvalid');
        },
    });

    const listed: FormErrorEntry[] = FORM_FIELDS.flatMap(field => {
        const message = errors[field]?.message as string | undefined;
        const ids = field === 'language_limits' ? [...wrongLimits().map(w => w.id), 'allowed-languages'] : FIELD_IDS[field];
        return message ? [{ message, field: { label: t(FIELD_LABELS[field]).replace(' *', ''), ids, show: () => onPart?.(FIELD_PARTS[field]) } }] : [];
    });
    if (errors.root?.server?.message) listed.push({ message: errors.root.server.message });

    // Until the setter types a code of their own, it follows the name.
    const prefix = editing ? '' : initialData?.code ?? '';
    const ownCode = useRef(editing);
    const onCodeTyped = (code: string) => { ownCode.current = editing || (code !== '' && code !== prefix); };
    const onNameTyped = (name: string) => {
        if (!ownCode.current) setValue('code', suggestCode(name, prefix), { shouldValidate: isSubmitted });
    };

    const formRef = useRef<HTMLFormElement>(null);
    useEffect(() => {
        if (part === 'sample') return; // has its own Save
        const onKey = (e: KeyboardEvent) => {
            if (!(e.ctrlKey || e.metaKey) || e.altKey || e.key.toLowerCase() !== 's') return;
            e.preventDefault();
            if (!busy) formRef.current?.requestSubmit();
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [part, busy]);

    // The stored PDF is large: it is read once its part is opened.
    const statementOpen = !part || part === 'statement';
    const [seen, setSeen] = useState(statementOpen);
    if (statementOpen && !seen) setSeen(true);
    const ofForm = !part || part === 'statement' || part === 'settings' || part === 'publish';
    const head = (which: Part) => part === which && editing && <PartHead title={tSteps(`parts.${which}`)} purpose={tSteps(`purpose.${which}`)} />;
    return (
        <div className="space-y-4">
            <FormErrorList errors={listed} attempt={attempt} />
            {filesExist && canManageByHand && (
                <label className="flex min-h-10 items-center gap-2 cursor-pointer">
                    <input type="checkbox" className="rounded w-5 h-5" {...register('is_manually_managed')} />
                    <span className="text-sm font-medium">{tSteps('filesByHand')}</span>
                </label>
            )}
            {children}
            <form id="problem-form" ref={formRef} noValidate onSubmit={handleSubmit(async values => { await submit(values); }, refused)}>
                <div hidden={!statementOpen} className="space-y-4">
                    {head('statement')}
                    <StatementFields
                        key={opened}
                        form={form}
                        editing={editing}
                        savedCode={editing ? saved.code : undefined}
                        codeFixed={draftOnly}
                        mayChoose={canUploadPdf}
                        kind={kind}
                        onKind={setPicked}
                        shown={seen}
                        file={file}
                        onFile={next => { setFile(next); setPicked('pdf'); }}
                        savedPdf={!!saved.pdf_url}
                        markdownOnly={!!initialData?.is_full_markup}
                        staff={!draftOnly && !organizationOnly}
                        more={!draftOnly && (editing || !part)}
                        onNameTyped={onNameTyped}
                        onCodeTyped={onCodeTyped}
                    />
                </div>
                <div hidden={!!part && part !== 'settings'} className={part ? 'space-y-4' : 'mt-4 space-y-4'}>
                    {head('settings')}
                    <SettingsFields
                        form={form}
                        saved={{ ...saved, memory_limit: saved.memory_limit / 1024 }}
                        groups={groups}
                        types={types}
                        languages={languages}
                        licenses={licenses?.data}
                        initialAuthors={initialAuthors}
                        draftOnly={draftOnly}
                        ownLimits={editing && !draftOnly && !organizationOnly}
                    />
                </div>
                {!draftOnly && (
                    <div hidden={!!part && part !== 'publish'} className={part ? 'space-y-4' : 'mt-4 space-y-4'}>
                        <AudienceFields form={form} organizationOnly={organizationOnly} initialOptions={initialOptions} />
                    </div>
                )}
            </form>

            {(!editing || dirty || ofForm || onContinue) && (
                <div className="sticky bottom-0 z-20 -mx-1 flex flex-wrap items-center justify-end gap-x-3 gap-y-2 border-t bg-background px-1 py-3">
                    <p role="status" className="min-w-0 flex-1 text-sm text-muted-foreground max-sm:basis-full">{sending ? t('pdf.sending') : editing && dirty ? tSteps('unsaved') : ''}</p>
                    {editing && dirty && (
                        <button type="button" onClick={undo} disabled={busy} className="min-h-10 rounded-lg px-3 text-sm font-medium hover:bg-muted disabled:opacity-50">{tSteps('undo')}</button>
                    )}
                    {(!editing || dirty || ofForm) && (
                        <button
                            type="submit"
                            form="problem-form"
                            disabled={busy || (editing && !dirty)}
                            className={`inline-flex min-h-10 items-center gap-2 rounded-lg px-5 text-sm font-medium transition-colors disabled:opacity-50 ${editing && onContinue ? 'border hover:bg-muted' : 'bg-primary text-primary-foreground hover:bg-primary/90'}`}
                        >
                            {busy && <Loader2 size={16} aria-hidden className="animate-spin" />}
                            {editing ? tSteps('save') : part ? tSteps('createNext') : t('submitCreate')}
                        </button>
                    )}
                    {editing && onContinue && (
                        <button
                            type={dirty ? 'submit' : 'button'}
                            form="problem-form"
                            onClick={() => { if (dirty) goOn.current = true; else onContinue(); }}
                            disabled={busy}
                            className="min-h-10 rounded-lg bg-primary px-5 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
                        >
                            {tSteps(dirty ? 'saveNext' : 'goOn')}
                        </button>
                    )}
                </div>
            )}
        </div>
    );
}
