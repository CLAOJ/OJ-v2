'use client';

import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQueryClient } from '@tanstack/react-query';
import { Send } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import {
    draftOfExam, draftOfProblem, dropTyped, emptyExam, emptyProblem, examContent, loadTyped, problemContent, saveTyped, suggestionApi, suggestionError,
    type Contact, type Eligibility, type ExamDraft, type ProblemDraft, type SuggestionContent, type SuggestionDetail, type SuggestionError, type SuggestionFile, type SuggestionKind,
} from '@/lib/suggestions';
import { Contacts } from './Contacts';
import { ExamParts } from './ExamParts';
import { ErrorNote, Field, FormContext, useFocusError } from './form';
import { ProblemParts } from './ProblemParts';

interface Typed {
    problem: ProblemDraft;
    exam: ExamDraft;
    contacts: Contact[];
}

type FormKind = Extract<SuggestionKind, 'problem' | 'exam'>;

const empty = (contacts: Contact[] = []): Typed =>
    ({ problem: emptyProblem(), exam: emptyExam(), contacts: contacts.length ? contacts : [{ type: 'email', value: '' }] });

/** What was typed before; another version of the site may have saved it. */
function typedBefore(kind: FormKind, user: string, contacts?: Contact[]): Typed {
    const start = empty(contacts);
    const typed = loadTyped<Partial<Typed>>(kind, user);
    if (!typed) return start;
    return {
        problem: { ...start.problem, ...typed.problem },
        exam: { ...start.exam, ...typed.exam, problems: typed.exam?.problems?.length ? typed.exam.problems.map(p => ({ ...start.exam.problems[0], ...p })) : start.exam.problems },
        contacts: typed.contacts?.length ? typed.contacts : start.contacts,
    };
}

function sentBefore(s: SuggestionDetail): Typed {
    const start = empty(s.contacts);
    return {
        ...start,
        problem: s.content.problem ? draftOfProblem(s.content.problem, s.files) : start.problem,
        exam: s.content.exam ? draftOfExam(s.content.exam, s.files) : start.exam,
    };
}

/** Suggests a problem or an exam, or changes one that was sent. */
export function SuggestForm({ kind, user, eligibility, sent, onSent }: {
    kind: FormKind;
    user: string;
    eligibility?: Eligibility;
    /** The suggestion to change. */
    sent?: SuggestionDetail;
    onSent: (id: number) => void;
}) {
    const t = useTranslations('Suggest');
    const queryClient = useQueryClient();
    const [typed, setTyped] = useState<Typed>(() => (sent ? sentBefore(sent) : typedBefore(kind, user, eligibility?.contacts)));
    const [files, setFiles] = useState(sent?.files ?? {});
    const [error, setError] = useState<SuggestionError | null>(null);
    const [uploads, setUploads] = useState(0);
    const [sending, setSending] = useState(false);
    const sendingRef = useRef(false);
    const form = useFocusError(error);

    // Kept on this device until sent. A change made just before the page closes is saved then.
    const latest = useRef(typed);
    const changed = useRef(false);
    const change = (changes: (now: Typed) => Partial<Typed>) => {
        setTyped(now => ({ ...now, ...changes(now) }));
        changed.current = true;
        setError(null);
    };
    useEffect(() => {
        latest.current = typed;
        if (sent || !changed.current) return;
        const timer = setTimeout(() => saveTyped(kind, user, typed), 300);
        return () => clearTimeout(timer);
    }, [typed, sent, kind, user]);
    useEffect(() => {
        if (sent) return;
        const save = () => { if (changed.current) saveTyped(kind, user, latest.current); };
        window.addEventListener('pagehide', save);
        return () => {
            window.removeEventListener('pagehide', save);
            save();
        };
    }, [sent, kind, user]);

    const addFile = useCallback((file: SuggestionFile) => setFiles(f => ({ ...f, [file.id]: file })), []);
    const busy = useCallback((by: 1 | -1) => setUploads(n => n + by), []);

    const limit = eligibility && !eligibility[kind].ok ? eligibility[kind].reason : '';
    const limits = eligibility?.limits;
    const limitError = { code: limit, field: '', args: {
        max: (limit === 'limit_today' ? limits?.today_max : limits?.waiting_max) ?? 0,
        until: (limit === 'blocked' ? limits?.blocked_until : limits?.today_until) ?? '',
    } };

    const send = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sendingRef.current || uploads > 0 || limit) return;
        const unlinked = kind === 'exam' ? typed.exam.problems.findIndex(p => p.existing === '') : -1;
        if (unlinked >= 0) {
            setError({ code: 'choose_problem', field: `problems.${unlinked}.existing`, args: {} });
            return;
        }
        sendingRef.current = true;
        setSending(true);
        setError(null);
        const content: SuggestionContent = kind === 'problem' ? { problem: problemContent(typed.problem) } : { exam: examContent(typed.exam) };
        try {
            const id = sent ? sent.suggestion.id : (await suggestionApi.create(kind, content, typed.contacts)).data.id;
            if (sent) await suggestionApi.update(id, sent.version, content, typed.contacts);
            else {
                changed.current = false;
                dropTyped(kind, user);
                setTyped(empty(typed.contacts));
                setFiles({});
            }
            queryClient.invalidateQueries({ queryKey: ['suggestion-eligibility'] });
            queryClient.invalidateQueries({ queryKey: ['my-suggestions'] });
            onSent(id);
        } catch (err) {
            setError(suggestionError(err));
        } finally {
            sendingRef.current = false;
            setSending(false);
        }
    };

    return (
        <FormContext.Provider value={{ id: `suggest-${kind}`, error, files, addFile, busy }}>
            <form ref={form} onSubmit={send} noValidate className="space-y-5 rounded-md border bg-card p-4 sm:p-6" aria-label={t(`title.${kind}`)}>
                {kind === 'problem' ? (
                    <>
                        <Field path="name" label={t('fields.name')} hint={typed.problem.mode === 'package' ? t('hints.packageName') : undefined}>
                            {input => <Input {...input} value={typed.problem.name} maxLength={100} onChange={e => change(d => ({ problem: { ...d.problem, name: e.target.value } }))} />}
                        </Field>
                        <ProblemParts value={typed.problem} modes={['pdf', 'text', 'package']}
                            set={c => change(d => ({ problem: { ...d.problem, ...(typeof c === 'function' ? c(d.problem) : c) } }))} />
                    </>
                ) : (
                    <ExamParts value={typed.exam} set={c => change(d => ({ exam: { ...d.exam, ...(typeof c === 'function' ? c(d.exam) : c) } }))} />
                )}
                <Contacts value={typed.contacts} onChange={contacts => change(() => ({ contacts }))} />

                <div className="space-y-3 border-t pt-4">
                    {(limit || error) && <ErrorNote error={limit ? limitError : error!} />}
                    <div className="flex flex-wrap items-center gap-3">
                        <Button type="submit" loading={sending} disabled={sending || uploads > 0 || !!limit}>
                            {!sending && <Send size={16} aria-hidden />}
                            {t(sending ? 'sending' : sent ? (sent.suggestion.state === 'changes' ? 'sendAgain' : 'saveChanges') : 'send')}
                        </Button>
                        <p role="status" className="text-xs text-muted-foreground">
                            {uploads > 0 ? t('waitForUpload') : !sent && limits && !limit ? t('youMaySend', { waiting: limits.waiting, max: limits.waiting_max }) : ''}
                        </p>
                    </div>
                </div>
            </form>
        </FormContext.Provider>
    );
}
