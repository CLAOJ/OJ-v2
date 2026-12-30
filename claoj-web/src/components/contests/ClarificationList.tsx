'use client';

import { useState, type ReactNode } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { apiErrorMessage } from '@/lib/apiError';
import { toast } from 'sonner';
import { Badge } from '@/components/ui/Badge';
import { MessageSquare, MessageSquarePlus, ChevronDown, ChevronUp, Send, Loader2 } from 'lucide-react';
import dayjs from 'dayjs';

export interface ContestClarification {
    id: number;
    question: string;
    answer?: string;
    is_answered: boolean;
    create_time: string;
    /** Everyone sees the answer. */
    is_public?: boolean;
    /** Empty for who may not know. */
    author?: string;
}

interface ContestClarificationListProps {
    contestKey: string;
    canCreate?: boolean;
    isAdmin?: boolean;
    /** Look for new ones while the page is open. */
    live?: boolean;
}

interface AnswerDraft {
    text: string;
    isPublic: boolean;
}

const emptyDraft: AnswerDraft = { text: '', isPublic: true };

/** The head of a question: opens it for staff, who may have many; contestants see all of it. */
function Row({ onClick, open, children }: { onClick?: () => void; open: boolean; children: ReactNode }) {
    if (!onClick) return <div className="px-4 pt-4 pb-3">{children}</div>;
    const Chevron = open ? ChevronUp : ChevronDown;
    return (
        <button onClick={onClick} aria-expanded={open} className="w-full p-4 flex items-center justify-between gap-3 hover:bg-muted/30 transition-colors">
            {children}
            <Chevron size={20} className="shrink-0 text-muted-foreground" aria-hidden />
        </button>
    );
}

export function ContestClarificationList({ contestKey, canCreate, isAdmin, live }: ContestClarificationListProps) {
    const t = useTranslations('Contest.qa');
    const tc = useTranslations('Common');
    const [showCreateForm, setShowCreateForm] = useState(false);
    const [expandedId, setExpandedId] = useState<number | null>(null);
    const [newQuestion, setNewQuestion] = useState('');
    // One draft per clarification: an answer written for one contestant's
    // question must never surface under another question.
    const [drafts, setDrafts] = useState<Record<number, AnswerDraft>>({});
    const queryClient = useQueryClient();

    const draftFor = (id: number): AnswerDraft => drafts[id] ?? emptyDraft;

    const updateDraft = (id: number, patch: Partial<AnswerDraft>) => {
        setDrafts(prev => ({ ...prev, [id]: { ...(prev[id] ?? emptyDraft), ...patch } }));
    };

    const { data: clarifications, isLoading } = useQuery({
        queryKey: ['contest-clarifications', contestKey],
        queryFn: async () => {
            // contest clarifications return { results } (not { data })
            const res = await api.get<{ results: ContestClarification[] }>(
                `/contest/${contestKey}/clarifications`
            );
            return res.data.results || [];
        },
        refetchInterval: live ? 30_000 : false,
    });

    const createMutation = useMutation({
        mutationFn: async (question: string) => {
            await api.post(`/contest/${contestKey}/clarifications`, { question });
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['contest-clarifications', contestKey] });
            setShowCreateForm(false);
            setNewQuestion('');
            toast.success(t('sent'));
        },
        onError: (error) => toast.error(apiErrorMessage(error, t('clarification_create_failed'))),
    });

    const answerMutation = useMutation({
        mutationFn: async ({ id, answer, isPublic }: { id: number; answer: string; isPublic: boolean }) => {
            await api.post(`/contest/${contestKey}/clarification/${id}/answer`, {
                answer,
                is_public: isPublic
            });
        },
        onSuccess: (_data, variables) => {
            queryClient.invalidateQueries({ queryKey: ['contest-clarifications', contestKey] });
            // Only the answered clarification loses its draft.
            setDrafts(prev => ({ ...prev, [variables.id]: emptyDraft }));
        },
        onError: (error) => toast.error(apiErrorMessage(error, t('clarification_answer_failed'))),
    });

    const handleCreate = () => {
        if (newQuestion.trim()) {
            createMutation.mutate(newQuestion.trim());
        }
    };

    const handleAnswer = (id: number) => {
        const draft = draftFor(id);
        if (draft.text.trim()) {
            answerMutation.mutate({ id, answer: draft.text.trim(), isPublic: draft.isPublic });
        }
    };

    if (isLoading) {
        return (
            <div className="space-y-2">
                {[1, 2, 3].map(i => (
                    <div key={i} className="h-16 bg-muted/50 rounded-xl animate-pulse" />
                ))}
            </div>
        );
    }

    return (
        <div className="space-y-4">
            {!isAdmin && (
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <p className="max-w-prose text-sm text-muted-foreground">{t(canCreate ? 'hint' : 'askWhen')}</p>
                    {canCreate && <button
                        aria-expanded={showCreateForm}
                        onClick={() => setShowCreateForm(!showCreateForm)}
                        className="min-h-10 px-4 py-2 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 transition-colors flex items-center gap-2"
                    >
                        <MessageSquarePlus size={18} />
                        {t('ask_clarification')}
                    </button>}
                </div>
            )}

            {canCreate && showCreateForm && (
                <div className="bg-card border rounded-xl p-4 space-y-3">
                    <h3 className="font-bold">{t('new_clarification_question')}</h3>
                    <textarea
                        className="w-full p-3 rounded-xl bg-muted border min-h-[100px] focus:ring-2 focus:ring-primary/20 outline-none resize-none max-sm:text-base"
                        placeholder={t('clarification_question_placeholder')}
                        aria-label={t('new_clarification_question')}
                        maxLength={2000}
                        value={newQuestion}
                        onChange={(e) => setNewQuestion(e.target.value)}
                        disabled={createMutation.isPending}
                    />
                    <div className="flex justify-end gap-2">
                        <button
                            onClick={() => {
                                setShowCreateForm(false);
                                setNewQuestion('');
                            }}
                            className="min-h-10 px-4 py-2 rounded-xl hover:bg-muted transition-colors"
                        >
                            {tc('cancel')}
                        </button>
                        <button
                            onClick={handleCreate}
                            disabled={!newQuestion.trim() || createMutation.isPending}
                            className="min-h-10 px-4 py-2 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-50 transition-colors"
                        >
                            {t('submit_question')}
                        </button>
                    </div>
                </div>
            )}

            <div className="space-y-2">
                {!clarifications || clarifications.length === 0 ? (
                    <div className="text-center py-8 text-muted-foreground">
                        <MessageSquare className="mx-auto mb-2 opacity-50" size={48} />
                        <p>{t('no_clarifications')}</p>
                    </div>
                ) : (
                    clarifications.map((clarification) => (
                        <div
                            key={clarification.id}
                            className="bg-card border rounded-xl overflow-hidden"
                        >
                            <Row
                                onClick={isAdmin ? () => setExpandedId(expandedId === clarification.id ? null : clarification.id) : undefined}
                                open={expandedId === clarification.id}
                            >
                                <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 text-left">
                                    <Badge variant={clarification.is_answered ? 'success' : 'warning'}>
                                        {clarification.is_answered ? t('answered') : t('pending')}
                                    </Badge>
                                    <span className="text-muted-foreground text-sm">
                                        {dayjs(clarification.create_time).format('L HH:mm')}
                                    </span>
                                    {clarification.author && (
                                        <span className="text-muted-foreground text-sm">
                                            {t('authored_by', { username: clarification.author })}
                                        </span>
                                    )}
                                    {!isAdmin && clarification.is_answered && !clarification.is_public && (
                                        <span className="text-muted-foreground text-sm">{t('privateAnswer')}</span>
                                    )}
                                    {isAdmin && expandedId !== clarification.id && (
                                        <span className="w-full truncate text-sm">{clarification.question}</span>
                                    )}
                                </div>
                            </Row>

                            {(!isAdmin || expandedId === clarification.id) && (
                                <div className="px-4 pb-4 border-t">
                                    <div className="mt-4 space-y-4">
                                        <div>
                                            <div className="text-xs text-muted-foreground mb-1">{t('clarification_question')}:</div>
                                            <p className="whitespace-pre-wrap break-words text-sm">{clarification.question}</p>
                                        </div>
                                        {clarification.answer && (
                                            <div>
                                                <div className="text-xs text-muted-foreground mb-1">{t('clarification_answer')}:</div>
                                                <p className="whitespace-pre-wrap break-words text-sm font-medium bg-success/10 p-3 rounded-lg">
                                                    {clarification.answer}
                                                </p>
                                            </div>
                                        )}
                                        {isAdmin && !clarification.is_answered && (
                                            <div className="mt-4 p-4 bg-muted rounded-xl space-y-3">
                                                <h4 className="font-bold text-sm flex items-center gap-2">
                                                    <Send size={16} />
                                                    {t('answer_clarification')}
                                                </h4>
                                                <textarea
                                                    className="w-full p-3 rounded-xl bg-background border min-h-[80px] focus:ring-2 focus:ring-primary/20 outline-none resize-none max-sm:text-base"
                                                    placeholder={t('clarification_answer_placeholder')}
                                                    value={draftFor(clarification.id).text}
                                                    onChange={(e) => updateDraft(clarification.id, { text: e.target.value })}
                                                    disabled={answerMutation.isPending}
                                                    aria-label={t('answer_clarification')}
                                                />
                                                <div className="flex items-center gap-2">
                                                    <label className="flex items-center gap-2 text-sm">
                                                        <input
                                                            type="checkbox"
                                                            checked={draftFor(clarification.id).isPublic}
                                                            onChange={(e) => updateDraft(clarification.id, { isPublic: e.target.checked })}
                                                            className="rounded"
                                                            aria-label={t('make_public')}
                                                        />
                                                        {t('make_public')}
                                                    </label>
                                                </div>
                                                <div className="flex justify-end">
                                                    <button
                                                        onClick={() => handleAnswer(clarification.id)}
                                                        disabled={!draftFor(clarification.id).text.trim() || answerMutation.isPending}
                                                        className="min-h-10 px-4 py-2 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-50 transition-colors flex items-center gap-2"
                                                    >
                                                        {answerMutation.isPending && <Loader2 size={16} className="animate-spin" />}
                                                        {t('submit_answer')}
                                                    </button>
                                                </div>
                                            </div>
                                        )}
                                    </div>
                                </div>
                            )}
                        </div>
                    ))
                )}
            </div>
        </div>
    );
}

export default ContestClarificationList;
