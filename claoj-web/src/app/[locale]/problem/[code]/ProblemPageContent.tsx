'use client';

import { useQuery, useMutation } from '@tanstack/react-query';
import { useRouter, Link } from '@/navigation';
import { useTranslations } from 'next-intl';
import dynamic from 'next/dynamic';
import api, { problemClarificationApi, problemPdfApi, problemSubmitApi } from '@/lib/api';
import { ProblemDetail } from '@/types';
import MathRenderer from '@/components/ui/MathRenderer';
import CodeEditor from '@/components/ui/CodeEditor';
import { isStockSource, templateFor } from '@/lib/codeLanguage';
import { Badge } from '@/components/ui/Badge';
import { Skeleton } from '@/components/ui/Skeleton';
import { useState, useEffect, useRef, use, type ReactNode, type CSSProperties } from 'react';
import {
    Clock,
    HardDrive,
    User as UserIcon,
    Tag,
    Send,
    Loader2,
    Activity,
    ArrowUpRight,
    Trophy,
    Monitor,
    Code2,
    BookOpen,
    MessageSquare,
    FileText,
    Flag,
    Printer,
    Upload,
    Scale,
    X,
    Pencil,
    Database,
    History,
    Check,
    ChevronDown,
    PanelLeftClose,
    PanelLeftOpen,
    PanelRightClose,
    PanelRightOpen,
    Maximize2,
    Columns3,
} from 'lucide-react';
import { cn, formatMemoryLimit, formatPts } from '@/lib/utils';
import { useSearchParams } from 'next/navigation';
import Comments from '@/components/common/Comments';
import { useRequireAuth } from '@/hooks/useRequireAuth';
import { useAuth } from '@/components/providers/AuthProvider';
import { toast } from 'sonner';
import {
    MAX_TEXT_SOURCE_BYTES,
    problemPrintPath,
    problemReportPath,
    problemTicketsPath,
    validateSubmissionFile,
    validateTextSourceFile,
} from '@/lib/submissionFile';
import dayjs from 'dayjs';

// react-pdf touches browser-only APIs - load it client-side only.
const PdfStatementViewer = dynamic(() => import('@/components/ui/PdfStatementViewer'), {
    ssr: false,
    loading: () => (
        <div className="flex items-center justify-center p-4 bg-card border rounded-md shadow-sm">
            <Loader2 className="animate-spin text-primary" size={28} />
        </div>
    ),
});

// Per-browser conveniences only; every read/write tolerates blocked storage.
const LAYOUT_KEY = 'claoj-problem-layout';
const LANG_KEY = 'claoj-problem-lang';
const draftKey = (problem: string, lang: string) => `claoj-draft:${problem}:${lang}`;
const store = {
    get: (k: string) => { try { return localStorage.getItem(k); } catch { return null; } },
    set: (k: string, v: string) => { try { localStorage.setItem(k, v); } catch { /* storage blocked */ } },
    del: (k: string) => { try { localStorage.removeItem(k); } catch { /* storage blocked */ } },
};

// Which side columns are open on a wide screen, and the editor width once dragged.
type Layout = { l: boolean; r: boolean; rw?: number };

const rowCls = 'flex w-full items-center gap-2.5 -mx-2 px-2 py-1.5 rounded-md text-sm font-medium text-foreground hover:bg-primary/5 hover:text-primary transition-colors [&>svg]:text-muted-foreground hover:[&>svg]:text-primary';
const ibCls = 'inline-grid place-items-center size-8 shrink-0 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground transition-colors';

function Section({ label, children }: { label?: string; children: ReactNode }) {
    return (
        <div className="px-4 py-3.5 border-b last:border-b-0">
            {label && <p className="mb-2 text-xs font-semibold text-muted-foreground">{label}</p>}
            {children}
        </div>
    );
}

// `stacked` puts a long value under its label instead of squeezing it beside.
function Fact({ icon, label, stacked, children }: { icon: ReactNode; label: string; stacked?: boolean; children: ReactNode }) {
    return (
        <div className={cn('flex gap-3', stacked ? 'flex-col gap-1' : 'items-start justify-between')}>
            <dt className="flex items-center gap-2 text-[13px] text-muted-foreground whitespace-nowrap">{icon}{label}</dt>
            <dd className={cn('text-sm font-medium [overflow-wrap:anywhere]', stacked ? 'pl-[23px]' : 'text-right')}>{children}</dd>
        </div>
    );
}

export default function ProblemPageContent({ params, initial }: { params: Promise<{ code: string }>; initial?: ProblemDetail | null }) {
    const { code } = use(params);
    const searchParams = useSearchParams();
    const contestKey = searchParams.get('contest');
    const router = useRouter();
    const t = useTranslations('Problems');
    const tAuth = useTranslations('Auth');
    const { requireAuth } = useRequireAuth();
    const [codeValue, setCodeValue] = useState('');
    // Empty until the problem's allowed languages arrive - see the effect below.
    // This used to default to the literal 'cpp', which is not a language key the
    // backend knows (the keys are C, CPP17, PY3, ...). No <option> matched it, so
    // the browser displayed the first option while React still held 'cpp', and
    // submitting without touching the dropdown always failed with
    // {"error":"invalid language"}.
    const [language, setLanguage] = useState('');
    const [langOpen, setLangOpen] = useState(false);
    const [showPdfViewer, setShowPdfViewer] = useState(false);
    const [submissionFile, setSubmissionFile] = useState<File | null>(null);
    const [isReadingFile, setIsReadingFile] = useState(false);
    const [tab, setTab] = useState<'problem' | 'comments'>('problem');
    const [layout, setLayout] = useState<Layout>({ l: true, r: true });
    const [dragging, setDragging] = useState(false);
    const preFocus = useRef<{ l: boolean; r: boolean } | null>(null);
    const gridRef = useRef<HTMLDivElement>(null);
    const submissionFileInput = useRef<HTMLInputElement>(null);
    const textFileInput = useRef<HTMLInputElement>(null);

    const { data: problem, isLoading } = useQuery({
        queryKey: ['problem', code, contestKey],
        initialData: contestKey ? undefined : initial ?? undefined,
        initialDataUpdatedAt: 0,
        queryFn: async () => {
            const url = contestKey ? `/problem/${code}?contest=${contestKey}` : `/problem/${code}`;
            const res = await api.get<ProblemDetail>(url);
            return res.data;
        }
    });

    // Restore the saved layout after mount (server render has no storage).
    // First visit: details open only on screens wide enough to spare it.
    useEffect(() => {
        let saved: Layout | null = null;
        try { saved = JSON.parse(store.get(LAYOUT_KEY) || 'null'); } catch { /* bad JSON */ }
        setLayout(saved ?? { l: window.innerWidth >= 1400, r: true });
    }, []);

    const saveLayout = (next: Layout) => {
        setLayout(next);
        store.set(LAYOUT_KEY, JSON.stringify(next));
    };
    const toggleSide = (side: 'l' | 'r') => {
        preFocus.current = null;
        saveLayout({ ...layout, [side]: !layout[side] });
    };
    const inFocus = !layout.l && !layout.r;
    const toggleFocus = () => {
        if (inFocus) {
            const back = preFocus.current ?? { l: true, r: true };
            preFocus.current = null;
            saveLayout({ ...layout, ...back });
        } else {
            preFocus.current = { l: layout.l, r: layout.r };
            saveLayout({ ...layout, l: false, r: false });
        }
    };

    // [ and ] fold the side columns, F toggles focus. Wide screens only, and
    // never while typing. Monaco is matched by class: it can take input through
    // the EditContext API, where the target is neither a textarea nor contenteditable.
    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if (e.ctrlKey || e.metaKey || e.altKey || !window.matchMedia('(min-width: 1024px)').matches) return;
            const el = e.target as HTMLElement;
            if (el.isContentEditable || el.closest('input, textarea, select, [contenteditable], .monaco-editor')) return;
            if (e.key === '[') toggleSide('l');
            else if (e.key === ']') toggleSide('r');
            else if (e.key === 'f' || e.key === 'F') toggleFocus();
            else return;
            e.preventDefault();
        };
        document.addEventListener('keydown', onKey);
        return () => document.removeEventListener('keydown', onKey);
    });

    // Splitter between statement and editor. While dragging, the width goes
    // straight onto the grid's CSS variable so the statement is not re-rendered
    // on every pointer move; it is committed to state on release.
    const clampRw = (w: number) => {
        const gw = gridRef.current?.getBoundingClientRect().width ?? 0;
        return Math.round(Math.min(Math.max(w, 360), gw - (layout.l ? 288 : 60) - 16 - 380));
    };
    const liveRw = useRef<number | undefined>(undefined);
    const onSplitDown = (e: React.PointerEvent<HTMLDivElement>) => {
        if (!layout.r) return;
        e.preventDefault();
        e.currentTarget.setPointerCapture(e.pointerId);
        liveRw.current = layout.rw;
        setDragging(true);
    };
    const onSplitMove = (e: React.PointerEvent<HTMLDivElement>) => {
        if (!dragging || !gridRef.current) return;
        liveRw.current = clampRw(gridRef.current.getBoundingClientRect().right - e.clientX);
        gridRef.current.style.setProperty('--pw-rw', `${liveRw.current}px`);
    };
    const onSplitUp = () => {
        if (!dragging) return;
        setDragging(false);
        saveLayout({ ...layout, rw: liveRw.current });
    };
    const onSplitKey = (e: React.KeyboardEvent) => {
        const d = ({ ArrowLeft: 40, ArrowRight: -40 } as Record<string, number>)[e.key];
        if (!d || !layout.r) return;
        e.preventDefault();
        const cur = gridRef.current?.querySelector<HTMLElement>('[data-pw-right]')?.offsetWidth ?? 600;
        saveLayout({ ...layout, rw: clampRw(cur + d) });
    };

    // Load the saved draft for this problem and language if there is one;
    // otherwise swap in the starter template, but never clobber code the user
    // put in the editor.
    const codeFor = (key: string) => (prev: string) =>
        store.get(draftKey(code, key)) ?? (isStockSource(prev) ? templateFor(key) : prev);

    // Keep the selected language pinned to something the problem allows. The
    // last language picked on any problem wins, then a C++ variant.
    useEffect(() => {
        const allowed = problem?.languages;
        if (!allowed?.length) return;
        if (allowed.some(l => l.key === language)) return;
        const last = store.get(LANG_KEY);
        const preferred = allowed.find(l => l.key === last)
            ?? allowed.find(l => l.key === 'CPP17')
            ?? allowed.find(l => l.key.startsWith('CPP'))
            ?? allowed[0];
        setLanguage(preferred.key);
        setCodeValue(codeFor(preferred.key));
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [problem, language]);

    const pickLanguage = (key: string) => {
        setLanguage(key);
        setLangOpen(false);
        setSubmissionFile(null);
        setCodeValue(codeFor(key));
        store.set(LANG_KEY, key);
    };

    // v1 /problem/<p>/resubmit/<submission>: prefill the editor from an earlier
    // submission. The API decides whether this viewer may read it (owner, or
    // judge.resubmit_other), so a copied link never leaks someone's source.
    const { user } = useAuth();
    const resubmitId = searchParams.get('resubmit');
    const { data: resubmitData } = useQuery({
        queryKey: ['resubmit', resubmitId],
        queryFn: async () => {
            const res = await api.get<{ language: string; source: string }>(
                `/submission/${resubmitId}/resubmit`
            );
            return res.data;
        },
        enabled: !!resubmitId && !!user,
        retry: false
    });
    // Applied once per id: after that the editor belongs to the user.
    const appliedResubmit = useRef<string | null>(null);
    useEffect(() => {
        if (!resubmitId || !resubmitData || !problem || appliedResubmit.current === resubmitId) return;
        appliedResubmit.current = resubmitId;
        if (!problem.languages.some(l => l.key === resubmitData.language)) {
            toast.error(t('resubmitFailed'));
            return;
        }
        setLanguage(resubmitData.language);
        setCodeValue(resubmitData.source);
        toast.success(t('resubmitLoaded', { id: resubmitId }));
    }, [resubmitId, resubmitData, problem, t]);

    const { data: editorialData } = useQuery({
        queryKey: ['editorial', code],
        queryFn: async () => {
            const res = await api.get<{ exists: boolean }>(`/problem/${code}/solution/exists`);
            return res.data;
        },
        enabled: !!problem
    });

    const { data: clarificationsData } = useQuery({
        queryKey: ['problem-clarifications', code],
        queryFn: async () => {
            const res = await problemClarificationApi.getClarifications(code);
            return res.data.data;
        },
        enabled: !!problem
    });

    // The selected language decides the submit shape: file-only languages take
    // an uploaded file, everything else keeps the JSON source path.
    const selectedLanguage = problem?.languages.find(l => l.key === language);
    const isFileOnly = !!selectedLanguage?.file_only;
    // DMOJ stores the extension without a dot ("zip"); tolerate either shape.
    const fileExtension = (selectedLanguage?.extension ?? '').replace(/^\./, '');

    // Save the draft shortly after typing stops; a stock template is not a draft.
    useEffect(() => {
        if (!language || isFileOnly) return;
        const id = setTimeout(() => {
            if (isStockSource(codeValue)) store.del(draftKey(code, language));
            else store.set(draftKey(code, language), codeValue);
        }, 400);
        return () => clearTimeout(id);
    }, [code, language, codeValue, isFileOnly]);

    const { mutate: submitSolution, isPending: isSubmitting } = useMutation({
        mutationFn: async () => {
            const body = isFileOnly
                ? { language, file: submissionFile ?? undefined }
                : { language, source: codeValue };
            const res = await problemSubmitApi.submit(code, body, contestKey);
            return res.data;
        },
        onSuccess: (data) => {
            router.push(`/submission/${data.submission_id}`);
        },
        onError: (err) => {
            const message = (err as { response?: { data?: { error?: string } } }).response?.data?.error;
            toast.error(message || t('submitFailed'));
        }
    });

    const pickSubmissionFile = (file: File | null | undefined) => {
        if (!file || !selectedLanguage) return;
        const reason = validateSubmissionFile(file, selectedLanguage);
        if (reason) {
            setSubmissionFile(null);
            toast.error(t(`fileSubmit.errors.${reason}`));
            return;
        }
        setSubmissionFile(file);
    };

    const loadTextFile = async (file: File | null | undefined) => {
        if (!file) return;
        const reason = validateTextSourceFile(file);
        if (reason) {
            toast.error(t(`fileSubmit.errors.${reason}`));
            return;
        }
        setIsReadingFile(true);
        try {
            setCodeValue(await file.text());
        } catch {
            toast.error(t('fileSubmit.errors.unreadable'));
        } finally {
            setIsReadingFile(false);
        }
    };

    const handleSubmitClick = () => requireAuth(() => {
        if (isFileOnly && !submissionFile) {
            // The file picker lives in the editor column; open it if folded.
            if (!layout.r) toggleSide('r');
            toast.error(t('fileSubmit.errors.missing'));
            return;
        }
        // A blank editor or the untouched starter template is never a real
        // attempt (e.g. a stray click on Submit); don't spend a submission on it.
        if (!isFileOnly && isStockSource(codeValue)) {
            if (!layout.r) toggleSide('r');
            toast.error(t('emptySource'));
            return;
        }
        submitSolution();
    }, tAuth('loginToSubmit'));

    if (isLoading) {
        return (
            <div className="grid grid-cols-1 lg:grid-cols-[272px_minmax(0,1fr)_minmax(0,40vw)] gap-4">
                <Skeleton className="hidden lg:block h-[60vh] w-full" />
                <div className="space-y-4">
                    <Skeleton className="h-10 w-3/4" />
                    <div className="flex gap-4">
                        <Skeleton className="h-6 w-24" />
                        <Skeleton className="h-6 w-24" />
                    </div>
                    <Skeleton className="h-[60vh] w-full" />
                </div>
                <Skeleton className="h-[72vh] w-full rounded-md" />
            </div>
        );
    }

    if (!problem) return <div className="p-4">{t('notFound')}</div>;

    const showMine = !!user && problem.is_attempted;
    const clarCount = clarificationsData?.length ?? 0;
    const statusLabel = problem.is_solved ? t('solved') : problem.is_attempted ? t('attempted') : t('unsolved');
    const langName = selectedLanguage?.name ?? '';
    const lw = layout.l ? 272 : 44;
    const gridStyle = {
        '--pw-rw': layout.r ? (layout.rw ? `${layout.rw}px` : 'clamp(440px, 40vw, 900px)') : '44px',
        '--pw-cols': `${lw + 16}px minmax(0,1fr) 16px var(--pw-rw)`,
    } as CSSProperties;

    const links = {
        all: `/submissions?problem=${problem.code}`,
        mine: user ? `/submissions?problem=${problem.code}&user=${encodeURIComponent(user.username)}` : '',
        best: `/submissions?problem=${problem.code}&best=1`,
    };

    const submitButton = (extra?: string) => (
        <button
            onClick={handleSubmitClick}
            disabled={isSubmitting}
            className={cn('flex items-center gap-2 px-4 py-2 rounded-xl bg-primary text-primary-foreground text-sm font-medium transition-all disabled:opacity-50', extra)}
        >
            {isSubmitting ? <Loader2 size={16} className="animate-spin" /> : <Send size={16} />}
            {t('submit')}
        </button>
    );

    return (
        <div
            ref={gridRef}
            data-problem-workspace
            style={gridStyle}
            className={cn(
                'flex flex-col gap-4 pb-24 lg:pb-0 lg:grid lg:gap-0 lg:items-start lg:[grid-template-columns:var(--pw-cols)]',
                !dragging && 'lg:transition-[grid-template-columns] lg:duration-200 motion-reduce:transition-none'
            )}
        >
            {/* Left: problem details. Folds to a rail of icon links. */}
            <aside
                aria-label={t('details')}
                className="order-3 lg:order-none lg:sticky lg:top-20 lg:mr-4 lg:max-h-[calc(100vh-96px)] min-w-0 flex flex-col"
            >
                <div className={cn(
                    'min-h-0 overflow-auto rounded-md border shadow-sm lg:min-w-[256px]',
                    !layout.l && 'lg:hidden',
                    problem.is_solved ? 'bg-success/10 border-success/30' :
                        problem.is_attempted ? 'bg-warning/10 border-warning/30' : 'bg-card'
                )}>
                    <div className="flex items-start justify-between gap-2 border-b py-3 pl-4 pr-2">
                        <div>
                            <p className={cn(
                                'text-xs font-semibold',
                                problem.is_solved ? 'text-success' :
                                    problem.is_attempted ? 'text-amber-700 dark:text-amber-400' : 'text-muted-foreground'
                            )}>{statusLabel}</p>
                            <h2 className="mt-0.5 text-xl font-semibold tracking-tight">{problem.code}</h2>
                            <span className="font-mono text-xs text-muted-foreground">{t('idLabel', { id: String(problem.id) })}</span>
                        </div>
                        <button type="button" className={cn(ibCls, 'hidden lg:inline-grid')} onClick={() => toggleSide('l')}
                            title={`${t('layout.hideDetails')}  [`} aria-label={t('layout.hideDetails')} aria-expanded>
                            <PanelLeftClose size={16} />
                        </button>
                    </div>

                    <Section label={t('details')}>
                        <dl className="grid gap-2">
                            <Fact icon={<Monitor size={15} />} label={t('ioMethod')} stacked>
                                {problem.file_io ? (
                                    <span className="font-mono text-[13px]">
                                        {t('fileIoInput')}: {problem.file_io.input}<br />{t('fileIoOutput')}: {problem.file_io.output}
                                    </span>
                                ) : t('standardConsole')}
                            </Fact>
                            <Fact icon={<Clock size={15} />} label={t('timeLimit')}>{problem.time_limit}s</Fact>
                            <Fact icon={<HardDrive size={15} />} label={t('memoryLimit')}>{formatMemoryLimit(problem.memory_limit)}</Fact>
                        </dl>
                        <div className="mt-3">
                            <div className="mb-1.5 flex justify-between text-[13px] text-muted-foreground">
                                <span>{t('acRate')}</span>
                                <b className="font-semibold text-primary">{Math.round(problem.ac_rate)}%</b>
                            </div>
                            <div
                                className="h-1.5 w-full overflow-hidden rounded-full bg-muted"
                                role="progressbar"
                                aria-valuenow={Math.round(problem.ac_rate)}
                                aria-valuemin={0}
                                aria-valuemax={100}
                                aria-label={t('acRateAria')}
                            >
                                <div className="h-full bg-primary" style={{ width: `${Math.min(100, Math.max(0, problem.ac_rate))}%` }} />
                            </div>
                        </div>
                    </Section>

                    <Section>
                        <dl className="grid gap-2">
                            <Fact icon={<UserIcon size={15} />} label={t('authors')}>
                                {problem.authors.length ? (
                                    <span className="flex flex-wrap justify-end gap-x-2">
                                        {problem.authors.map(a => (
                                            <Link key={a.username} href={`/user/${a.username}`} className="text-primary hover:underline">
                                                {a.username}
                                            </Link>
                                        ))}
                                    </span>
                                ) : '-'}
                            </Fact>
                            <Fact icon={<Tag size={15} />} label={t('group')}>{problem.group}</Fact>
                            {/* v1 problem.html: license link labelled display or name. */}
                            {problem.license && (
                                <Fact icon={<Scale size={15} />} label={t('license')}>
                                    <Link href={`/license/${problem.license.key}`} className="text-primary hover:underline">
                                        {problem.license.display || problem.license.name}
                                    </Link>
                                </Fact>
                            )}
                        </dl>
                    </Section>

                    <Section label={t('activity')}>
                        <nav aria-label={t('activity')}>
                            <Link href={links.all} className={rowCls}><Activity size={16} />{t('allSubmissions')}</Link>
                            {showMine && (
                                <Link href={links.mine} className={rowCls}><History size={16} />{t('mySubmissions')}</Link>
                            )}
                            <Link href={links.best} className={rowCls}><Trophy size={16} />{t('bestSolutions')}</Link>
                            {editorialData?.exists && (
                                <Link href={`/problem/${code}/editorial`} className={rowCls}><BookOpen size={16} />{t('editorial')}</Link>
                            )}
                            {clarCount > 0 && (
                                <a href="#clarifications" onClick={() => setTab('problem')} className={rowCls}>
                                    <MessageSquare size={16} />{t('clarificationsCount', { count: clarCount })}
                                </a>
                            )}
                        </nav>
                    </Section>

                    <Section>
                        {/* Problems with an uploaded PDF open it in a viewer; the rest
                            get a print-optimized view (v2 has no HTML to PDF engine). */}
                        {problem.pdf_url ? (
                            <button type="button" onClick={() => setShowPdfViewer(true)} className={rowCls}>
                                <FileText size={16} />{t('pdfViewer.sidebarLabel')}
                            </button>
                        ) : (
                            <Link href={problemPrintPath(problem.code)} target="_blank" rel="noopener noreferrer" className={rowCls}>
                                <Printer size={16} />{t('downloadPdf')}<ArrowUpRight size={14} className="ml-auto opacity-60" />
                            </Link>
                        )}
                        <Link href={problemReportPath(problem.code)} className={rowCls}><Flag size={16} />{t('reportProblem')}</Link>
                        {/* v1 problem.html: "My tickets" for users who already have one here. */}
                        {!problem.can_edit && problem.has_tickets && (
                            <Link href={problemTicketsPath(problem.code)} className={rowCls}><MessageSquare size={16} />{t('myTickets')}</Link>
                        )}
                    </Section>

                    {/* v1 problem.html: tickets, problem and test data for editors. */}
                    {problem.can_edit && (
                        <Section label={t('layout.admin')}>
                            <Link href={problemTicketsPath(problem.code)} className={rowCls}><MessageSquare size={16} />{t('manageTickets')}</Link>
                            <Link href={`/admin/problems/${problem.code}/edit`} className={rowCls}><Pencil size={16} />{t('editProblem')}</Link>
                            {!problem.is_manually_managed && (
                                <Link href={`/admin/problems/${problem.code}/data`} className={rowCls}><Database size={16} />{t('editTestData')}</Link>
                            )}
                        </Section>
                    )}
                </div>

                {layout.l ? null : (
                    <div className="hidden lg:flex w-11 flex-col items-center gap-1 rounded-md border bg-card pt-1.5 pb-3 shadow-sm">
                        <button type="button" className={ibCls} onClick={() => toggleSide('l')}
                            title={`${t('layout.showDetails')}  [`} aria-label={t('layout.showDetails')} aria-expanded={false}>
                            <PanelLeftOpen size={16} />
                        </button>
                        <hr className="my-1 w-5" />
                        <Link href={links.all} className={ibCls} title={t('allSubmissions')} aria-label={t('allSubmissions')}><Activity size={16} /></Link>
                        {showMine && (
                            <Link href={links.mine} className={ibCls} title={t('mySubmissions')} aria-label={t('mySubmissions')}><History size={16} /></Link>
                        )}
                        <Link href={links.best} className={ibCls} title={t('bestSolutions')} aria-label={t('bestSolutions')}><Trophy size={16} /></Link>
                        <Link href={problemReportPath(problem.code)} className={ibCls} title={t('reportProblem')} aria-label={t('reportProblem')}><Flag size={16} /></Link>
                        <button type="button" onClick={() => toggleSide('l')} title={t('layout.showDetails')}
                            className="mt-2 whitespace-nowrap text-[13px] font-medium text-muted-foreground [writing-mode:vertical-rl] rotate-180">
                            <b className="font-semibold text-foreground">{problem.code}</b> · {problem.time_limit}s · {formatMemoryLimit(problem.memory_limit)}
                        </button>
                    </div>
                )}
            </aside>

            {/* Middle: statement and comments. */}
            <section className="order-1 lg:order-none min-w-0">
                <div className="mx-auto max-w-[940px]">
                    <div className="sticky top-16 z-20 -mt-3 flex flex-wrap items-center gap-x-3 gap-y-2 bg-background py-3">
                        <div role="tablist" aria-label={problem.code} className="flex gap-1 rounded-md bg-muted p-0.5">
                            {(['problem', 'comments'] as const).map(id => (
                                <button
                                    key={id}
                                    type="button"
                                    role="tab"
                                    id={`tab-${id}`}
                                    aria-selected={tab === id}
                                    aria-controls={`panel-${id}`}
                                    onClick={() => setTab(id)}
                                    className={cn(
                                        'h-8 rounded px-3 text-sm font-medium transition-colors',
                                        tab === id ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'
                                    )}
                                >
                                    {id === 'problem' ? t('layout.tabProblem') : t('layout.tabComments')}
                                </button>
                            ))}
                        </div>
                        <span className="flex-1" />
                        <button
                            type="button"
                            onClick={toggleFocus}
                            aria-pressed={inFocus}
                            title={`${inFocus ? t('layout.exitFocusHint') : t('layout.focusHint')}  F`}
                            className={cn(
                                'hidden lg:inline-flex h-8 items-center gap-1.5 rounded-md border px-3 text-sm font-medium transition-colors',
                                inFocus ? 'border-primary bg-primary text-primary-foreground' : 'bg-card hover:border-primary hover:text-primary'
                            )}
                        >
                            {inFocus ? <Columns3 size={15} /> : <Maximize2 size={15} />}
                            {inFocus ? t('layout.exitFocus') : t('layout.focus')}
                        </button>
                    </div>

                    <div id="panel-problem" role="tabpanel" aria-labelledby="tab-problem" hidden={tab !== 'problem'} className="space-y-4">
                        <header className="space-y-2">
                            <h1 className="text-3xl lg:text-4xl font-semibold tracking-tight leading-tight text-balance">
                                {problem.name}
                            </h1>
                            {/* Phones: the details card sits below the editor, so
                                the limits belong under the title. Desktop keeps
                                them in the card only. */}
                            <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground lg:hidden">
                                <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                                    <Clock size={14} className="shrink-0" />
                                    <span className="sr-only">{t('timeLimit')}: </span>{problem.time_limit}s
                                </span>
                                <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                                    <HardDrive size={14} className="shrink-0" />
                                    <span className="sr-only">{t('memoryLimit')}: </span>{formatMemoryLimit(problem.memory_limit)}
                                </span>
                                <span className="inline-flex min-w-0 items-center gap-1.5">
                                    <Monitor size={14} className="shrink-0" />
                                    <span className="sr-only">{t('ioMethod')}: </span>
                                    <span className="truncate">
                                        {problem.file_io
                                            ? `${problem.file_io.input} → ${problem.file_io.output}`
                                            : t('standardConsole')}
                                    </span>
                                </span>
                            </div>
                            <div className="flex flex-wrap gap-2 pt-2">
                                {problem.types.map(type => (
                                    <Badge key={type.name} variant="secondary" className="px-3 py-1 bg-muted/50 font-medium hover:bg-primary hover:text-primary-foreground transition-all cursor-default">
                                        {type.name}
                                    </Badge>
                                ))}
                                <Badge variant="outline" className="border-primary/20 bg-primary/5 text-primary font-medium px-3 py-1">
                                    {formatPts(problem.points)} {t('points')}
                                </Badge>
                                {problem.partial && (
                                    <Badge variant="outline" className="border-warning/30 bg-warning/5 text-amber-600 font-medium px-3 py-1">
                                        {t('partialScoring')}
                                    </Badge>
                                )}
                            </div>
                        </header>

                        {(problem.description?.trim() || !problem.pdf_url) && (
                            <div className="prose prose-sm dark:prose-invert max-w-none bg-card border rounded-md p-4 shadow-sm leading-relaxed">
                                <MathRenderer content={problem.description} copyable />
                            </div>
                        )}
                        {problem.pdf_url && <PdfStatementViewer code={code} />}

                        {clarCount > 0 && (
                            <section id="clarifications" className="space-y-4 scroll-mt-32">
                                <h2 className="text-2xl font-semibold flex items-center gap-2">
                                    <MessageSquare className="w-6 h-6" />
                                    {t('problemClarifications')}
                                </h2>
                                <div className="space-y-3">
                                    {clarificationsData!.map((clar) => (
                                        <div key={clar.id} className="bg-card border rounded-md p-6">
                                            <div className="flex items-center gap-2 text-sm text-muted-foreground mb-3">
                                                <Clock className="w-4 h-4" />
                                                {dayjs(clar.date).format('L HH:mm')}
                                            </div>
                                            <p className="text-sm whitespace-pre-wrap">{clar.description}</p>
                                        </div>
                                    ))}
                                </div>
                            </section>
                        )}
                    </div>

                    <div id="panel-comments" role="tabpanel" aria-labelledby="tab-comments" hidden={tab !== 'comments'}>
                        <Comments page={`p:${problem.code}`} problemName={problem.name} contextType="problem" />
                    </div>
                </div>
            </section>

            <div
                role="separator"
                aria-orientation="vertical"
                aria-label={t('layout.resize')}
                tabIndex={layout.r ? 0 : -1}
                onPointerDown={onSplitDown}
                onPointerMove={onSplitMove}
                onPointerUp={onSplitUp}
                onPointerCancel={onSplitUp}
                onDoubleClick={() => saveLayout({ ...layout, rw: undefined })}
                onKeyDown={onSplitKey}
                className={cn(
                    'group relative hidden lg:block sticky top-20 h-[calc(100vh-96px)] cursor-col-resize touch-none outline-none',
                    !layout.r && 'invisible'
                )}
            >
                <span className={cn(
                    'absolute left-[7px] w-0.5 rounded-sm transition-colors',
                    dragging ? 'top-0 h-full bg-primary' : 'top-[calc(50%-18px)] h-9 bg-border group-hover:top-0 group-hover:h-full group-hover:bg-primary group-focus-visible:top-0 group-focus-visible:h-full group-focus-visible:bg-primary'
                )} />
            </div>

            {/* Right: editor. Folds to a rail that keeps Submit one click away. */}
            <section
                data-pw-right
                aria-label={t('layout.editor')}
                className={cn(
                    'order-2 lg:order-none min-w-0 flex flex-col lg:sticky lg:top-20',
                    'h-[72vh] min-h-[420px] lg:h-[calc(100vh-96px)] lg:min-h-[460px]',
                    !layout.r && 'lg:h-auto lg:min-h-0'
                )}
            >
                <div className={cn('flex flex-1 min-h-0 flex-col gap-3 lg:min-w-[400px]', !layout.r && 'lg:hidden')}>
                    <div className="bg-card border rounded-md shadow-sm">
                        <div className="flex justify-between items-center p-2">
                            <div className="flex items-center gap-2 pl-2">
                                <Code2 size={16} className="text-muted-foreground" />
                                <div
                                    className="relative"
                                    onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget)) setLangOpen(false); }}
                                    onKeyDown={(e) => { if (e.key === 'Escape') setLangOpen(false); }}
                                >
                                    <button
                                        type="button"
                                        aria-haspopup="listbox"
                                        aria-expanded={langOpen}
                                        onClick={() => setLangOpen(o => !o)}
                                        className="inline-flex items-center gap-1 bg-transparent font-medium outline-none text-xs cursor-pointer hover:text-primary transition-colors"
                                    >
                                        {langName}
                                        <ChevronDown size={14} className="opacity-70" />
                                    </button>
                                    {langOpen && (
                                        <ul role="listbox" aria-label={t('allowedLanguages')} className="absolute left-0 z-40 mt-2 max-h-[min(60vh,440px)] w-56 overflow-y-auto rounded-md border bg-popover p-1.5 text-popover-foreground shadow-md">
                                            <li role="presentation" className="px-2 pt-1.5 pb-1 text-xs font-medium text-muted-foreground">{t('allowedLanguages')}</li>
                                            {problem.languages.map(l => (
                                                <li
                                                    key={l.key}
                                                    role="option"
                                                    aria-selected={l.key === language}
                                                    tabIndex={0}
                                                    onClick={() => pickLanguage(l.key)}
                                                    onKeyDown={(e) => {
                                                        if (e.key === 'Enter' || e.key === ' ') {
                                                            e.preventDefault();
                                                            pickLanguage(l.key);
                                                        }
                                                    }}
                                                    className={cn(
                                                        'flex cursor-pointer items-center justify-between rounded px-2 py-1.5 text-[13px] outline-none hover:bg-muted focus-visible:bg-muted',
                                                        l.key === language && 'font-semibold text-primary'
                                                    )}
                                                >
                                                    {l.name}
                                                    {l.key === language && <Check size={14} />}
                                                </li>
                                            ))}
                                        </ul>
                                    )}
                                </div>
                            </div>

                            {/* Collapse sits at the far right, the same spot as the
                                rail's expand button, so a double-click there only
                                opens and closes the editor and never lands on Submit. */}
                            <div className="flex items-center gap-2">
                                {submitButton()}
                                <button type="button" className={cn(ibCls, 'hidden lg:inline-grid')} onClick={() => toggleSide('r')}
                                    title={`${t('layout.hideEditor')}  ]`} aria-label={t('layout.hideEditor')} aria-expanded>
                                    <PanelRightClose size={16} />
                                </button>
                            </div>
                        </div>
                    </div>

                    <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
                        <span>{t('layout.languagesAllowed', { count: problem.languages.length })}</span>
                        {!isFileOnly && (
                            <>
                                <input
                                    ref={textFileInput}
                                    type="file"
                                    className="sr-only"
                                    tabIndex={-1}
                                    onChange={(e) => {
                                        void loadTextFile(e.target.files?.[0]);
                                        e.target.value = '';
                                    }}
                                />
                                <button
                                    type="button"
                                    onClick={() => textFileInput.current?.click()}
                                    disabled={isReadingFile}
                                    title={t('loadFromFileHint', { size: MAX_TEXT_SOURCE_BYTES / 1024 })}
                                    className="flex items-center gap-1.5 font-medium hover:text-primary transition-colors disabled:opacity-50"
                                >
                                    {isReadingFile ? <Loader2 size={14} className="animate-spin" /> : <FileText size={14} />}
                                    {t('loadFromFile')}
                                </button>
                            </>
                        )}
                    </div>

                    {isFileOnly ? (
                        <div className="flex-1 rounded-md border bg-card flex flex-col items-center justify-center gap-3 p-6 text-center">
                            <Upload size={32} className="text-muted-foreground" />
                            <p className="text-sm font-medium">{t('fileSubmit.label')}</p>
                            <input
                                ref={submissionFileInput}
                                type="file"
                                accept={fileExtension ? `.${fileExtension}` : undefined}
                                className="sr-only"
                                onChange={(e) => {
                                    pickSubmissionFile(e.target.files?.[0]);
                                    e.target.value = '';
                                }}
                            />
                            <button
                                type="button"
                                onClick={() => submissionFileInput.current?.click()}
                                className="max-w-full truncate rounded-md border bg-muted/30 px-4 py-2 text-sm font-medium hover:border-primary/40 hover:text-primary transition-all"
                            >
                                {submissionFile ? submissionFile.name : t('fileSubmit.choose')}
                            </button>
                            <p className="text-xs text-muted-foreground">
                                {t('fileSubmit.hint', {
                                    ext: fileExtension,
                                    size: selectedLanguage?.file_size_limit ?? 0,
                                })}
                            </p>
                        </div>
                    ) : (
                        <div className="flex-1 min-h-0 rounded-md border overflow-hidden shadow-inner bg-code-bg">
                            <CodeEditor
                                value={codeValue}
                                onChange={(val) => setCodeValue(val || '')}
                                language={language}
                            />
                        </div>
                    )}
                </div>

                {layout.r ? null : (
                    <div className="hidden lg:flex w-11 flex-col items-center gap-1 rounded-md border bg-card pt-1.5 pb-3 shadow-sm">
                        <button type="button" className={ibCls} onClick={() => toggleSide('r')}
                            title={`${t('layout.showEditor')}  ]`} aria-label={t('layout.showEditor')} aria-expanded={false}>
                            <PanelRightOpen size={16} />
                        </button>
                        <hr className="my-1 w-5" />
                        <button type="button" onClick={handleSubmitClick} disabled={isSubmitting}
                            title={t('submit')} aria-label={t('submit')}
                            className={cn(ibCls, 'bg-primary text-primary-foreground hover:bg-primary hover:text-primary-foreground hover:brightness-110 disabled:opacity-50')}>
                            {isSubmitting ? <Loader2 size={16} className="animate-spin" /> : <Send size={16} />}
                        </button>
                        <button type="button" onClick={() => toggleSide('r')} title={t('layout.showEditor')}
                            className="mt-2 whitespace-nowrap text-[13px] font-medium text-muted-foreground [writing-mode:vertical-rl] rotate-180">
                            {t('code')} <b className="font-semibold text-foreground">{langName}</b>
                        </button>
                    </div>
                )}
            </section>

            {/* Phones: the statement and the editor are stacked, so Submit has to
                stay reachable while reading. Same handler as the editor's own
                button - one submit path, no second copy of the checks. */}
            <div className="fixed inset-x-0 bottom-0 z-30 border-t bg-card p-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))] lg:hidden">
                {submitButton('h-11 w-full justify-center')}
            </div>

            {/* PDF Viewer Modal */}
            {showPdfViewer && problem.pdf_url && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
                    <div className="relative w-full h-full max-w-7xl mx-auto p-4">
                        {/* Modal header */}
                        <div className="absolute top-4 right-4 z-10 flex items-center gap-2">
                            <a
                                href={problemPdfApi.getPdfUrl(code)}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="flex items-center gap-2 px-4 py-2 bg-primary text-primary-foreground rounded-lg transition-all font-medium"
                            >
                                <ArrowUpRight size={16} />
                                {t('pdfViewer.openNewTab')}
                            </a>
                            <button
                                onClick={() => setShowPdfViewer(false)}
                                className="p-2 bg-white/10 hover:bg-white/20 rounded-lg transition-all text-white"
                                aria-label={t('pdfViewer.close')}
                            >
                                <X size={24} />
                            </button>
                        </div>

                        {/* PDF viewer */}
                        <div className="w-full h-full overflow-hidden rounded-lg shadow-2xl">{/* ui-check-allow: floating modal surface */}
                            <PdfStatementViewer code={code} variant="modal" />
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
