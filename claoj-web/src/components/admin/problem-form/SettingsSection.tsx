'use client';

import { UseFormRegister } from 'react-hook-form';
import { useTranslations } from 'next-intl';

interface ProblemFormData {
    code: string;
    name: string;
    description: string;
    points: number;
    partial: boolean;
    is_public: boolean;
    time_limit: number;
    memory_limit: number;
    group_id?: number;
    type_ids?: number[];
    author_ids?: number[];
    allowed_lang_ids?: number[];
    is_manually_managed?: boolean;
    pdf_url?: string;
}

interface Settings {
    is_public: boolean;
    partial: boolean;
    is_manually_managed: boolean;
    pdf_url?: string;
}

interface SettingsSectionProps {
    organizationOnly?: boolean;
    settings: Settings;
    register: UseFormRegister<ProblemFormData>;
}

export function SettingsSection({ organizationOnly, settings, register }: SettingsSectionProps) {
    const t = useTranslations('Admin');

    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold">{t('problemForm.settingsTitle')}</h3>

            <div className="flex flex-wrap items-center gap-4">
                <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('is_public')}
                        checked={settings.is_public}
                    />
                    <span className="text-sm font-medium">{t('problemForm.isPublicLabel')}</span>
                </label>

                <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('partial')}
                        checked={settings.partial}
                    />
                    <span className="text-sm font-medium">{t('problemForm.partialLabel')}</span>
                </label>

                {!organizationOnly && <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('is_manually_managed')}
                        checked={settings.is_manually_managed}
                    />
                    <span className="text-sm font-medium">{t('problemForm.manuallyManagedLabel')}</span>
                </label>}
            </div>

            {!organizationOnly && <div>
                <label htmlFor="pdf-url" className="text-sm font-medium text-muted-foreground block mb-2">
                    {t('problemForm.pdfUrlLabel')}
                </label>
                <input
                    id="pdf-url"
                    type="text"
                    inputMode="url"
                    className="w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                    placeholder="https://example.com/problem.pdf"
                    {...register('pdf_url')}
                    value={settings.pdf_url || ''}
                />
            </div>}
        </div>
    );
}
