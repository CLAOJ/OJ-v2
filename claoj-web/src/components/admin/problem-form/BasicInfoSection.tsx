'use client';

import { UseFormRegister } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import { StatementEditor } from './StatementEditor';

interface BasicInfo {
    code: string;
    name: string;
    description: string;
    points: number;
    time_limit: number;
    memory_limit: number;
}

interface BasicInfoErrors {
    code?: { message?: string };
    name?: { message?: string };
    description?: { message?: string };
}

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

interface BasicInfoSectionProps {
    formData: BasicInfo;
    errors: BasicInfoErrors;
    register: UseFormRegister<ProblemFormData>;
    onDescriptionChange: (value: string) => void;
    isEditMode: boolean;
    codeFixed?: boolean;
    /** A PDF is a whole statement: the text may then stay empty. */
    hasPdf?: boolean;
    /** Full-markup problems are always edited as Markdown. */
    markdownOnly?: boolean;
}

export function BasicInfoSection({
    formData,
    errors,
    register,
    onDescriptionChange,
    isEditMode,
    codeFixed,
    hasPdf,
    markdownOnly
}: BasicInfoSectionProps) {
    const t = useTranslations('Admin.problemForm');

    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold">{t('basicInformation')}</h3>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <label htmlFor="problem-code" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('problemCodeLabel')}
                    </label>
                    <input
                        id="problem-code"
                        readOnly={codeFixed}
                        type="text"
                        className={cn(
                            "w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base",
                            codeFixed && "text-muted-foreground",
                            errors.code && "border-destructive"
                        )}
                        placeholder={t('problemCodePlaceholder')}
                        {...register('code', { required: t('problemCodeRequired') })}
                    />
                    {isEditMode && !codeFixed && (
                        <p className="text-muted-foreground text-xs mt-1">{t('codeChangeHint')}</p>
                    )}
                    {errors.code && (
                        <p className="text-destructive text-xs mt-1">{errors.code.message}</p>
                    )}
                </div>

                <div>
                    <label htmlFor="problem-name" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('problemNameLabel')}
                    </label>
                    <input
                        id="problem-name"
                        type="text"
                        className={cn(
                            "w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base",
                            errors.name && "border-destructive"
                        )}
                        placeholder={t('problemNamePlaceholder')}
                        {...register('name', { required: t('problemNameRequired') })}
                    />
                    {errors.name && (
                        <p className="text-destructive text-xs mt-1">{errors.name.message}</p>
                    )}
                </div>
            </div>

            <StatementEditor
                value={formData.description}
                onChange={onDescriptionChange}
                hasPdf={hasPdf}
                markdownOnly={markdownOnly}
                error={errors.description?.message}
            />

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <label htmlFor="problem-points" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('pointsLabel')}
                    </label>
                    <input
                        id="problem-points"
                        type="number"
                        step="0.01"
                        className="w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        {...register('points', { required: true, min: 0, valueAsNumber: true })}
                    />
                </div>

                <div>
                    <label htmlFor="problem-time-limit" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('timeLimitLabel')}
                    </label>
                    <input
                        id="problem-time-limit"
                        type="number"
                        step="0.1"
                        min="0.1"
                        className="w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        {...register('time_limit', { required: true, min: 0.1, valueAsNumber: true })}
                    />
                </div>
            </div>

            <div>
                <label htmlFor="problem-memory-limit" className="text-sm font-medium text-muted-foreground block mb-2">
                    {t('memoryLimitLabel')}
                </label>
                <input
                    id="problem-memory-limit"
                    type="number"
                    min="1"
                    className="w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                    {...register('memory_limit', { required: true, min: 1, valueAsNumber: true })}
                />
            </div>
        </div>
    );
}
