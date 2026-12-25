'use client';

import { UseFormRegister, RegisterOptions } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import type { ContestProblemInput } from '@/types';
import { Trophy } from 'lucide-react';

interface BasicInfo {
    key: string;
    name: string;
    description: string;
    summary?: string;
}

interface BasicInfoErrors {
    key?: { message?: string };
    name?: { message?: string };
    description?: { message?: string };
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

interface BasicInfoSectionProps {
    formData: BasicInfo;
    errors: BasicInfoErrors;
    register: UseFormRegister<ContestFormData>;
    onDescriptionChange: (value: string) => void;
    isEditMode: boolean;
}

export function BasicInfoSection({
    formData,
    errors,
    register,
    onDescriptionChange,
    isEditMode
}: BasicInfoSectionProps) {
    const t = useTranslations('Admin');
    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold flex items-center gap-2">
                <Trophy size={20} className="text-primary" />
                {t('contestForm.basicInfoTitle')}
            </h3>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <label htmlFor="contest-key" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('contestForm.keyLabel')}
                    </label>
                    <input
                        id="contest-key"
                        type="text"
                        className={cn(
                            "w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none font-mono max-sm:text-base",
                            errors.key && "border-destructive"
                        )}
                        placeholder={t('contestForm.keyPlaceholder')}
                        {...register('key', { required: t('contestForm.keyRequired') })}
                    />
                    {isEditMode && (
                        <p className="text-muted-foreground text-xs mt-1">{t('contestForm.keyChangeHint')}</p>
                    )}
                    {errors.key && (
                        <p className="text-destructive text-xs mt-1">{errors.key.message}</p>
                    )}
                </div>

                <div>
                    <label htmlFor="contest-name" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('contestForm.nameLabel')}
                    </label>
                    <input
                        id="contest-name"
                        type="text"
                        className={cn(
                            "w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base",
                            errors.name && "border-destructive"
                        )}
                        placeholder={t('contestForm.namePlaceholder')}
                        {...register('name', { required: t('contestForm.nameRequired') })}
                    />
                    {errors.name && (
                        <p className="text-destructive text-xs mt-1">{errors.name.message}</p>
                    )}
                </div>
            </div>

            <div>
                <label htmlFor="contest-description" className="text-sm font-medium text-muted-foreground block mb-2">
                    {t('contestForm.descriptionLabel')}
                </label>
                <textarea
                    id="contest-description"
                    className={cn(
                        "w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none min-h-[200px] font-mono text-base sm:text-sm",
                        errors.description && "border-destructive"
                    )}
                    placeholder={t('contestForm.descriptionPlaceholder')}
                    value={formData.description}
                    onChange={(e) => onDescriptionChange(e.target.value)}
                    required
                />
                {errors.description && (
                    <p className="text-destructive text-xs mt-1">{errors.description.message}</p>
                )}
            </div>

            <div>
                <label htmlFor="contest-summary" className="text-sm font-medium text-muted-foreground block mb-2">
                    {t('contestForm.summaryLabel')}
                </label>
                <textarea
                    id="contest-summary"
                    className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none min-h-[100px] text-base sm:text-sm"
                    placeholder={t('contestForm.summaryPlaceholder')}
                    {...register('summary')}
                />
            </div>
        </div>
    );
}
