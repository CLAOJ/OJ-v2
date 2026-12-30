'use client';

import { UseFormRegister, UseFormSetValue } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import type { ContestProblemInput } from '@/types';

interface FormatSettings {
    format_name?: string;
    access_code?: string;
    is_visible: boolean;
    hide_problem_tags: boolean;
    run_pretests_only: boolean;
}

interface ContestFormData {
    key: string;
    name: string;
    description: string;
    summary?: string;
    start_time: string;
    end_time: string;
    time_limit?: number;
    is_visible: boolean;
    is_rated: boolean;
    format_name?: string;
    format_config?: string;
    access_code?: string;
    hide_problem_tags: boolean;
    run_pretests_only: boolean;
    is_organization_private: boolean;
    author_ids?: number[];
    curator_ids?: number[];
    tester_ids?: number[];
    problems?: ContestProblemInput[];
    tag_ids?: number[];
}

interface FormatSectionProps {
    formData: FormatSettings;
    selectedFormat: string;
    register: UseFormRegister<ContestFormData>;
    setValue: UseFormSetValue<ContestFormData>;
    formatConfigError?: string;
    /** Pretests do not apply then; what is stored stays as it is. */
    delayedResults?: boolean;
}

// Mirrors claoj/contest_format/registry.go. An empty format_name is stored as
// "default" by the backend, so the select must show that, not ICPC.
const CONTEST_FORMATS = [
    { value: 'default', label: '' }, // translated: Contest.formatDefault
    { value: 'ioi16', label: 'IOI 2016' },
    { value: 'icpc', label: 'ICPC' },
    { value: 'ioi', label: 'IOI' },
    { value: 'atcoder', label: 'AtCoder' },
    { value: 'ecoo', label: 'ECOO' },
];

export function FormatSection({ formData, selectedFormat, register, setValue, formatConfigError, delayedResults = false }: FormatSectionProps) {
    const t = useTranslations('Admin');
    const tc = useTranslations('Contest');
    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold">{t('contestForm.formatSettingsTitle')}</h3>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <label htmlFor="contest-format" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('contestForm.formatLabel')}
                    </label>
                    <select
                        id="contest-format"
                        className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        value={selectedFormat || 'default'}
                        onChange={(e) => setValue('format_name', e.target.value)}
                    >
                        {selectedFormat && !CONTEST_FORMATS.some(f => f.value === selectedFormat) && (
                            <option value={selectedFormat}>{selectedFormat}</option>
                        )}
                        {CONTEST_FORMATS.map(f => (
                            <option key={f.value} value={f.value}>{f.label || tc('formatDefault')}</option>
                        ))}
                    </select>
                </div>

                <div>
                    <label htmlFor="contest-access-code" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('contestForm.accessCodeLabel')}
                    </label>
                    <input
                        id="contest-access-code"
                        type="text"
                        className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        placeholder={t('contestForm.accessCodePlaceholder')}
                        {...register('access_code')}
                    />
                </div>
            </div>

            <div>
                <label htmlFor="contest-format-config" className="text-sm font-medium text-muted-foreground block mb-2">
                    {t('contestForm.formatConfigLabel')}
                </label>
                <textarea
                    id="contest-format-config"
                    rows={5}
                    className="w-full px-3 py-2 rounded-xl bg-card border font-mono text-base sm:text-sm focus:ring-2 focus:ring-primary/20 outline-none"
                    placeholder={t('contestForm.formatConfigPlaceholder')}
                    {...register('format_config', {
                        // Empty is fine: the format keeps its defaults.
                        validate: (value) => {
                            if (!value || !value.trim()) return true;
                            try {
                                JSON.parse(value);
                                return true;
                            } catch {
                                return t('contestForm.formatConfigInvalid');
                            }
                        },
                    })}
                />
                <p className={cn('text-xs mt-1', formatConfigError ? 'text-destructive' : 'text-muted-foreground')}>
                    {formatConfigError || t('contestForm.formatConfigHint')}
                </p>
            </div>

            <div className="flex flex-wrap items-center gap-4">
                <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('is_visible')}
                    />
                    <span className="text-sm font-medium">{t('contestForm.visiblePublicLabel')}</span>
                </label>

                <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('hide_problem_tags')}
                    />
                    <span className="text-sm font-medium">{t('contestForm.hideProblemTagsLabel')}</span>
                </label>

                {!delayedResults && <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('run_pretests_only')}
                    />
                    <span className="text-sm font-medium">{t('contestForm.pretestsOnlyLabel')}</span>
                </label>}
            </div>
        </div>
    );
}
