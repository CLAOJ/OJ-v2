'use client';

import { useState } from 'react';
import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AcceptForm } from '@/components/suggestions/AcceptForm';
import { History } from '@/components/suggestions/History';
import { StateBadge } from '@/components/suggestions/StateBadge';
import { SuggestionContent } from '@/components/suggestions/SuggestionContent';
import { ErrorNote, useErrorText } from '@/components/suggestions/form';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Label } from '@/components/ui/Label';
import { Skeleton } from '@/components/ui/Skeleton';
import { Textarea } from '@/components/ui/Textarea';
import { formatDate } from '@/lib/date';
import { usePackageWords } from '@/components/admin/problem-steps/packageNotes';
import { searchVisibleProblems } from '@/lib/publicSearch';
import { resultHref, reviewApi, suggestionApi, suggestionError, type Decision, type SuggestionDetail, type SuggestionError } from '@/lib/suggestions';
import { Link } from '@/navigation';

export default function ReviewPage() {
    const t = useTranslations('Suggest');
    const { id } = useParams<{ id: string }>();
    const queryClient = useQueryClient();
    const { data, error, refetch } = useQuery({ queryKey: ['suggestion', id], queryFn: () => suggestionApi.detail(id), retry: false });
    const reload = () => {
        queryClient.invalidateQueries({ queryKey: ['suggestion', id] });
        queryClient.invalidateQueries({ queryKey: ['admin-suggestions'] });
        queryClient.invalidateQueries({ queryKey: ['admin-overview'] });
    };

    if (!data) {
        const missing = (error as { response?: { status?: number } } | null)?.response?.status === 404;
        return missing ? <p className="rounded-md border bg-card p-6">{t('notFound')}</p>
            : error ? <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />
                : <div role="status" aria-label={t('loading')}><Skeleton className="h-96 w-full" /></div>;
    }
    const s = data.suggestion;
    const open = data.reviewer && (s.state === 'waiting' || s.state === 'changes');
    return (
        <div className="space-y-5">
            <header className="space-y-1">
                <div className="flex flex-wrap items-start gap-x-3 gap-y-1">
                    <h1 className="text-2xl font-bold [overflow-wrap:anywhere]">{s.title}</h1>
                    <span className="mt-1.5"><StateBadge row={s} /></span>
                </div>
                <p className="text-sm text-muted-foreground">
                    {t(`kinds.${s.kind}`)} · <Link href={`/user/${s.author}`} className="underline underline-offset-4">{s.author}</Link>
                    {' '}({data.author_rating ?? t('review.unrated')}) · {t('sentAt', { date: formatDate(s.sent_at, 'long') })}
                </p>
            </header>
            <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_24rem]">
                <section aria-label={t('review.material')} className="min-w-0 rounded-md border bg-card p-4 sm:p-6"><SuggestionContent detail={data} /></section>
                <div className="grid min-w-0 gap-5">
                    {s.state === 'accepted' && <Result detail={data} />}
                    {open && <AcceptForm key={data.version} detail={data} onDone={reload} />}
                    {(open || s.spam) && <Decide key={s.state} detail={data} onDone={reload} />}
                    {data.contacts.length > 0 && (
                        <section aria-labelledby="contacts" className="space-y-2 rounded-md border bg-card p-4">
                            <h2 id="contacts" className="text-sm font-semibold">{t('review.contacts')}</h2>
                            <dl className="space-y-1 text-sm">
                                {data.contacts.map((c, i) => (
                                    <div key={i} className="flex gap-2">
                                        <dt className="w-20 shrink-0 text-muted-foreground">{t(`contacts.${c.type}`)}</dt>
                                        <dd className="min-w-0 [overflow-wrap:anywhere]">{c.type === 'email' ? <a href={`mailto:${c.value}`} className="text-primary underline underline-offset-4">{c.value}</a> : c.value}</dd>
                                    </div>
                                ))}
                            </dl>
                        </section>
                    )}
                    {open && s.kind === 'problem' && <Similar name={s.title} />}
                    <History events={data.events} />
                </div>
            </div>
        </div>
    );
}

/** What accepting made, and what is left to do by hand. */
function Result({ detail }: { detail: SuggestionDetail }) {
    const t = useTranslations('Suggest');
    const s = detail.suggestion;
    const words = usePackageWords();
    const notes = detail.notes ?? [];
    const drafts = detail.drafts ?? [];
    const ofOrganization = s.kind === 'organization' || s.kind === 'org_problems';
    return (
        <section aria-labelledby="result" className="space-y-3 rounded-md border border-success/40 bg-success/10 p-4 text-sm">
            <h2 id="result" className="font-semibold">{t(s.kind === 'org_problems' ? 'review.madeRight' : ofOrganization ? 'review.madeOrganization' : 'review.made')}</h2>
            <Link href={resultHref(s, !ofOrganization)} className="inline-flex min-h-11 items-center font-medium text-primary underline underline-offset-4 sm:min-h-0">
                {t(ofOrganization ? 'openResult' : 'openDraft')}
            </Link>
            {notes.length > 0 && (
                <div>
                    <h3 className="font-medium">{t('review.todo')}</h3>
                    <ul className="mt-1 list-disc space-y-1 pl-5">
                        {notes.map((n, i) => (
                            <li key={i} className="[overflow-wrap:anywhere]">
                                {n.problem && s.kind === 'exam' && <span className="font-mono">{n.problem}: </span>}
                                {n.message ? words(n.message) ?? n.message.text : t.has(`notes.${n.code}`) ? t(`notes.${n.code}`) : n.code}
                                {n.detail && !['package_unread', 'tests_unread'].includes(n.code) && <span className="text-muted-foreground"> {n.detail}</span>}
                            </li>
                        ))}
                    </ul>
                </div>
            )}
            {s.kind === 'exam' && drafts.length > 0 && (
                <div>
                    <h3 className="font-medium">{t('review.drafts')}</h3>
                    <ul className="mt-1 space-y-1">
                        {drafts.map(d => <li key={d.code}><Link href={`/admin/problems/${d.code}/edit`} className="inline-flex min-h-10 items-center text-primary underline underline-offset-4 sm:min-h-0">{d.code} — {d.name}</Link></li>)}
                    </ul>
                </div>
            )}
        </section>
    );
}

function Decide({ detail, onDone }: { detail: SuggestionDetail; onDone: () => void }) {
    const t = useTranslations('Suggest');
    const text = useErrorText();
    const { id, spam } = detail.suggestion;
    const [comment, setComment] = useState('');
    const [busy, setBusy] = useState<Decision | null>(null);
    const [error, setError] = useState<SuggestionError | null>(null);

    const decide = async (action: Decision) => {
        setBusy(action);
        setError(null);
        try {
            await reviewApi.decide(id, action, comment, detail.version);
            toast.success(t('saved'));
            onDone();
        } catch (err) {
            const wrong = suggestionError(err);
            if (wrong.code === 'changed') {
                // The message stays, to be sent about the new version.
                toast.error(text(wrong));
                onDone();
            } else {
                setError(wrong);
            }
        } finally {
            setBusy(null);
        }
    };
    const button = (action: Decision, variant: 'outline' | 'ghost') => (
        <Button type="button" variant={variant} loading={busy === action} disabled={busy !== null} onClick={() => decide(action)}>{t(`review.${action}`)}</Button>
    );

    return (
        <section aria-labelledby="decide" className="space-y-3 rounded-md border bg-card p-4">
            <h2 id="decide" className="text-sm font-semibold">{t(spam ? 'review.spamTitle' : 'review.otherwise')}</h2>
            {spam ? button('undo_spam', 'outline') : (
                <>
                    <div className="grid gap-2">
                        <Label htmlFor="decision-comment">{t('review.comment')}</Label>
                        <Textarea id="decision-comment" rows={3} value={comment} onChange={e => { setComment(e.target.value); setError(null); }}
                            aria-invalid={error?.field === 'comment' || undefined} placeholder={t('review.commentHint')} />
                    </div>
                    <div className="flex flex-wrap gap-2">{button('changes', 'outline')}{button('decline', 'outline')}{button('spam', 'ghost')}</div>
                    <p className="text-xs text-muted-foreground">{t('review.spamHint')}</p>
                </>
            )}
            {error && <ErrorNote error={error} />}
        </section>
    );
}

/** Problems on the site that may be the same. */
function Similar({ name }: { name: string }) {
    const t = useTranslations('Suggest.review');
    const { data } = useQuery({ queryKey: ['similar-problems', name], queryFn: () => searchVisibleProblems(name), staleTime: 60_000 });
    if (!data?.length) return null;
    return (
        <section aria-labelledby="similar" className="space-y-2 rounded-md border bg-card p-4 text-sm">
            <h2 id="similar" className="font-semibold">{t('similar')}</h2>
            <ul className="space-y-1">
                {data.slice(0, 5).map(p => <li key={p.id}><Link href={`/problem/${p.label}`} className="inline-flex min-h-10 items-center text-primary underline underline-offset-4 sm:min-h-0">{p.label} — {p.detail}</Link></li>)}
            </ul>
        </section>
    );
}
