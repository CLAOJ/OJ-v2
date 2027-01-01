'use client';

import { useQuery, useMutation } from '@tanstack/react-query';
import { useRouter, Link } from '@/navigation';
import { useTranslations } from 'next-intl';
import dynamic from 'next/dynamic';
import api, { problemClarificationApi, problemPdfApi, problemSubmitApi } from '@/lib/api';
import { ProblemDetail } from '@/types';
import MathRenderer from '@/components/ui/MathRenderer';
import CodeEditor from '@/components/ui/CodeEditor';
import { useCodeDraft } from '@/hooks/useCodeDraft';
import EditorThemeSelect from '@/components/ui/EditorThemeSelect';
import { dropDraft, isStaleDraft, loadDraft, saveDraft, store } from '@/lib/codeDraft';
import { isStockSource, templateFor } from '@/lib/codeLanguage';
import { ProblemExams } from '@/components/problems/ProblemExams';
import { HiddenNotice } from '@/components/common/HiddenNotice';
import { Badge } from '@/components/ui/Badge';
import { AttemptBar } from '@/components/exams/AttemptBar';
import { LanguageLimitNote } from '@/components/problems/LanguageLimitNote';
import { LockedNotice } from '@/components/problems/LockedNotice';
import { SampleNotice } from '@/components/problems/SampleNotice';
import { ProblemTimeLeft } from '@/components/exams/TimeLeft';
import { useActiveContest } from '@/lib/activeContest';
import { useRecountAttempt, useRunningAttempt } from '@/lib/examAttempts';
import { useLock } from '@/lib/examLock';
import { ContestBar } from '@/components/contests/ContestBar';
import { useTopicName } from '@/lib/topicName';
import { Skeleton } from '@/components/ui/Skeleton';
import { useState, useEffect, useRef, use, type ReactNode, type CSSProperties } from 'react';
import { useCommentHash } from '@/hooks/useCommentHash';
import {
    Clock,
    HardDrive,
    User as UserIcon,
    Tag,
    Tags,
    Send,
    Loader2,
    Activity,
    ArrowUpRight,
    Award,
    Eye,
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
import { useMediaQuery } from '@/hooks/useMediaQuery';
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

// Per-browser conveniences only.
const LAYOUT_KEY = 'claoj-problem-layout';
const LANG_KEY = 'claoj-problem-lang';

// Which side columns are open on a wide screen, and the editor width once dragged.
type Layout = { l: boolean; r: boolean; rw?: number };

// Sidebar rows and icon buttons are 40px on phones (a finger needs that much);
// `sm:` puts back today's compact size. Every consumer is either the phone
// sidebar or a lg-only rail/header control, so the wide layout is unchanged.
const rowCls = 'flex w-full items-center gap-2.5 -mx-2 px-2 py-2.5 sm:py-1.5 rounded-md text-sm font-medium text-foreground hover:bg-primary/5 hover:text-primary transition-colors [&>svg]:text-muted-foreground hover:[&>svg]:text-primary';
const ibCls = 'inline-grid place-items-center size-10 sm:size-8 shrink-0 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground transition-colors';

// The two-pane layout starts at 64rem; the phone tab strip and the panel
// labelling below follow the same breakpoint.
const WIDE_QUERY = '(min-width: 64rem)';

// One colour per verdict state, so the details aside and the phone badge over
// the statement can never disagree. `attempted` is raw amber, not the `warning`
// token: `text-warning` in light mode (#ffa000) is 1.9:1 on its own /10 tint,
// amber-700 is 4.7:1, and the amber-400 dark pair is 8:1.
const verdictBox = (solved: boolean, attempted: boolean) =>
    solved ? 'bg-success/10 border-success/30' : attempted ? 'bg-warning/10 border-warning/30' : 'bg-card';
const verdictText = (solved: boolean, attempted: boolean) =>
    solved ? 'text-success' : attempted ? 'text-amber-700 dark:text-amber-400' : 'text-muted-foreground';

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
    const topicName = useTopicName();
    const tAuth = useTranslations('Auth');
    const tAttempts = useTranslations('ExamAttempts');
    const running = useRunningAttempt();
    const contest = useActiveContest();
    const tContest = useTranslations('Contest');
    const inStrict = !!contest?.strict && contest.problems.includes(code);
    // Names the attempt or the strict contest that starts with an empty editor.
    const attemptId = running === undefined || contest === undefined ? undefined
        : running?.problems.some(p => p.code === code) ? running.id
            : inStrict ? `contest:${contest.key}:${contest.started_at}` : null;
    const commentsClosed = !!attemptId;
    // Exam mode and strict contests close every page these would lead to.
    const lock = useLock();
    const { requireAuth } = useRequireAuth();
    const { value: codeValue, revision, replace: replaceCode, onChange: editCode } = useCodeDraft();
    // Types hint at the solution, so they stay folded until asked for, on
    // every visit (v1 problem.html folds them too). Never saved.
    const [typesOpen, setTypesOpen] = useState(false);
    // Points give away how hard a problem is, so they stay hidden the same way.
    const [pointsShown, setPointsShown] = useState(false);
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
    // 'code' is a tab on phones only; wide screens show the editor beside the
    // statement and treat it as 'problem'.
    const [tab, setTabState] = useState<'problem' | 'code' | 'comments'>('problem');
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

    // On a phone the statement and the editor are separate tabs. Coming back
    // from a submission (browser Back) reopens the editor, and switching tabs
    // returns to where the statement was scrolled. Wide screens (lg, 64rem)
    // keep the editor beside the statement: no Code tab, no scrolling.
    const tabKey = `claoj-problem-tab:${code}`;
    const scrollMemo = useRef<Record<string, number>>({});
    // null on the server and during hydration, which render the wide markup.
    const isWide = useMediaQuery(WIDE_QUERY);
    const isPhoneLayout = () => !window.matchMedia(WIDE_QUERY).matches;
    const setTab = (next: 'problem' | 'code' | 'comments') => {
        if (next === tab) return;
        if (!isPhoneLayout()) {
            if (next !== 'code') setTabState(next);
            return;
        }
        scrollMemo.current[tab] = window.scrollY;
        setTabState(next);
        try { sessionStorage.setItem(tabKey, next); } catch { /* storage blocked */ }
        requestAnimationFrame(() => window.scrollTo(0, next === 'code' ? 0 : scrollMemo.current[next] ?? 0));
    };
    useEffect(() => {
        if (!isPhoneLayout()) return;
        let saved: string | null = null;
        try { saved = sessionStorage.getItem(tabKey); } catch { /* storage blocked */ }
        if (saved === 'code' || searchParams.get('resubmit')) setTabState('code');
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [tabKey]);
    // A notification leads to one comment.
    const commentTarget = useCommentHash();
    useEffect(() => { if (commentTarget.id) setTabState('comments'); }, [commentTarget]);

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
    // Code that was submitted, here or before "Resubmit": not a draft until changed.
    const submitted = useRef<string | null>(null);
    const attempted = !!problem?.is_attempted;
    const codeFor = (key: string) => {
        const draft = loadDraft(code, key, { attempted, attempt: attemptId });
        return (prev: string) => draft ?? (isStockSource(prev) ? templateFor(key) : prev);
    };

    // The page may learn only after loading a draft that the visitor submitted
    // here before, or that a mock exam has started: take that code back.
    useEffect(() => {
        if (codeValue === submitted.current || !isStaleDraft(code, language, codeValue, { attempted, attempt: attemptId })) return;
        replaceCode(templateFor(language));
        // eslint-disable-next-line react-hooks/exhaustive-deps -- only when either becomes known
    }, [attempted, attemptId]);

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
        replaceCode(codeFor(preferred.key));
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [problem, language]);

    const pickLanguage = (key: string) => {
        setLanguage(key);
        setLangOpen(false);
        setSubmissionFile(null);
        replaceCode(codeFor(key));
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
        submitted.current = resubmitData.source;
        replaceCode(resubmitData.source);
        toast.success(t('resubmitLoaded', { id: resubmitId }));
    }, [resubmitId, resubmitData, problem, t, replaceCode]);

    const { data: editorialData } = useQuery({
        queryKey: ['editorial', code],
        queryFn: async () => {
            const res = await api.get<{ exists: boolean; published: boolean }>(`/problem/${code}/solution/exists`);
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

    const codeRef = useRef(codeValue);
    useEffect(() => { codeRef.current = codeValue; }, [codeValue]);

    // Save the draft shortly after typing stops; a stock template is not a draft.
    useEffect(() => {
        if (!language || isFileOnly) return;
        const id = setTimeout(() => {
            if (isStockSource(codeValue) || codeValue === submitted.current) dropDraft(code, language);
            else saveDraft(code, language, codeValue, attemptId);
        }, 400);
        return () => clearTimeout(id);
    }, [code, language, codeValue, isFileOnly, attemptId]);

    const recountAttempt = useRecountAttempt();
    const { mutate: submitSolution, isPending: isSubmitting } = useMutation({
        mutationFn: async () => {
            const body = isFileOnly
                ? { language, file: submissionFile ?? undefined }
                : { language, source: codeValue };
            const res = await problemSubmitApi.submit(code, body, contestKey);
            return { id: res.data.submission_id, language, source: isFileOnly ? null : codeValue };
        },
        onSuccess: (sent) => {
            if (sent.source !== null) {
                submitted.current = sent.source;
                // Not what was typed while the submission was on its way.
                if (sent.source === codeRef.current) dropDraft(code, sent.language);
            }
            recountAttempt();
            router.push(`/submission/${sent.id}`);
        },
        onError: (err) => {
            const data = (err as { response?: { data?: { error?: string; code?: string } } }).response?.data;
            toast.error((data?.code === 'no_tests' ? t('noTests') : data?.error) || t('submitFailed'));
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
            replaceCode(await file.text());
        } catch {
            toast.error(t('fileSubmit.errors.unreadable'));
        } finally {
            setIsReadingFile(false);
        }
    };

    const handleSubmitClick = () => requireAuth(() => {
        if (problem?.locked) return; // the shortcut of the editor comes here too
        if (isFileOnly && !submissionFile) {
            // The file picker lives in the editor column; open it if folded.
            if (!layout.r) toggleSide('r');
            setTab('code');
            toast.error(t('fileSubmit.errors.missing'));
            return;
        }
        // A blank editor or the untouched starter template is never a real
        // attempt (e.g. a stray click on Submit); don't spend a submission on it.
        if (!isFileOnly && isStockSource(codeValue)) {
            if (!layout.r) toggleSide('r');
            setTab('code');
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
    const pdfFirst = !!problem.pdf_url && /^\s*##\s/.test(problem.description ?? '');
    // Wide screens have no Code tab; the editor is always on show there.
    const wideTab = tab === 'code' ? 'problem' : tab;
    const statusLabel = problem.is_solved ? t('solved') : problem.is_attempted ? t('attempted') : t('unsolved');
    const langName = selectedLanguage?.name ?? '';
    const lw = layout.l ? 272 : 44;
    const gridStyle = {
        '--pw-rw': layout.r ? (layout.rw ? `${layout.rw}px` : 'clamp(440px, 40vw, 900px)') : '44px',
        '--pw-cols': `${lw + 16}px minmax(0,1fr) 16px var(--pw-rw)`,
    } as CSSProperties;

    const links = {
        all: `/submissions?problem=${problem.code}`,
        mine: lock ? lock.mine : user ? `/submissions?problem=${problem.code}&user=${encodeURIComponent(user.username)}` : '',
        best: `/submissions?problem=${problem.code}&best=1`,
    };

    const submitButton = (
        <button
            onClick={handleSubmitClick}
            disabled={isSubmitting || !!problem.locked}
            aria-describedby={problem.locked ? 'submit-locked' : undefined}
            className="flex min-h-10 sm:min-h-0 items-center gap-2 px-4 py-2 rounded-xl bg-primary text-primary-foreground text-sm font-medium transition-all disabled:opacity-50"
        >
            {isSubmitting ? <Loader2 size={16} className="animate-spin" /> : <Send size={16} />}
            {t('submit')}
        </button>
    );

    return (
        <>
        {/* Phones: the workspace has no top padding of its own. */}
        <div className="max-lg:pt-4 empty:hidden"><ContestBar contestKey={contestKey} problem={problem.code} /><AttemptBar current={problem.code} className="mb-4" /></div>
        <div
            ref={gridRef}
            data-problem-workspace
            style={gridStyle}
            className={cn(
                'flex flex-col gap-4 lg:grid lg:gap-0 lg:items-start lg:[grid-template-columns:var(--pw-cols)]',
                !dragging && 'lg:transition-[grid-template-columns] lg:duration-200 motion-reduce:transition-none'
            )}
        >
            {/* Phones: statement, editor and comments are tabs pinned under the navbar.
                The tab ids are `m-tab-*` and the desktop ones `tab-*`, so a panel can be
                labelled by whichever strip is actually on screen (see below). */}
            <div className="order-first lg:hidden sticky top-14 z-30 -mx-4 border-b bg-background/95 px-4 py-2 backdrop-blur">
                <div role="tablist" aria-label={problem.code} className="grid grid-cols-3 gap-1 rounded-lg bg-muted p-1">
                    {(['problem', 'code', 'comments'] as const).map(id => (
                        <button
                            key={id}
                            type="button"
                            role="tab"
                            id={`m-tab-${id}`}
                            aria-selected={tab === id}
                            aria-controls={`panel-${id}`}
                            onClick={() => setTab(id)}
                            className={cn(
                                'flex h-11 sm:h-9 items-center justify-center gap-1.5 rounded-md text-sm font-medium transition-colors',
                                tab === id ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'
                            )}
                        >
                            {id === 'problem' ? <FileText size={15} /> : id === 'code' ? <Code2 size={15} /> : <MessageSquare size={15} />}
                            {id === 'problem' ? t('layout.tabProblem') : id === 'code' ? t('layout.tabCode') : t('layout.tabComments')}
                        </button>
                    ))}
                </div>
            </div>

            {/* Left: problem details. Folds to a rail of icon links. */}
            <aside
                aria-label={t('details')}
                className={cn(
                    'order-3 lg:order-none lg:sticky lg:top-20 lg:mr-4 lg:max-h-[calc(100vh-96px)] min-w-0 flex flex-col',
                    tab !== 'problem' && 'max-lg:hidden'
                )}
            >
                <div className={cn(
                    'min-h-0 overflow-auto rounded-md border shadow-sm lg:min-w-[256px]',
                    !layout.l && 'lg:hidden',
                    verdictBox(problem.is_solved, problem.is_attempted)
                )}>
                    <div className="flex items-start justify-between gap-2 border-b py-3 pl-4 pr-2">
                        <div>
                            <p className={cn(
                                'text-xs font-semibold',
                                verdictText(problem.is_solved, problem.is_attempted)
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
                            <Fact icon={<Award size={15} />} label={t('points')}>
                                <button
                                    type="button"
                                    onClick={() => setPointsShown(shown => !shown)}
                                    aria-pressed={pointsShown}
                                    title={pointsShown ? t('hidePoints') : t('showPoints')}
                                    className="inline-flex min-h-10 sm:min-h-0 items-center gap-1.5 rounded px-2 sm:px-1 -mx-1 hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                >
                                    {pointsShown ? formatPts(problem.points) : (
                                        <span className="inline-flex items-center gap-1 text-[13px] font-normal text-muted-foreground"><Eye size={14} />{t('reveal')}</span>
                                    )}
                                </button>
                            </Fact>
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
                                        {problem.authors.map(a => lock ? <span key={a.username}>{a.username}</span> : (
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
                                    {lock ? problem.license.display || problem.license.name : (
                                        <Link href={`/license/${problem.license.key}`} className="text-primary hover:underline">
                                            {problem.license.display || problem.license.name}
                                        </Link>
                                    )}
                                </Fact>
                            )}
                        </dl>
                    </Section>

                    <Section label={t('activity')}>
                        <nav aria-label={t('activity')}>
                            {!lock && <Link href={links.all} className={rowCls}><Activity size={16} />{t('allSubmissions')}</Link>}
                            {showMine && (
                                <Link href={links.mine} className={rowCls}><History size={16} />{t('mySubmissions')}</Link>
                            )}
                            {!lock && <Link href={links.best} className={rowCls}><Trophy size={16} />{t('bestSolutions')}</Link>}
                            {!lock && editorialData?.exists && (
                                <Link href={`/problem/${code}/editorial`} className={rowCls}>
                                    <BookOpen size={16} />{t('editorial')}
                                    {!editorialData.published && (
                                        <Badge variant="secondary" className="ml-auto font-medium">{t('editorialUnpublished')}</Badge>
                                    )}
                                </Link>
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
                        {!lock && <Link href={problemReportPath(problem.code)} className={rowCls}><Flag size={16} />{t('reportProblem')}</Link>}
                        {/* v1 problem.html: "My tickets" for users who already have one here. */}
                        {!lock && !problem.can_edit && problem.has_tickets && (
                            <Link href={problemTicketsPath(problem.code)} className={rowCls}><MessageSquare size={16} />{t('myTickets')}</Link>
                        )}
                    </Section>

                    {/* v1 problem.html: tickets, problem and test data for editors. */}
                    {!lock && problem.can_edit && (
                        <Section label={t('layout.admin')}>
                            <Link href={problemTicketsPath(problem.code)} className={rowCls}><MessageSquare size={16} />{t('manageTickets')}</Link>
                            <Link href={`/admin/problems/${problem.code}/edit`} className={rowCls}><Pencil size={16} />{t('editProblem')}</Link>
                            {!problem.is_manually_managed && (
                                <Link href={`/admin/problems/${problem.code}/edit?part=tests`} className={rowCls}><Database size={16} />{t('editTestData')}</Link>
                            )}
                        </Section>
                    )}

                    {problem.types.length > 0 && (
                        <Section>
                            <button
                                type="button"
                                onClick={() => setTypesOpen(open => !open)}
                                aria-expanded={typesOpen}
                                aria-controls="problem-types-list"
                                className={rowCls}
                            >
                                <Tags size={16} />{t('problemTypes')}
                                <ChevronDown size={14} className={cn('ml-auto transition-transform', !typesOpen && '-rotate-90')} />
                            </button>
                            <div id="problem-types-list" hidden={!typesOpen} className="mt-2 flex flex-wrap gap-1.5">
                                {problem.types.map(type => (
                                    <Badge key={type.slug ?? type.name} variant="secondary" className="bg-muted/50 font-medium">
                                        {topicName(type)}
                                    </Badge>
                                ))}
                            </div>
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
                        {!lock && <Link href={links.all} className={ibCls} title={t('allSubmissions')} aria-label={t('allSubmissions')}><Activity size={16} /></Link>}
                        {showMine && (
                            <Link href={links.mine} className={ibCls} title={t('mySubmissions')} aria-label={t('mySubmissions')}><History size={16} /></Link>
                        )}
                        {!lock && <Link href={links.best} className={ibCls} title={t('bestSolutions')} aria-label={t('bestSolutions')}><Trophy size={16} /></Link>}
                        {!lock && <Link href={problemReportPath(problem.code)} className={ibCls} title={t('reportProblem')} aria-label={t('reportProblem')}><Flag size={16} /></Link>}
                        <button type="button" onClick={() => toggleSide('l')} title={t('layout.showDetails')}
                            className="mt-2 whitespace-nowrap text-[13px] font-medium text-muted-foreground">
                            {/* On the button itself older Chrome ignores the writing mode. */}
                            <span className="block [writing-mode:vertical-rl] rotate-180">
                                <b className="font-semibold text-foreground">{problem.code}</b> · {problem.time_limit}s · {formatMemoryLimit(problem.memory_limit)}
                            </span>
                        </button>
                    </div>
                )}
            </aside>

            {/* Middle: statement and comments. */}
            <section className={cn('order-1 lg:order-none min-w-0', tab === 'code' && 'max-lg:hidden')}>
                <div className="mx-auto max-w-[940px]">
                    <div className="sticky top-16 z-20 -mt-3 hidden lg:flex flex-wrap items-center gap-x-3 gap-y-2 bg-background py-3">
                        <div role="tablist" aria-label={problem.code} className="flex gap-1 rounded-md bg-muted p-0.5">
                            {(['problem', 'comments'] as const).map(id => (
                                <button
                                    key={id}
                                    type="button"
                                    role="tab"
                                    id={`tab-${id}`}
                                    aria-selected={wideTab === id}
                                    aria-controls={`panel-${id}`}
                                    onClick={() => setTab(id)}
                                    className={cn(
                                        'h-8 rounded px-3 text-sm font-medium transition-colors',
                                        wideTab === id ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'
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

                    <div id="panel-problem" role="tabpanel" aria-labelledby={isWide === false ? 'm-tab-problem' : 'tab-problem'} hidden={tab === 'comments'} className="space-y-4">
                        {!lock && (
                            <HiddenNotice kind="problem" canEdit={problem.can_edit} visible={problem.is_public} editHref={`/admin/problems/${problem.code}/edit`} />
                        )}
                        {/* On a phone the editor, with the same notice, is behind a tab. */}
                        <LockedNotice problem={problem} className={layout.r ? 'lg:hidden' : undefined} />
                        {!lock && <SampleNotice problem={problem} />}
                        <header className="space-y-2 max-lg:pt-3">
                            <h1 className="text-2xl sm:text-3xl lg:text-4xl font-semibold tracking-tight leading-tight text-balance">
                                {problem.name}
                            </h1>
                            {/* On a phone the details column sits below the statement,
                                so the limits that matter while reading come up here. */}
                            <div className="flex flex-wrap gap-1.5 lg:gap-2 lg:pt-2">
                                {(problem.is_solved || problem.is_attempted) && (
                                    <Badge variant="outline" className={cn(
                                        'lg:hidden gap-1 font-medium',
                                        verdictBox(problem.is_solved, problem.is_attempted),
                                        verdictText(problem.is_solved, problem.is_attempted)
                                    )}>
                                        {problem.is_solved && <Check size={12} />}{statusLabel}
                                    </Badge>
                                )}
                                <Badge variant="outline" className="lg:hidden gap-1 font-medium text-muted-foreground" title={t('timeLimit')}>
                                    <Clock size={12} />{problem.time_limit}s
                                </Badge>
                                <Badge variant="outline" className="lg:hidden gap-1 font-medium text-muted-foreground" title={t('memoryLimit')}>
                                    <HardDrive size={12} />{formatMemoryLimit(problem.memory_limit)}
                                </Badge>
                                {problem.file_io && (
                                    // Every width: the details panel folds away below 1400px, and reading
                                    // stdin on a file I/O problem fails every test.
                                    <Badge variant="outline" className="gap-1 font-mono font-medium text-foreground lg:px-3 lg:py-1" title={t('ioMethod')}>
                                        <Monitor size={12} />
                                        <span className="max-lg:hidden">{t('fileIoInput')}:</span> {problem.file_io.input}
                                        <span className="max-lg:hidden">· {t('fileIoOutput')}:</span> {problem.file_io.output}
                                    </Badge>
                                )}
                                {problem.is_organization_private && (
                                    <Badge variant="outline" className="font-medium text-foreground lg:px-3 lg:py-1">
                                        {problem.organizations?.length ? (
                                            <span>
                                                {problem.organizations.map((o, i) => (
                                                    <span key={o.id}>
                                                        {i > 0 && ', '}
                                                        {lock ? o.name : <Link href={`/organization/${o.id}-${o.slug}`} className="text-primary hover:underline">{o.name}</Link>}
                                                    </span>
                                                ))}
                                            </span>
                                        ) : t('orgPrivate')}
                                    </Badge>
                                )}
                                {problem.partial && (
                                    <Badge variant="outline" className="border-warning/30 bg-warning/5 text-amber-600 font-medium lg:px-3 lg:py-1">
                                        {t('partialScoring')}
                                    </Badge>
                                )}
                            </div>
                            {/* Not in the details panel, which folds away below 1400px. */}
                            <ProblemExams code={problem.code} />
                        </header>

                        {/* Text that opens with a section ("## Dữ liệu vào") has its story in
                            the PDF, so the PDF goes first; corrections stay above it. */}
                        {pdfFirst && <PdfStatementViewer code={code} />}
                        {/* Phones read the statement edge to edge: a card inside
                            the page padding costs two margins on a narrow screen. */}
                        {(problem.description?.trim() || !problem.pdf_url) && (
                            <div className="prose prose-sm dark:prose-invert max-w-none leading-relaxed lg:bg-card lg:border lg:rounded-md lg:p-4 lg:shadow-sm">
                                {problem.description?.trim()
                                    ? <MathRenderer content={problem.description} copyable />
                                    : <p className="text-muted-foreground">{t('noStatement')}</p>}
                            </div>
                        )}
                        {problem.pdf_url && !pdfFirst && <PdfStatementViewer code={code} />}

                        {clarCount > 0 && (
                            <section id="clarifications" className="space-y-4 scroll-mt-36">
                                <h2 className="text-lg lg:text-2xl font-semibold flex items-center gap-2">
                                    <MessageSquare className="size-5 lg:size-6" />
                                    {t('problemClarifications')}
                                </h2>
                                <div className="space-y-3">
                                    {clarificationsData!.map((clar) => (
                                        <div key={clar.id} className="bg-card border rounded-md p-4 lg:p-6">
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

                        {/* Phones: done reading, go write. */}
                        <button
                            type="button"
                            onClick={() => setTab('code')}
                            className="lg:hidden flex h-11 w-full items-center justify-center gap-2 rounded-md bg-primary text-sm font-semibold text-primary-foreground shadow-sm active:brightness-110"
                        >
                            <Code2 size={16} />{t('layout.writeSolution')}
                        </button>
                    </div>

                    <div id="panel-comments" role="tabpanel" aria-labelledby={isWide === false ? 'm-tab-comments' : 'tab-comments'} hidden={tab !== 'comments'} className="max-lg:pt-3">
                        {commentsClosed
                                ? <p className="py-6 text-sm text-muted-foreground">{tAttempts(inStrict ? 'commentsClosedContest' : 'commentsClosed')}</p>
                                : <Comments page={`p:${problem.code}`} problemName={problem.name} contextType="problem"
                                    closed={contest?.use_clarifications && contest.problems.includes(code) ? tContest('commentsClosed') : undefined} />}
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

            {/* Right: editor. Folds to a rail whose button reopens it (no submit there).
                On phones it is also the panel the Code tab controls, so it carries the
                id the tab points at and is labelled by it; the wide layout keeps the
                plain `aria-label`. */}
            <section
                data-pw-right
                id="panel-code"
                role={isWide === false ? 'tabpanel' : undefined}
                aria-labelledby={isWide === false ? 'm-tab-code' : undefined}
                // Only when nothing labels it: aria-labelledby wins over aria-label.
                aria-label={isWide === false ? undefined : t('layout.editor')}
                className={cn(
                    'order-2 lg:order-none min-w-0 flex flex-col lg:sticky lg:top-20',
                    // A phone's Code tab fills the screen under the navbar and the tab row
                    // (the row is 44px on phones, hence 10rem not 9.5rem).
                    'h-[calc(100dvh-10rem)] min-h-[360px] lg:h-[calc(100vh-96px)] lg:min-h-[460px]',
                    !layout.r && 'lg:h-auto lg:min-h-0',
                    tab !== 'code' && 'max-lg:hidden'
                )}
            >
                <div className={cn('flex flex-1 min-h-0 flex-col gap-2 lg:gap-3 lg:min-w-[400px]', !layout.r && 'lg:hidden')}>
                    {!isFileOnly && (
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
                    )}
                    <div className="bg-card border rounded-md shadow-sm">
                        <div className="flex flex-wrap sm:flex-nowrap justify-between items-center gap-2 p-1.5 lg:p-2">
                            <div className="flex min-w-0 items-center gap-2 lg:pl-2">
                                <Code2 size={16} className="hidden lg:block text-muted-foreground" />
                                {/* Phones get the system picker: big rows, no tiny popover. */}
                                <select
                                    value={language}
                                    onChange={(e) => pickLanguage(e.target.value)}
                                    aria-label={t('layout.language')}
                                    className="lg:hidden h-11 sm:h-9 min-w-0 max-w-[12rem] rounded-md border bg-background px-2 text-base sm:text-sm font-medium outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                >
                                    {problem.languages.map(l => (
                                        <option key={l.key} value={l.key}>{l.name}</option>
                                    ))}
                                </select>
                                <div
                                    className="relative hidden lg:block"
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
                            <div className="flex shrink-0 items-center gap-1.5 lg:gap-2">
                                {!isFileOnly && (
                                    <button
                                        type="button"
                                        onClick={() => textFileInput.current?.click()}
                                        disabled={isReadingFile}
                                        aria-label={t('loadFromFile')}
                                        title={t('loadFromFileHint', { size: MAX_TEXT_SOURCE_BYTES / 1024 })}
                                        className={cn(ibCls, 'lg:hidden size-10 sm:size-9 disabled:opacity-50')}
                                    >
                                        {isReadingFile ? <Loader2 size={16} className="animate-spin" /> : <Upload size={16} />}
                                    </button>
                                )}
                                <span className="text-sm"><ProblemTimeLeft code={problem.code} /></span>
                                {submitButton}
                                <button type="button" className={cn(ibCls, 'hidden lg:inline-grid')} onClick={() => toggleSide('r')}
                                    title={`${t('layout.hideEditor')}  ]`} aria-label={t('layout.hideEditor')} aria-expanded>
                                    <PanelRightClose size={16} />
                                </button>
                            </div>
                        </div>
                    </div>

                    <LockedNotice problem={problem} id="submit-locked" />
                    <LanguageLimitNote limits={problem.language_limits} language={selectedLanguage} />

                    <div className="hidden lg:flex items-center justify-between gap-2 text-xs text-muted-foreground">
                        <span>{t('layout.languagesAllowed', { count: problem.languages.length })}</span>
                        {!isFileOnly && (
                            <div className="flex items-center gap-3">
                                <EditorThemeSelect />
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
                            </div>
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
                                key={revision}
                                value={codeValue}
                                onChange={editCode}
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
                        {/* Only opens the editor: no submit on the folded rail, so a
                            stray click can't send code the user never looked at. */}
                        <button type="button" onClick={() => toggleSide('r')}
                            title={`${t('layout.showEditor')}  ]`} aria-expanded={false}
                            className="flex w-8 flex-col items-center gap-2 rounded-md bg-primary py-2.5 text-primary-foreground shadow-sm transition hover:brightness-110 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-card">
                            <Code2 size={16} aria-hidden />
                            <span className="whitespace-nowrap text-[13px] font-semibold [writing-mode:vertical-rl] rotate-180">
                                {t('layout.writeCode')} · {langName}
                            </span>
                        </button>
                    </div>
                )}
            </section>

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
        </>
    );
}
