'use client';

import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ImageUp, Send } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Textarea } from '@/components/ui/Textarea';
import { useDebounce } from '@/hooks/useDebounce';
import { IMAGE_TYPES, MAX_IMAGE_BYTES, uploadImage } from '@/lib/imageUpload';
import { slugify } from '@/lib/lessons';
import {
    dropTyped, loadTyped, saveTyped, suggestionApi, suggestionError,
    type Eligibility, type OrganizationContent, type SuggestionDetail, type SuggestionError, type SuggestionFile,
} from '@/lib/suggestions';
import { cn } from '@/lib/utils';
import { FileField } from './FileField';
import { Choices, ErrorNote, Field, FormContext, useErrorText, useFocusError } from './form';
import { OrganizationLogo } from './SuggestionContent';

const MIN_ABOUT = 50;
const MIN_PURPOSE = 30;
const SLUG = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const ICONS = ['school', 'graduation-cap', 'book-open', 'library', 'code', 'terminal', 'cpu', 'binary', 'trophy', 'medal', 'rocket', 'lightbulb', 'brain', 'puzzle', 'users', 'globe', 'star', 'compass'];
const EMOJI = ['school', 'cap', 'books', 'laptop', 'trophy', 'rocket', 'idea', 'puzzle', 'brain', 'star', 'fire', 'robot', 'owl', 'fox', 'panda', 'dragon', 'flower', 'wave'];
const LOGOS = [...EMOJI.map(name => `emoji-${name}`), ...ICONS];

const empty: OrganizationContent = { name: '', slug: '', about: '', purpose: '' };

/** Requests an organization, or changes the request. */
export function OrganizationForm({ user, eligibility, sent, onSent }: {
    user: string;
    eligibility?: Eligibility;
    sent?: SuggestionDetail;
    /** `organizationId`: it was created without a decision. */
    onSent: (id: number, organizationId?: number) => void;
}) {
    const t = useTranslations('Suggest');
    const queryClient = useQueryClient();
    const [org, setOrg] = useState<OrganizationContent>(() => sent?.content.organization ?? { ...empty, ...loadTyped<OrganizationContent>('organization', user) });
    const [slugFollows, setSlugFollows] = useState(!org.slug);
    const [files, setFiles] = useState(sent?.files ?? {});
    const [error, setError] = useState<SuggestionError | null>(null);
    const [uploads, setUploads] = useState(0);
    const [sending, setSending] = useState(false);
    const sendingRef = useRef(false);
    const done = useRef(false);
    const form = useFocusError(error);

    useEffect(() => {
        if (!sent && !done.current && JSON.stringify(org) !== JSON.stringify(empty)) saveTyped('organization', user, org);
    }, [org, sent, user]);

    const set = (changes: Partial<OrganizationContent>) => {
        setOrg(o => ({ ...o, ...changes }));
        setError(null);
    };
    const addFile = useCallback((file: SuggestionFile) => setFiles(f => ({ ...f, [file.id]: file })), []);
    const busy = useCallback((by: 1 | -1) => setUploads(n => n + by), []);

    const slug = useDebounce(org.slug, 400);
    const valid = SLUG.test(slug) && slug.length <= 60;
    const { data: address } = useQuery({
        queryKey: ['organization-slug', slug],
        queryFn: () => suggestionApi.slug(slug),
        enabled: valid,
    });
    const own = !!sent && slug === sent.content.organization?.slug;
    const slugState = !slug ? '' : !valid ? 'slugBad' : !address ? '' : address.free ? 'slugFree' : 'slugTaken';

    const mine = eligibility?.organization;
    const needsProof = !!mine?.needs_proof;
    const limit = !sent && mine && !mine.ok ? mine.reason : '';
    const limitError = { code: limit, field: '', args: { until: (limit === 'blocked' ? eligibility?.limits?.blocked_until : eligibility?.limits?.organization_again) ?? '' } };
    // After a decision against it, a reviewer looks at every request of this person.
    const atOnce = !!mine?.at_once && !sent?.suggestion.decided_at;
    const left = (text: string, min: number) => {
        const n = [...text.trim()].length;
        return n < min ? t('charactersLeft', { count: min - n }) : t('longEnough');
    };

    const send = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sendingRef.current || uploads > 0 || limit) return;
        sendingRef.current = true;
        setSending(true);
        setError(null);
        try {
            let id = sent?.suggestion.id ?? 0;
            let made: number | undefined;
            if (sent) made = (await suggestionApi.update(id, sent.version, { organization: org }, [])).data.organization_id;
            else {
                ({ id, organization_id: made } = (await suggestionApi.create('organization', { organization: org }, [])).data);
                done.current = true;
                dropTyped('organization', user);
            }
            queryClient.invalidateQueries({ queryKey: ['suggestion-eligibility'] });
            queryClient.invalidateQueries({ queryKey: ['my-suggestions'] });
            onSent(id, made);
        } catch (err) {
            setError(suggestionError(err));
        } finally {
            sendingRef.current = false;
            setSending(false);
        }
    };

    return (
        <FormContext.Provider value={{ id: 'suggest-organization', error, files, addFile, busy }}>
            <form ref={form} onSubmit={send} noValidate aria-label={t('title.organization')} className="space-y-5 rounded-md border bg-card p-4 sm:p-6">
                <Field path="name" label={t('fields.organizationName')}>
                    {input => <Input {...input} value={org.name} maxLength={128} onChange={e => set(slugFollows
                        ? { name: e.target.value, slug: slugify(e.target.value).slice(0, 60).replace(/-$/, '') } : { name: e.target.value })} />}
                </Field>
                <Field path="slug" label={t('fields.slug')} hint={t('hints.slug')}>
                    {input => (
                        <>
                            <Input {...input} value={org.slug} maxLength={60} autoCapitalize="none" spellCheck={false} className="font-mono"
                                onChange={e => { setSlugFollows(false); set({ slug: e.target.value.toLowerCase() }); }} />
                            <p role="status" className={cn('text-sm', slugState === 'slugFree' ? 'text-success' : 'text-destructive')}>{slugState && !(own && slugState === 'slugFree') && t(slugState)}</p>
                        </>
                    )}
                </Field>
                <LogoPicker value={org.logo ?? ''} name={org.name} onChange={logo => set({ logo })} />
                <Field path="about" label={t('fields.about')} hint={left(org.about, MIN_ABOUT)}>
                    {input => <Textarea {...input} rows={4} value={org.about} placeholder={t('hints.about')} onChange={e => set({ about: e.target.value })} />}
                </Field>
                <Field path="purpose" label={t('fields.purpose')} hint={left(org.purpose, MIN_PURPOSE)}>
                    {input => <Textarea {...input} rows={3} value={org.purpose} placeholder={t('hints.purpose')} onChange={e => set({ purpose: e.target.value })} />}
                </Field>
                <Field path="problems" label={t('fields.ownProblems')} group hint={t(org.problems ? 'hints.ownProblems' : atOnce ? 'hints.atOnce' : 'hints.publicProblems')}>
                    {() => <Choices name="problems" value={org.problems ? 'yes' : 'no'} onChange={v => set({ problems: v === 'yes' })}
                        options={[{ value: 'no', label: t('ownProblemsNo') }, { value: 'yes', label: t('ownProblemsYes') }]} />}
                </Field>
                <p role="note" className="rounded-md border bg-muted/30 px-4 py-3 text-sm">{t(atOnce && !org.problems ? 'whenMade.atOnce' : needsProof ? 'whenMade.proof' : 'whenMade.waits')}</p>
                {(needsProof || org.proof) && (
                    <FileField path="proof" label={t('fields.proof')} kind="proof" link={false} value={{ file: org.proof }} onChange={m => set({ proof: m.file })}
                        hint={t('hints.proof', { rating: eligibility?.rules.organization_rating ?? 1600 })} />
                )}
                <div className="space-y-3 border-t pt-4">
                    {(limit || error) && <ErrorNote error={limit ? limitError : error!} />}
                    <div className="flex flex-wrap items-center gap-3">
                        <Button type="submit" loading={sending} disabled={sending || uploads > 0 || !!limit}>
                            {!sending && <Send size={16} aria-hidden />}
                            {t(sending ? 'sending' : sent ? (sent.suggestion.state === 'changes' ? 'sendAgain' : 'saveChanges') : atOnce && !org.problems ? 'createNow' : 'sendRequest')}
                        </Button>
                        <p role="status" className="text-xs text-muted-foreground">{uploads > 0 && t('waitForUpload')}</p>
                    </div>
                </div>
            </form>
        </FormContext.Provider>
    );
}

function LogoPicker({ value, name, onChange }: { value: string; name: string; onChange: (logo: string) => void }) {
    const t = useTranslations('Suggest');
    const text = useErrorText();
    const input = useRef<HTMLInputElement>(null);
    const [uploading, setUploading] = useState(false);
    const [failed, setFailed] = useState<string>('');

    const upload = async (file: File) => {
        setFailed('');
        if (!IMAGE_TYPES.includes(file.type)) return setFailed('bad_logo_type');
        if (file.size > MAX_IMAGE_BYTES) return setFailed('logo_too_big');
        setUploading(true);
        try {
            onChange(await uploadImage(file));
        } catch {
            setFailed('logo_failed');
        } finally {
            setUploading(false);
        }
    };

    return (
        <Field path="logo" label={t('fields.logo')} optional group>
            {() => (
                <div className="grid gap-3">
                    <div className="flex flex-wrap items-center gap-3">
                        <OrganizationLogo logo={value} name={name} />
                        <Button type="button" variant="outline" loading={uploading} disabled={uploading} onClick={() => input.current?.click()}>
                            {!uploading && <ImageUp size={16} aria-hidden />}{t('uploadLogo')}
                        </Button>
                        {value && <Button type="button" variant="ghost" onClick={() => onChange('')}>{t('noLogo')}</Button>}
                        <span className="text-xs text-muted-foreground">{t('file.limit.logo', { max: MAX_IMAGE_BYTES >> 20 })}</span>
                        <input ref={input} type="file" accept={IMAGE_TYPES.join(',')} className="sr-only" tabIndex={-1} aria-hidden onChange={e => {
                            const file = e.target.files?.[0];
                            e.target.value = '';
                            if (file) upload(file);
                        }} />
                    </div>
                    {failed && <p role="alert" className="text-sm text-destructive">{text({ code: failed, field: '', args: { max: MAX_IMAGE_BYTES >> 20 } })}</p>}
                    <details className="group">
                        <summary className="inline-flex min-h-11 cursor-pointer items-center text-sm font-medium text-primary underline underline-offset-4 sm:min-h-0">{t('chooseIcon')}</summary>
                        <div role="group" aria-label={t('chooseIcon')} className="mt-2 grid grid-cols-[repeat(auto-fill,minmax(2.75rem,1fr))] gap-2">
                            {LOGOS.map(logo => {
                                const src = `/org-icons/${logo}.svg`;
                                return (
                                    <button key={logo} type="button" aria-pressed={value === src} aria-label={t('iconNamed', { name: logo.replace('emoji-', 'emoji ') })} onClick={() => onChange(src)}
                                        className="size-11 overflow-hidden rounded-md border focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring aria-pressed:ring-2 aria-pressed:ring-primary">
                                        {/* eslint-disable-next-line @next/next/no-img-element */}
                                        <img src={src} alt="" loading="lazy" className="size-full" />
                                    </button>
                                );
                            })}
                        </div>
                    </details>
                </div>
            )}
        </Field>
    );
}
