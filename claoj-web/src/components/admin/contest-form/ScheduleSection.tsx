'use client';

import { UseFormRegister } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import type { ContestProblemInput } from '@/types';
import { Clock, Calendar } from 'lucide-react';

interface ScheduleInfo {
    start_time: string;
    end_time: string;
    time_limit?: number;
}

interface ScheduleErrors {
    start_time?: { message?: string };
    end_time?: { message?: string };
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

interface ScheduleSectionProps {
    formData: ScheduleInfo;
    errors: ScheduleErrors;
    register: UseFormRegister<ContestFormData>;
}

export function ScheduleSection({ formData, errors, register }: ScheduleSectionProps) {
    const t = useTranslations('Admin');
    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold flex items-center gap-2">
                <Clock size={20} className="text-primary" />
                {t('contestForm.scheduleTitle')}
            </h3>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <label htmlFor="contest-start-time" className="text-sm font-medium text-muted-foreground block mb-2">
                        <Calendar size={14} className="inline mr-1" />
                        {t('contestForm.startTimeLabel')}
                    </label>
                    <input
                        id="contest-start-time"
                        type="datetime-local"
                        className={cn(
                            "w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base",
                            errors.start_time && "border-destructive"
                        )}
                        {...register('start_time', { required: t('contestForm.startTimeRequired') })}
                    />
                    {errors.start_time && (
                        <p className="text-destructive text-xs mt-1">{errors.start_time.message}</p>
                    )}
                </div>

                <div>
                    <label htmlFor="contest-end-time" className="text-sm font-medium text-muted-foreground block mb-2">
                        <Calendar size={14} className="inline mr-1" />
                        {t('contestForm.endTimeLabel')}
                    </label>
                    <input
                        id="contest-end-time"
                        type="datetime-local"
                        className={cn(
                            "w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base",
                            errors.end_time && "border-destructive"
                        )}
                        {...register('end_time', { required: t('contestForm.endTimeRequired') })}
                    />
                    {errors.end_time && (
                        <p className="text-destructive text-xs mt-1">{errors.end_time.message}</p>
                    )}
                </div>
            </div>

            <div>
                <label htmlFor="contest-time-limit" className="text-sm font-medium text-muted-foreground block mb-2">
                    {t('contestForm.timeLimitLabel')}
                </label>
                <input
                    id="contest-time-limit"
                    type="number"
                    min="1"
                    step="1"
                    inputMode="numeric"
                    className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                    placeholder={t('contestForm.timeLimitPlaceholder')}
                    {...register('time_limit', { setValueAs: (v: string) => (v === '' || v == null ? undefined : Number(v)) })}
                />
            </div>
        </div>
    );
}
