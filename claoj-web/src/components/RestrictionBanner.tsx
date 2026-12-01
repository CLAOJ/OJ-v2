'use client';

import { useState } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { useRouter } from '@/navigation';
import { toast } from 'sonner';
import { AlertTriangle } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { appeal, restrictionMessage, type Restriction } from '@/lib/restriction';
import { Button } from '@/components/ui/Button';
import { Textarea } from '@/components/ui/Textarea';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';

/**
 * Site-wide strip listing the caller's active restrictions (GET /user/me), one
 * line each, with an Appeal button that opens a pre-linked ticket.
 */
export function RestrictionBanner() {
    const { user } = useAuth();
    const t = useTranslations('Restriction');
    const locale = useLocale();
    const router = useRouter();
    const [appealing, setAppealing] = useState<Restriction | null>(null);
    const [body, setBody] = useState('');
    const [sending, setSending] = useState(false);

    const rows = user?.restrictions ?? [];
    if (rows.length === 0) return null;

    const submit = async () => {
        if (!appealing) return;
        setSending(true);
        try {
            const ticketId = await appeal(appealing.id, body);
            toast.success(t('appealSent'));
            setAppealing(null);
            setBody('');
            router.push(`/tickets/${ticketId}`);
        } catch {
            toast.error(t('appealError'));
        } finally {
            setSending(false);
        }
    };

    return (
        <div role="status" className="border-b border-destructive/30 bg-destructive/10 text-sm print:hidden">
            <div className="container mx-auto space-y-1 px-4 py-2">
                {rows.map((r) => (
                    <div key={r.id} className="flex flex-wrap items-center gap-x-3 gap-y-1">
                        <AlertTriangle size={16} className="shrink-0 text-destructive" aria-hidden="true" />
                        <span>{restrictionMessage(r, t, locale)}</span>
                        <button
                            type="button"
                            onClick={() => setAppealing(r)}
                            className="ml-auto font-medium underline underline-offset-2 hover:text-destructive"
                        >
                            {t('appeal')}
                        </button>
                    </div>
                ))}
            </div>
            <Dialog open={!!appealing} onOpenChange={(open) => { if (!open) setAppealing(null); }} className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>{t('appealTitle')}</DialogTitle>
                </DialogHeader>
                <DialogContent>
                    <label htmlFor="appeal-body" className="mb-1.5 block text-sm font-medium">
                        {t('appealBody')}
                    </label>
                    <Textarea
                        id="appeal-body"
                        rows={5}
                        value={body}
                        onChange={(e) => setBody(e.target.value)}
                    />
                </DialogContent>
                <DialogFooter>
                    <Button variant="outline" onClick={() => setAppealing(null)} disabled={sending}>
                        {t('cancel')}
                    </Button>
                    <Button onClick={submit} loading={sending} disabled={!body.trim()}>
                        {t('appealSend')}
                    </Button>
                </DialogFooter>
            </Dialog>
        </div>
    );
}