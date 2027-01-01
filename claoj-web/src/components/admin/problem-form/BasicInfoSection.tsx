'use client';

import { UseFormRegister } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import { validTimeLimit } from '@/lib/adminForms';
import { StatementEditor } from './StatementEditor';

const TIME_PRESETS = [0.25, 0.5, 1, 2];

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
    points?: { message?: string };
    time_limit?: { message?: string };
    memory_limit?: { message?: string };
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
    onTimeLimitChange: (seconds: number) => void;
    /** The stored numbers: one from before today's limits is fine until it is changed. */
    saved?: Pick<BasicInfo, 'points' | 'time_limit' | 'memory_limit'>;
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
    onTimeLimitChange,
    saved,
    isEditMode,
    codeFixed,
    hasPdf,
    markdownOnly
}: BasicInfoSectionProps) {
    const t = useTranslations('Admin.problemForm');

    const inputClass = (invalid: boolean) => cn(
        'w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base',
        invalid && 'border-destructive'
    );
    const number = (field: 'points' | 'time_limit' | 'memory_limit') => ({
        'aria-invalid': !!errors[field],
        'aria-describedby': errors[field] ? `problem-${field}-error` : undefined,
    });
    const message = (field: 'points' | 'time_limit' | 'memory_limit') => errors[field] && (
        <p id={`problem-${field}-error`} role="alert" className="text-destructive text-xs mt-1">{errors[field].message}</p>
    );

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
                        step="any"
                        className={inputClass(!!errors.points)}
                        {...number('points')}
                        {...register('points', {
                            valueAsNumber: true,
                            validate: v => v === saved?.points || v >= 0 || t('pointsInvalid'),
                        })}
                    />
                    {message('points')}
                </div>

                <div>
                    <label htmlFor="problem-time-limit" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('timeLimitLabel')}
                    </label>
                    <input
                        id="problem-time-limit"
                        type="number"
                        step="any"
                        className={inputClass(!!errors.time_limit)}
                        {...number('time_limit')}
                        {...register('time_limit', {
                            valueAsNumber: true,
                            validate: v => v === saved?.time_limit || validTimeLimit(v) || t('timeLimitInvalid'),
                        })}
                    />
                    {message('time_limit')}
                    <div role="group" aria-label={t('timeLimitPresets')} className="mt-2 flex flex-wrap gap-2">
                        {TIME_PRESETS.map(seconds => (
                            <button
                                key={seconds}
                                type="button"
                                aria-pressed={formData.time_limit === seconds}
                                onClick={() => onTimeLimitChange(seconds)}
                                className={cn(
                                    'min-h-8 max-sm:min-h-10 max-sm:min-w-12 rounded-md border px-2.5 text-xs font-medium tabular-nums transition-colors',
                                    formData.time_limit === seconds ? 'border-primary bg-primary/10 text-primary' : 'text-muted-foreground hover:bg-muted'
                                )}
                            >
                                {t('timeLimitPreset', { seconds })}
                            </button>
                        ))}
                    </div>
                </div>
            </div>

            <div>
                <label htmlFor="problem-memory-limit" className="text-sm font-medium text-muted-foreground block mb-2">
                    {t('memoryLimitLabel')}
                </label>
                <input
                    id="problem-memory-limit"
                    type="number"
                    step="any"
                    className={inputClass(!!errors.memory_limit)}
                    {...number('memory_limit')}
                    {...register('memory_limit', {
                        valueAsNumber: true,
                        validate: v => v === saved?.memory_limit || v >= 1 || t('memoryLimitInvalid'),
                    })}
                />
                {message('memory_limit')}
            </div>
        </div>
    );
}
