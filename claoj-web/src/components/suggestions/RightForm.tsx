'use client';

import { useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { Send } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Textarea } from '@/components/ui/Textarea';
import { suggestionApi, suggestionError, type SuggestionDetail, type SuggestionError } from '@/lib/suggestions';
import { ErrorNote, Field, FormContext, useFocusError } from './form';

const MIN_REASON = 30;

/** Asks for the right of an organization to create problems, or changes the request. */
export function RightForm({ organizationId, sent, onSent }: { organizationId: number; sent?: SuggestionDetail; onSent: (id: number) => void }) {
    const t = useTranslations('Suggest');
    const [reason, setReason] = useState(sent?.content.right?.reason ?? '');
    const [error, setError] = useState<SuggestionError | null>(null);
    const [sending, setSending] = useState(false);
    const sendingRef = useRef(false);
    const form = useFocusError(error);
    const missing = MIN_REASON - [...reason.trim()].length;

    const send = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sendingRef.current) return;
        sendingRef.current = true;
        setSending(true);
        setError(null);
        const content = { right: { organization_id: organizationId, reason } };
        try {
            if (sent) await suggestionApi.update(sent.suggestion.id, sent.version, content, []);
            onSent(sent ? sent.suggestion.id : (await suggestionApi.create('org_problems', content, [])).data.id);
        } catch (err) {
            setError(suggestionError(err));
        } finally {
            sendingRef.current = false;
            setSending(false);
        }
    };

    return (
        <FormContext.Provider value={{ id: 'suggest-right', error, files: {}, addFile: () => {}, busy: () => {} }}>
            <form ref={form} onSubmit={send} noValidate aria-label={t('title.org_problems')} className="space-y-4">
                <Field path="reason" label={t('fields.reason')} hint={missing > 0 ? t('charactersLeft', { count: missing }) : t('longEnough')}>
                    {input => <Textarea {...input} rows={4} value={reason} placeholder={t('hints.reason')} onChange={e => { setReason(e.target.value); setError(null); }} />}
                </Field>
                {error && !error.field && <ErrorNote error={error} />}
                <Button type="submit" loading={sending} disabled={sending}>
                    {!sending && <Send size={16} aria-hidden />}
                    {t(sending ? 'sending' : sent ? (sent.suggestion.state === 'changes' ? 'sendAgain' : 'saveChanges') : 'sendRequest')}
                </Button>
            </form>
        </FormContext.Provider>
    );
}
