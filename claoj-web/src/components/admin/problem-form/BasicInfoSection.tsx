'use client';

import { UseFormRegister } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import { validTimeLimit } from '@/lib/adminForms';
import { validCode } from '@/lib/problemCode';
import { FieldError, errorProps } from '../FormErrorList';
import type { ProblemFormData } from '../ProblemForm';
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

interface BasicInfoSectionProps {
    formData: BasicInfo;
    errors: BasicInfoErrors;
    register: UseFormRegister<ProblemFormData>;
    onDescriptionChange: (value: string) => void;
    onTimeLimitChange: (seconds: number) => void;
    /** The stored numbers: one from before today's limits is fine until it is changed. */
    saved?: Pick<BasicInfo, 'points' | 'time_limit' | 'memory_limit'> & { code?: string };
    onCodeTyped: (code: string) => void;
    onNameTyped: (name: string) => void;
    isEditMode: boolean;
    codeFixed?: boolean;
    /** The statement may be a PDF that is uploaded after creating the problem. */
    offerPdfLater?: boolean;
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
    onCodeTyped,
    onNameTyped,
    isEditMode,
    codeFixed,
    offerPdfLater,
    hasPdf,
    markdownOnly
}: BasicInfoSectionProps) {
    const t = useTranslations('Admin.problemForm');

    const inputClass = (invalid: boolean) => cn(
        'w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base',
        invalid && 'border-destructive'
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
                        autoCapitalize="none"
                        spellCheck={false}
                        {...errorProps('problem-code', errors.code?.message)}
                        {...register('code', {
                            required: t('problemCodeRequired'),
                            validate: code => code === saved?.code || validCode(code) || t('refusals.code_invalid'),
                            onChange: e => onCodeTyped(e.target.value),
                        })}
                    />
                    {!codeFixed && (
                        <p className="text-muted-foreground text-xs mt-1">{t(isEditMode ? 'codeChangeHint' : 'codeHint')}</p>
                    )}
                    <FieldError id="problem-code" message={errors.code?.message} />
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
                        {...errorProps('problem-name', errors.name?.message)}
                        {...register('name', {
                            validate: name => (!name.trim() && t('problemNameRequired')) || [...name].length <= 100 || t('refusals.name_long'),
                            onChange: e => onNameTyped(e.target.value),
                        })}
                    />
                    <FieldError id="problem-name" message={errors.name?.message} />
                </div>
            </div>

            {offerPdfLater && (
                <label className="flex min-h-10 items-center gap-2 cursor-pointer">
                    <input type="checkbox" className="rounded w-5 h-5" {...register('pdf_later', { deps: ['description'] })} />
                    <span className="text-sm font-medium">{t('pdfLaterLabel')}</span>
                </label>
            )}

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
                        {...errorProps('problem-points', errors.points?.message)}
                        {...register('points', {
                            valueAsNumber: true,
                            validate: v => v === saved?.points || v >= 0 || t('pointsInvalid'),
                        })}
                    />
                    <FieldError id="problem-points" message={errors.points?.message} />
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
                        {...errorProps('problem-time-limit', errors.time_limit?.message)}
                        {...register('time_limit', {
                            valueAsNumber: true,
                            validate: v => v === saved?.time_limit || validTimeLimit(v) || t('timeLimitInvalid'),
                        })}
                    />
                    <FieldError id="problem-time-limit" message={errors.time_limit?.message} />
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
                    {...errorProps('problem-memory-limit', errors.memory_limit?.message)}
                    {...register('memory_limit', {
                        valueAsNumber: true,
                        validate: v => v === saved?.memory_limit || v >= 1 || t('memoryLimitInvalid'),
                    })}
                />
                <FieldError id="problem-memory-limit" message={errors.memory_limit?.message} />
            </div>
        </div>
    );
}
