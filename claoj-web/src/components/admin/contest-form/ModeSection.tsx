'use client';

import type { UseFormRegister } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import type { ContestFormData } from '../ContestForm';

/** How participants take part, and when they see results. */
export function ModeSection({ register, rated, delayed }: { register: UseFormRegister<ContestFormData>; rated: boolean; delayed: boolean }) {
    const t = useTranslations('Admin');
    const option = 'flex min-h-10 cursor-pointer items-start gap-3';
    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold">{t('contestForm.modeTitle')}</h3>
            <label className={option}>
                <input type="checkbox" className="mt-0.5 size-5 shrink-0 rounded" {...register('strict')} />
                <span>
                    <span className="block text-sm font-medium">{t('contestForm.strictLabel')}</span>
                    <span className="block text-sm text-muted-foreground">{t('contestForm.strictHint')}</span>
                    {rated && <span className="mt-1 block text-sm">{t('contestForm.strictRated')}</span>}
                </span>
            </label>
            <label className={option}>
                <input type="checkbox" className="mt-0.5 size-5 shrink-0 rounded" {...register('delayed_results')} />
                <span>
                    <span className="block text-sm font-medium">{t('contestForm.delayedLabel')}</span>
                    <span className="block text-sm text-muted-foreground">{t('contestForm.delayedHint')}</span>
                </span>
            </label>
            {delayed && (
                <fieldset className="ml-8 space-y-1">
                    <legend className="mb-1 text-sm font-medium">{t('contestForm.countedLabel')}</legend>
                    {(['last', 'best'] as const).map(value => (
                        <label key={value} className="flex min-h-10 cursor-pointer items-center gap-3 text-sm sm:min-h-8">
                            <input type="radio" value={value} className="size-4 accent-primary" {...register('counted')} />
                            {t(`contestForm.counted.${value}`)}
                        </label>
                    ))}
                    <p className="text-sm text-muted-foreground">{t('contestForm.countedHint')}</p>
                </fieldset>
            )}
        </div>
    );
}
