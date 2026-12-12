'use client';

import { Suspense, useEffect, useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { Problem } from '@/types';
import { Link, useRouter } from '@/navigation';
import { useSearchParams } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import {
    Ticket as TicketIcon,
    ArrowLeft,
    AlertCircle,
    FileText,
    MessageSquare,
    Loader2
} from 'lucide-react';
import { cn, formatPts } from '@/lib/utils';
import { useAuth } from '@/components/providers/AuthProvider';

type TicketFormValues = {
    title: string;
    body: string;
    problem_code?: string;
};

// useSearchParams needs a Suspense boundary at build time; the form is split
// out for that, not for reuse.
export default function CreateTicketPage() {
    return (
        <Suspense fallback={null}>
            <CreateTicketForm />
        </Suspense>
    );
}

function CreateTicketForm() {
    const t = useTranslations('Ticket');
    const searchParams = useSearchParams();

    // Built inside the component so the messages can go through t(); at module
    // scope they were unavoidably English and surfaced verbatim to the user.
    const ticketSchema = z.object({
        title: z.string().min(5, t('titleMinLength')),
        body: z.string().min(20, t('bodyMinLength')),
        problem_code: z.string().optional(),
    });
    const router = useRouter();
    const { user, loading } = useAuth();
    const [problemSearch, setProblemSearch] = useState('');
    const [selectedProblem, setSelectedProblem] = useState<Problem | null>(null);
    const [problemCleared, setProblemCleared] = useState(false);

    const isAuthenticated = !!user;

    // ?problem=<code> from the problem page's report link. Picking another
    // problem or clearing the field takes over from it, so no effect is needed.
    const initialProblemCode = searchParams.get('problem');

    const { data: problems } = useQuery({
        queryKey: ['problems-search', problemSearch],
        queryFn: async () => {
            if (!problemSearch) return [];
            const res = await api.get<{ data: Problem[] }>(`/problems?search=${encodeURIComponent(problemSearch)}&page_size=5`);
            return res.data.data;
        },
        enabled: !!problemSearch
    });

    const { data: initialProblem } = useQuery({
        queryKey: ['ticket-problem', initialProblemCode],
        queryFn: async () => {
            const res = await api.get<Problem>(`/problem/${initialProblemCode}`);
            return res.data;
        },
        enabled: !!initialProblemCode
    });

    const relatedProblem = selectedProblem ?? (problemCleared ? null : initialProblem ?? null);

    const createMutation = useMutation({
        mutationFn: async (data: TicketFormValues) => {
            const payload = {
                title: data.title,
                body: data.body,
                problem_code: data.problem_code || undefined,
            };
            const res = await api.post<{ message: string; id: number }>('/tickets', payload);
            return res.data;
        },
        onSuccess: (data) => {
            router.push(`/ticket/${data.id}`);
        }
    });

    const {
        register,
        handleSubmit,
        formState: { errors },
    } = useForm<TicketFormValues>({
        resolver: zodResolver(ticketSchema),
    });

    // Wait for the session check; redirecting before `user` arrives bounced
    // signed-in users to /login (same fix as TicketListContent).
    useEffect(() => {
        if (!loading && !user) router.push('/login');
    }, [loading, user, router]);

    if (!isAuthenticated) {
        return null;
    }

    const onSubmit = async (data: TicketFormValues) => {
        createMutation.mutate({ ...data, problem_code: relatedProblem?.code });
    };

    const handleSelectProblem = (problem: Problem) => {
        setSelectedProblem(problem);
        setProblemCleared(true);
        setProblemSearch('');
    };

    return (
        <div className="max-w-3xl mx-auto space-y-8 mt-4 pb-20">
            {/* Back Button */}
            <Link
                href="/tickets"
                className="inline-flex items-center gap-2 text-sm font-medium text-muted-foreground hover:text-primary transition-colors"
            >
                <ArrowLeft size={16} />
                {t('backToTickets')}
            </Link>

            {/* Header */}
            <div className="text-center space-y-2">
                <TicketIcon className="mx-auto text-primary" size={48} />
                <h1 className="text-2xl md:text-4xl font-semibold tracking-tight md:tracking-tighter">{t('createTitle')}</h1>
                <p className="text-muted-foreground font-medium opacity-80">{t('createDescription')}</p>
            </div>

            {/* Form */}
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
                <div className="bg-card border rounded-md p-8 shadow-sm space-y-6">
                    {/* Title */}
                    <div className="space-y-2">
                        <label htmlFor="ticket-title" className="text-sm font-medium ml-1 flex items-center gap-2">
                            <MessageSquare size={16} className="text-primary" />
                            {t('titleLabel')}
                        </label>
                        <input
                            id="ticket-title"
                            {...register('title')}
                            type="text"
                            placeholder={t('subjectPlaceholder')}
                            className={cn(
                                "w-full h-14 bg-muted/30 border rounded-md px-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none",
                                errors.title ? "border-destructive" : "border-muted-foreground/10"
                            )}
                        />
                        {errors.title && <p className="text-xs text-destructive ml-2">{errors.title.message}</p>}
                    </div>

                    {/* Problem Selection */}
                    <div className="space-y-2">
                        <label htmlFor="ticket-problem-search" className="text-sm font-medium ml-1 flex items-center gap-2">
                            <AlertCircle size={16} className="text-primary" />
                            {t('relatedProblemOptional')}
                        </label>
                        <div className="relative">
                            <input
                                id="ticket-problem-search"
                                type="text"
                                placeholder={t('searchProblemPlaceholder')}
                                className="w-full h-14 bg-muted/30 border border-muted-foreground/10 rounded-md px-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none"
                                value={relatedProblem ? `${relatedProblem.code} - ${relatedProblem.name}` : problemSearch}
                                onChange={(e) => {
                                    setProblemSearch(e.target.value);
                                    setSelectedProblem(null);
                                    setProblemCleared(true);
                                }}
                                onFocus={() => problemSearch && setSelectedProblem(null)}
                            />
                            {relatedProblem && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        setSelectedProblem(null);
                                        setProblemCleared(true);
                                    }}
                                    className="absolute right-4 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-destructive transition-colors"
                                >
                                    ×
                                </button>
                            )}
                        </div>

                        {/* Problem Search Results */}
                        {problemSearch && problems && problems.length > 0 && (
                            <div className="mt-2 bg-card border rounded-md overflow-hidden shadow-lg">
                                {problems.map((problem) => (
                                    <button
                                        key={problem.code}
                                        type="button"
                                        onClick={() => handleSelectProblem(problem)}
                                        className="w-full p-4 text-left hover:bg-muted/50 transition-colors flex items-center justify-between border-b last:border-b-0"
                                    >
                                        <div>
                                            <span className="font-mono font-medium text-primary">{problem.code}</span>
                                            <span className="ml-2 font-medium">{problem.name}</span>
                                        </div>
                                        <span className="text-xs font-medium text-muted-foreground">{t('pointsLabel', { points: formatPts(problem.points) })}</span>
                                    </button>
                                ))}
                            </div>
                        )}
                    </div>

                    {/* Description */}
                    <div className="space-y-2">
                        <label htmlFor="ticket-body" className="text-sm font-medium ml-1 flex items-center gap-2">
                            <FileText size={16} className="text-primary" />
                            {t('descriptionLabel')}
                        </label>
                        <textarea
                            id="ticket-body"
                            {...register('body')}
                            placeholder={t('messagePlaceholder')}
                            rows={8}
                            className={cn(
                                "w-full bg-muted/30 border rounded-md px-4 py-3 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none resize-none",
                                errors.body ? "border-destructive" : "border-muted-foreground/10"
                            )}
                        />
                        {errors.body && <p className="text-xs text-destructive ml-2">{errors.body.message}</p>}
                    </div>
                </div>

                {/* Submit Button */}
                <div className="flex justify-end gap-4">
                    <Link
                        href="/tickets"
                        className="inline-flex items-center justify-center px-8 h-14 rounded-md bg-muted text-muted-foreground font-medium hover:bg-muted/80 transition-all"
                    >
                        {t('cancelButton')}
                    </Link>
                    <button
                        type="submit"
                        disabled={createMutation.isPending}
                        className="px-8 h-14 rounded-md bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-all flex items-center gap-2 disabled:opacity-50 "
                    >
                        {createMutation.isPending && <Loader2 size={18} className="animate-spin" />}
                        {t('create')}
                    </button>
                </div>
            </form>
        </div>
    );
}
