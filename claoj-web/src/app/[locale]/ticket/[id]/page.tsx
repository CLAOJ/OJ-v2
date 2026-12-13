'use client';

import { useEffect, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { TicketDetail, TicketMessage } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { Badge } from '@/components/ui/Badge';
import { Link, useRouter } from '@/navigation';
import { useParams } from 'next/navigation';
import {
    Ticket as TicketIcon,
    ArrowLeft,
    AlertCircle,
    CheckCircle2,
    XCircle,
    MessageSquare,
    Clock,
    User,
    Send,
    Loader2
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { ticketStatus } from '@/lib/ticketStatus';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import { useAuth } from '@/components/providers/AuthProvider';
import { motion } from 'framer-motion';

dayjs.extend(relativeTime);

export default function TicketDetailPage() {
    const t = useTranslations('Ticket');
    const router = useRouter();
    const params = useParams();
    const id = params?.id as string;
    const { user, loading } = useAuth();
    const queryClient = useQueryClient();
    const [replyContent, setReplyContent] = useState('');

    const isAuthenticated = !!user;

    const { data: ticket, isLoading } = useQuery({
        queryKey: ['ticket', id],
        queryFn: async () => {
            const res = await api.get<TicketDetail>(`/ticket/${id}`);
            return res.data;
        }
    });

    const replyMutation = useMutation({
        mutationFn: async (body: string) => {
            const res = await api.post(`/ticket/${id}/message`, { body });
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['ticket', id] });
            setReplyContent('');
        }
    });

    // Wait for the session check; redirecting before `user` arrives bounced
    // signed-in users to /login (same fix as TicketListContent).
    useEffect(() => {
        if (!loading && !user) router.push('/login');
    }, [loading, user, router]);

    if (!isAuthenticated) {
        return null;
    }

    if (isLoading) {
        return (
            <div className="max-w-4xl mx-auto space-y-8 mt-4 pb-20">
                <Skeleton className="h-12 w-48 rounded-xl" />
                <Skeleton className="h-64 rounded-md" />
                <Skeleton className="h-96 rounded-md" />
            </div>
        );
    }

    if (!ticket) {
        return (
            <div className="max-w-2xl mx-auto text-center py-20">
                <TicketIcon size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                <h2 className="text-2xl font-semibold mb-2">{t('notFound')}</h2>
                <p className="text-muted-foreground mb-6">{t('notFoundDesc')}</p>
                <Link
                    href="/tickets"
                    className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors"
                >
                    <ArrowLeft size={18} />
                    {t('backToTickets')}
                </Link>
            </div>
        );
    }

    const isTicketOwner = ticket.creator === user?.username;
    const status = ticketStatus(ticket);
    const isStaff = user?.is_staff || user?.is_admin;

    const handleReply = () => {
        if (!replyContent.trim()) return;
        replyMutation.mutate(replyContent);
    };

    const MessageBubble = ({ message, isOP }: { message: TicketMessage; isOP: boolean }) => (
        <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            className={cn(
                "flex gap-4",
                isOP ? "flex-row" : "flex-row-reverse"
            )}
        >
            <div className={cn(
                "w-12 h-12 rounded-md flex items-center justify-center flex-shrink-0 font-semibold text-lg overflow-hidden",
                isOP ? "bg-primary/10 text-primary" : "bg-muted text-muted-foreground"
            )}>
                {message.avatar_url
                    ? <img src={message.avatar_url} alt="" className="w-full h-full object-cover" />
                    : message.username[0]?.toUpperCase()}
            </div>
            <div className={cn(
                "flex-1 min-w-0 bg-card border rounded-md p-4 sm:p-6",
                isOP ? "" : "bg-muted/30"
            )}>
                <div className="flex items-center gap-3 mb-3 flex-wrap">
                    <span className="font-medium">{message.username}</span>
                    {isOP && (
                        <Badge className="text-xs font-medium bg-primary/10 text-primary border-primary/20">
                            <User size={12} className="inline mr-1" /> {t('ticketOwnerBadge')}
                        </Badge>
                    )}
                    <span className="text-xs text-muted-foreground font-mono ml-auto">
                        {dayjs(message.time).format('ll HH:mm')}
                    </span>
                </div>
                <div className="prose prose-sm dark:prose-invert max-w-none text-muted-foreground">
                    <p className="whitespace-pre-wrap leading-relaxed [overflow-wrap:anywhere]">{message.body}</p>
                </div>
            </div>
        </motion.div>
    );

    return (
        <div className="max-w-4xl mx-auto space-y-8 mt-4 pb-20">
            {/* Back Button */}
            <Link
                href="/tickets"
                className="inline-flex items-center gap-2 text-sm font-medium text-muted-foreground hover:text-primary transition-colors"
            >
                <ArrowLeft size={16} />
                {t('backToTickets')}
            </Link>

            {/* Header */}
            <div className="bg-card border rounded-md p-4 sm:p-8 shadow-sm">
                <div className="flex items-start justify-between gap-4 mb-6">
                    <div className="flex items-center gap-4 flex-1">
                        {status === 'open' ? (
                            <AlertCircle size={32} className="text-warning flex-shrink-0" />
                        ) : status === 'resolved' ? (
                            <CheckCircle2 size={32} className="text-success flex-shrink-0" />
                        ) : (
                            <XCircle size={32} className="text-muted-foreground flex-shrink-0" />
                        )}
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight mb-2">{ticket.title}</h1>
                            <div className="flex flex-wrap items-center gap-4">
                                <div className="flex items-center gap-2 text-muted-foreground">
                                    <User size={14} />
                                    <span className="text-xs font-medium ">
                                        {ticket.creator}
                                    </span>
                                </div>
                                <div className="flex items-center gap-2 text-muted-foreground">
                                    <Clock size={14} />
                                    <span className="text-xs font-medium ">
                                        {t('createdLabel', { time: dayjs(ticket.created).fromNow() })}
                                    </span>
                                </div>
                                <div className="flex items-center gap-2 text-muted-foreground">
                                    <MessageSquare size={14} />
                                    <span className="text-xs font-medium ">
                                        {t('messagesCount', { count: ticket.messages.length })}
                                    </span>
                                </div>
                            </div>
                        </div>
                    </div>
                    <div className="flex-shrink-0">
                        {status === 'resolved' ? (
                            <Badge className="text-xs font-medium px-4 py-2 bg-success/10 text-success border-success/20">
                                <CheckCircle2 size={12} className="inline mr-1" /> {t('resolved')}
                            </Badge>
                        ) : status === 'open' ? (
                            <Badge className="text-xs font-medium px-4 py-2 bg-warning/10 text-amber-500 border-warning/20">
                                {t('open')}
                            </Badge>
                        ) : (
                            <Badge variant="secondary" className="text-xs font-medium px-4 py-2">
                                {t('closed')}
                            </Badge>
                        )}
                    </div>
                </div>

                {ticket.linked_item && (
                    <Link
                        href={ticket.linked_item.type === 'problem' ? `/problem/${ticket.linked_item.code}` : `/contest/${ticket.linked_item.key}`}
                        className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-muted/50 text-muted-foreground text-sm font-medium hover:bg-primary/10 hover:text-primary transition-colors"
                    >
                        <AlertCircle size={16} />
                        {ticket.linked_item.name}
                    </Link>
                )}
            </div>

            {/* Messages */}
            <div className="space-y-6">
                {ticket.messages && ticket.messages.length > 0 ? (
                    ticket.messages.map((message, index) => (
                        <MessageBubble
                            key={message.id}
                            message={message}
                            isOP={message.username === ticket.creator}
                        />
                    ))
                ) : (
                    <div className="text-center py-12 text-muted-foreground border-2 border-dashed rounded-md">
                        <MessageSquare size={48} className="mx-auto mb-4 opacity-10" />
                        <p className="font-medium">{t('noMessagesYet')}</p>
                    </div>
                )}
            </div>

            {/* Reply Form */}
            {ticket.is_open && (
                <div className="bg-card border rounded-md p-4 sm:p-8 shadow-sm">
                    <h3 className="text-xl font-semibold mb-4 flex items-center gap-2">
                        <MessageSquare size={20} className="text-primary" />
                        {t('replyToTicket')}
                    </h3>
                    <div className="space-y-4">
                        <textarea
                            value={replyContent}
                            onChange={(e) => setReplyContent(e.target.value)}
                            placeholder={t('replyPlaceholder')}
                            rows={6}
                            className="w-full bg-muted/30 border border-muted-foreground/10 rounded-md px-4 py-3 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none resize-none"
                        />
                        <div className="flex justify-end">
                            <button
                                onClick={handleReply}
                                disabled={replyMutation.isPending || !replyContent.trim()}
                                className="px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-all flex items-center gap-2 disabled:opacity-50 "
                            >
                                {replyMutation.isPending ? (
                                    <Loader2 size={18} className="animate-spin" />
                                ) : (
                                    <Send size={18} />
                                )}
                                {t('sendReply')}
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {!ticket.is_open && (
                <div className="text-center py-8 text-muted-foreground border-2 border-dashed rounded-md">
                    <CheckCircle2 size={32} className="mx-auto mb-2 opacity-20" />
                    <p className="font-medium">{t('closedMessage')}</p>
                    <p className="text-sm">{t('noMoreReplies')}</p>
                </div>
            )}
        </div>
    );
}
