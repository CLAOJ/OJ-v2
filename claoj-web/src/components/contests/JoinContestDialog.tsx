'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import type { JoinNotice } from '@/lib/contestJoin';
import { formatDuration } from '@/lib/date';

/** What entering a contest means, before the clock starts or pages close. */
export function JoinContestDialog({ name, notice, registering = false, onClose, onConfirm }: {
    name: string;
    notice: JoinNotice;
    /** Signing up only: the contest has not begun. */
    registering?: boolean;
    onClose: () => void;
    /** `strict` is the choice for a virtual run. */
    onConfirm: (strict: boolean) => void;
}) {
    const t = useTranslations('Contest');
    const [chosen, setChosen] = useState(false);
    const strict = notice.strict || (notice.choice && chosen);
    const duration = formatDuration(notice.duration);
    const verb = registering ? 'register' : notice.virtual ? 'virtualJoin' : 'joinContest';

    return (
        <Dialog open onOpenChange={open => { if (!open) onClose(); }}>
            <DialogHeader>
                <DialogTitle className="[overflow-wrap:anywhere]">{name}</DialogTitle>
                <DialogClose />
            </DialogHeader>
            <DialogContent>
                <form className="space-y-4" onSubmit={e => { e.preventDefault(); onConfirm(notice.choice && chosen); }}>
                    {notice.choice && (
                        <fieldset className="space-y-2">
                            <legend className="mb-2 text-sm font-medium">{t('notice.choice')}</legend>
                            {([false, true] as const).map(value => (
                                <label key={String(value)} className="flex min-h-11 cursor-pointer items-start gap-3 rounded-md border p-3 text-sm has-checked:border-primary has-checked:bg-primary/5">
                                    <input type="radio" name="strict" className="mt-0.5 h-4 w-4 accent-primary" checked={chosen === value} onChange={() => setChosen(value)} />
                                    <span>
                                        <span className="block font-medium">{t(value ? 'notice.strictChoice' : 'notice.freeChoice')}</span>
                                        <span className="text-muted-foreground">{t(value ? 'notice.strictChoiceHelp' : 'notice.freeChoiceHelp')}</span>
                                    </span>
                                </label>
                            ))}
                        </fieldset>
                    )}
                    <ul className="list-disc space-y-1.5 pl-5 text-sm">
                        {notice.virtual && <li>{t('notice.virtual', { duration })}</li>}
                        {strict && (
                            <>
                                <li>{t(registering ? 'notice.closedRegistering' : 'notice.closed', { duration })}</li>
                                <li>{t('notice.hidden')}</li>
                                <li>{t(notice.virtual ? 'notice.leaveVirtual' : 'notice.leave')}</li>
                                <li>{t('notice.logout')}</li>
                            </>
                        )}
                        {notice.delayed && (
                            <>
                                <li>{t(notice.virtual ? 'notice.delayedVirtual' : 'notice.delayed')}</li>
                                <li>{t(`notice.counted.${notice.counted}`)}</li>
                            </>
                        )}
                        {notice.virtual && !strict && <li>{t('notice.leaveVirtual')}</li>}
                    </ul>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={onClose}>{t('notice.cancel')}</Button>
                        <Button type="submit">{t(verb)}</Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
