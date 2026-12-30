'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { Comment, PaginatedList } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { useEffect, useRef, useState } from 'react';
import { useCommentHash } from '@/hooks/useCommentHash';
import { MessageSquare, BookOpen, FileText, Send, Loader2 } from 'lucide-react';
import { cn } from '@/lib/utils';
import { useAuth } from '@/components/providers/AuthProvider';
import { useCommentMutations } from '@/hooks/useCommentMutations';
import { buildCommentTree, CommentNode } from '@/utils/commentTree';
import CommentNodeComponent from '@/components/comments/CommentNode';
import { CommentDialogs } from '@/components/comments/CommentDialogs';
import { MarkdownEditor } from '@/components/common/MarkdownEditor';

interface CommentsProps {
    page: string;
    problemName?: string;
    contextType?: 'problem' | 'editorial';
    /** Why nobody may write here now; the comments stay readable. */
    closed?: string;
}

export default function Comments({ page, problemName, contextType, closed }: CommentsProps) {
    const t = useTranslations('Comments');
    const { user } = useAuth();
    const isAdmin = user?.is_admin || false;
    const [commentBody, setCommentBody] = useState('');
    const [replyTo, setReplyTo] = useState<number | null>(null);
    const [editingComment, setEditingComment] = useState<Comment | null>(null);
    const [revisionHistory, setRevisionHistory] = useState<Comment | null>(null);
    const [deletingComment, setDeletingComment] = useState<number | null>(null);

    const getTypeFromPage = (): 'problem' | 'editorial' | 'blog' => {
        if (contextType) return contextType;
        // Page keys use v1's format (the comment table is shared): p:, s:, c:, b:; lessons are l:.
        if (page.startsWith('s:')) return 'editorial';
        if (page.startsWith('p:')) return 'problem';
        if (page.startsWith('b:') || page.startsWith('l:') || page.startsWith('c:')) return 'blog';
        return 'problem';
    };

    const commentType = getTypeFromPage();
    const contextTranslations = useTranslations(
        commentType === 'editorial' ? 'editorialComments' : commentType === 'problem' ? 'problemComments' : 'Comments'
    );

    const { data: comments, isLoading } = useQuery({
        queryKey: ['comments', page],
        queryFn: async () => {
            const res = await api.get<PaginatedList<Comment>>(`/comments?page=${encodeURIComponent(page)}`);
            return res.data.data;
        }
    });

    const {
        postComment,
        voteComment,
        editComment,
        deleteComment,
        hideComment
    } = useCommentMutations(page);

    const handlePost = (body: string) => {
        if (!body.trim()) return;
        postComment.mutate({ body, parent_id: replyTo }, {
            onSuccess: () => {
                if (replyTo === null) setCommentBody('');
                setReplyTo(null);
            },
        });
    };

    const renderContextHeader = () => {
        if (commentType !== 'problem' && commentType !== 'editorial') return null;

        return (
            <div className={cn(
                "p-4 rounded-md border flex items-start gap-3",
                commentType === 'editorial'
                    ? "bg-success/10 border-success/30"
                    : "bg-primary/10 border-primary/30"
            )}>
                <div className={cn(
                    "p-2 rounded-lg",
                    commentType === 'editorial'
                        ? "bg-success/20 text-success"
                        : "bg-primary/20 text-primary"
                )}>
                    {commentType === 'editorial' ? <BookOpen size={18} /> : <FileText size={18} />}
                </div>
                <div className="flex-1">
                    <div className="text-sm font-medium text-foreground">
                        {contextTranslations('commentingOn')}
                    </div>
                    {problemName && (
                        <div className="text-xs text-muted-foreground mt-0.5">
                            {contextTranslations('problemName', { problemName })}
                        </div>
                    )}
                </div>
            </div>
        );
    };

    // A notification leads to one comment. The wait lets the page show the tab with the comments first.
    const target = useCommentHash();
    const shownFor = useRef(0);
    useEffect(() => {
        if (!target.id || !comments || shownFor.current === target.time) return;
        const timer = setTimeout(() => {
            const element = document.getElementById(target.id!);
            if (!element) return;
            shownFor.current = target.time;
            element.scrollIntoView({ block: 'center' });
            element.focus({ preventScroll: true });
        }, 50);
        return () => clearTimeout(timer);
    }, [target, comments]);

    if (isLoading) return (
        <div className="space-y-6">
            <Skeleton className="h-10 w-48 rounded-full" />
            <Skeleton className="h-40 w-full rounded-md" />
            <div className="space-y-4 pt-8">
                {[1, 2].map(i => <Skeleton key={i} className="h-24 w-full rounded-md" />)}
            </div>
        </div>
    );

    const tree = buildCommentTree(comments || []);

    return (
        <div className="space-y-6 md:space-y-10">
            <div className="flex items-center justify-between gap-4 border-b pb-4 md:pb-6">
                <div className="space-y-1">
                    <h3 className="text-xl md:text-2xl font-semibold tracking-tight md:tracking-tighter flex items-center gap-2.5 md:gap-3">
                        <MessageSquare className="text-primary size-6 md:size-7" />
                        {t('title')}
                    </h3>
                    {/* Empty thread: say so up top, next to the composer, rather
                        than as faint text below it that nobody scrolls to. */}
                    {tree.length === 0 && !closed && (
                        <p className="text-sm text-muted-foreground">{contextTranslations('noComments')}</p>
                    )}
                </div>
                {tree.length > 0 && (
                    <span className="text-xs font-medium text-muted-foreground bg-muted/50 border px-4 py-1.5 rounded">
                        {t('count', { count: comments?.length || 0 })}
                    </span>
                )}
            </div>

            {closed ? (
                <p className="rounded-md border border-dashed bg-muted/30 p-6 text-sm text-muted-foreground">{closed}</p>
            ) : user ? (
                <div className="space-y-4">
                    {renderContextHeader()}
                    <div className="p-8 rounded-md bg-card border border-dashed hover:border-primary/50 transition-colors space-y-4">
                        <MarkdownEditor
                            value={commentBody}
                            onChange={setCommentBody}
                            placeholder={contextTranslations('placeholder')}
                            onSubmit={() => !postComment.isPending && handlePost(commentBody)}
                        />
                        <div className="flex justify-end">
                            <button
                                onClick={() => handlePost(commentBody)}
                                disabled={postComment.isPending || !commentBody.trim()}
                                className="flex items-center gap-2 h-12 px-8 rounded-xl bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-all disabled:opacity-50"
                            >
                                {postComment.isPending ? <Loader2 className="animate-spin" size={18} /> : <Send size={18} />}
                                {t('post')}
                            </button>
                        </div>
                    </div>
                </div>
            ) : (
                <div className="p-10 text-center rounded-md bg-muted/30 border border-dashed">
                    <p className="text-sm font-medium text-muted-foreground">{t('signInToComment')}</p>
                </div>
            )}

            {tree.length > 0 && (
                <div className="space-y-10 pt-4">
                    {tree.map(node => (
                        <CommentNodeComponent
                            key={node.id}
                            node={node}
                            user={user}
                            isAdmin={isAdmin}
                            t={t}
                            closed={!!closed}
                            onReply={setReplyTo}
                            replyTo={replyTo}
                            onPost={handlePost}
                            isPosting={postComment.isPending}
                            onEdit={setEditingComment}
                            onDelete={setDeletingComment}
                            onShowRevisions={setRevisionHistory}
                            onHide={(params) => hideComment.mutate(params)}
                            onVote={(params) => voteComment.mutate(params)}
                        />
                    ))}
                </div>
            )}

            <CommentDialogs
                editingComment={editingComment}
                deletingComment={deletingComment}
                revisionHistory={revisionHistory}
                onEditCancel={() => setEditingComment(null)}
                onEditSubmit={(id, body, reason) => editComment.mutate({ id, body, reason }, { onSuccess: () => setEditingComment(null) })}
                onDeleteCancel={() => setDeletingComment(null)}
                onDeleteConfirm={(id) => deleteComment.mutate(id)}
                onRevisionClose={() => setRevisionHistory(null)}
                isEditing={editComment.isPending}
                t={t}
            />
        </div>
    );
}
