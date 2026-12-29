'use client';

import { useTranslations } from 'next-intl';
import { Download } from 'lucide-react';
import { More } from './form';

/** For who has never written a problem. */
export function Guide() {
    const t = useTranslations('Suggest.guide');
    return (
        <More title={t('title')} hint={t('hint')}>
            <ol className="list-decimal space-y-2 pl-5 text-sm">
                {(['statement', 'tests', 'solution', 'review'] as const).map(step => <li key={step}>{t(step)}</li>)}
            </ol>
            <div className="text-sm">
                <h3 className="font-medium">{t('looksTitle')}</h3>
                <ul className="mt-1 list-disc space-y-1 pl-5 text-muted-foreground">
                    {(['looksClear', 'looksOwn', 'looksTests'] as const).map(key => <li key={key}>{t(key)}</li>)}
                </ul>
            </div>
            <a href="/suggest/example-tests.zip" download
                className="inline-flex min-h-11 items-center gap-2 justify-self-start text-sm font-medium text-primary underline underline-offset-4 sm:min-h-0">
                <Download size={16} aria-hidden />{t('example')}
            </a>
        </More>
    );
}
