'use client';

import { useCallback } from 'react';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';

/**
 * Wraps a pop-up's close handler so unsaved edits are never dropped silently.
 *
 * Route every close path through it (Escape/backdrop and the header X arrive as
 * the Dialog's `onOpenChange(false)`, the footer Cancel is a direct call).
 * Closing after a successful save must keep calling the raw close instead:
 * there is nothing left to lose and a prompt would only get in the way.
 */
export function useGuardedClose(dirty: boolean, close: () => void): () => Promise<void> {
    const confirm = useConfirm();
    const t = useTranslations('Common');

    return useCallback(async () => {
        if (!dirty) {
            close();
            return;
        }
        const discard = await confirm(t('discardMessage'), {
            variant: 'warning',
            title: t('discardTitle'),
            confirmText: t('discardConfirm'),
        });
        if (discard) close();
    }, [dirty, close, confirm, t]);
}