'use client';

import type { UseFormReturn } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import { validTimeLimit } from '@/lib/adminForms';
import { searchPublicUsers } from '@/lib/publicSearch';
import { TagSelect } from '@/components/ui/TagSelect';
import type { AdminLicense } from '@/types';
import { EntityPicker, type EntityOption } from '../EntityPicker';
import { FieldError, errorProps } from '../FormErrorList';
import type { ProblemFormData } from '../ProblemForm';
import { Fold, inputClass, labelClass } from './Fold';
import { LanguageTable } from './LanguageTable';
import { PointsGuide } from './PointsGuide';
import { Select } from '@/components/ui/Select';

const TIME_PRESETS = [0.25, 0.5, 1, 2];

interface Named { id: number; full_name: string }

/** How hard the problem is, and what it is judged with. */
export function SettingsFields({ form, saved, groups = [], types = [], languages = [], licenses = [], initialAuthors, draftOnly, ownLimits }: {
    form: UseFormReturn<ProblemFormData>;
    /** The stored values, memory in MB: one from before today's limits is fine until it is changed. */
    saved: ProblemFormData;
    groups?: Named[];
    types?: Named[];
    languages?: { id: number; name: string; key: string }[];
    licenses?: AdminLicense[];
    initialAuthors?: EntityOption[];
    draftOnly?: boolean;
    ownLimits: boolean;
}) {
    const t = useTranslations('Admin.problemForm');
    const tProblems = useTranslations('Problems');
    const tCommon = useTranslations('Common');
    const tSteps = useTranslations('Admin.problemSteps');
    const { register, watch, setValue, formState: { errors } } = form;
    const seconds = watch('time_limit');
    const source = watch('source');

    return (
        <>
            <div className="grid items-start gap-4 lg:grid-cols-2">
                <section className="bg-card rounded-md border p-4 sm:p-6 space-y-4">
                    <h3 className="text-lg font-semibold">{tProblems('classification')}</h3>
                    {!draftOnly && (
                        <div>
                            <label htmlFor="problem-group" className={labelClass}>{tProblems('problemGroup')}</label>
                            {/* Empty = the API puts the problem in the default group (Luyện tập). */}
                            <Select
                                id="problem-group"
                                busy={groups.length === 0 ? tCommon('loading') : undefined}
                                value={watch('group_id') || ''}
                                onChange={e => setValue('group_id', e.target.value ? Number(e.target.value) : undefined)}
                            >
                                <option value="">{tProblems('selectGroupPlaceholder')}</option>
                                {groups.map(g => <option key={g.id} value={g.id}>{g.full_name}</option>)}
                            </Select>
                        </div>
                    )}
                    <div>
                        <label htmlFor="problem-types" className={labelClass}>{tProblems('problemTypes')}</label>
                        <TagSelect
                            id="problem-types"
                            options={types.map(type => ({ id: type.id, label: type.full_name }))}
                            value={watch('type_ids') ?? []}
                            onChange={ids => setValue('type_ids', ids)}
                            placeholder={tProblems('addTypePlaceholder')}
                            removeLabel={name => tProblems('removeType', { name })}
                        />
                    </div>
                    <div>
                        <label htmlFor="problem-points" className={labelClass}>{t('pointsLabel')}</label>
                        <input
                            id="problem-points"
                            type="number"
                            step="any"
                            className={cn(inputClass, 'sm:w-32')}
                            {...errorProps('problem-points', errors.points?.message)}
                            {...register('points', {
                                valueAsNumber: true,
                                validate: v => v === saved.points || v >= 0 || t('pointsInvalid'),
                            })}
                        />
                        <FieldError id="problem-points" message={errors.points?.message} />
                        <PointsGuide />
                    </div>
                </section>

                <section className="bg-card rounded-md border p-4 sm:p-6 space-y-4">
                    <h3 className="text-lg font-semibold">{tSteps('limits')}</h3>
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label htmlFor="problem-time-limit" className={labelClass}>{t('timeLimitLabel')}</label>
                            <input
                                id="problem-time-limit"
                                type="number"
                                step="any"
                                className={inputClass}
                                {...errorProps('problem-time-limit', errors.time_limit?.message)}
                                {...register('time_limit', {
                                    valueAsNumber: true,
                                    validate: v => v === saved.time_limit || validTimeLimit(v) || t('timeLimitInvalid'),
                                })}
                            />
                            <FieldError id="problem-time-limit" message={errors.time_limit?.message} />
                        </div>
                        <div>
                            <label htmlFor="problem-memory-limit" className={labelClass}>{t('memoryLimitLabel')}</label>
                            <input
                                id="problem-memory-limit"
                                type="number"
                                step="any"
                                className={inputClass}
                                {...errorProps('problem-memory-limit', errors.memory_limit?.message)}
                                {...register('memory_limit', {
                                    valueAsNumber: true,
                                    validate: v => v === saved.memory_limit || v >= 1 || t('memoryLimitInvalid'),
                                })}
                            />
                            <FieldError id="problem-memory-limit" message={errors.memory_limit?.message} />
                        </div>
                    </div>
                    <div role="group" aria-label={t('timeLimitPresets')} className="!mt-2 flex flex-wrap gap-2">
                        {TIME_PRESETS.map(preset => (
                            <button
                                key={preset}
                                type="button"
                                aria-pressed={seconds === preset}
                                onClick={() => setValue('time_limit', preset, { shouldValidate: true })}
                                className={cn(
                                    'min-h-8 max-sm:min-h-10 max-sm:min-w-12 rounded-md border px-2.5 text-xs font-medium tabular-nums transition-colors',
                                    seconds === preset ? 'border-primary bg-primary/10 text-primary' : 'text-muted-foreground hover:bg-muted'
                                )}
                            >
                                {t('timeLimitPreset', { seconds: preset })}
                            </button>
                        ))}
                    </div>
                    {!draftOnly && (
                        <label className="flex min-h-10 items-start gap-2 cursor-pointer">
                            <input type="checkbox" className="mt-0.5 h-5 w-5 rounded" {...register('partial')} />
                            <span className="text-sm">
                                <span className="font-medium">{t('partialLabel')}</span>
                                <span className="block text-xs text-muted-foreground">{tSteps('partialHint')}</span>
                            </span>
                        </label>
                    )}
                </section>
            </div>

            {!draftOnly && <LanguageTable form={form} languages={languages} limits={ownLimits} saved={saved.language_limits} />}

            {!draftOnly && (
                <Fold title={tSteps('originFold')} set={source || undefined}>
                    <div>
                        <label htmlFor="problem-source" className={labelClass}>{t('sourceLabel')}</label>
                        <input
                            id="problem-source"
                            type="text"
                            className={inputClass}
                            placeholder={t('sourcePlaceholder')}
                            maxLength={200}
                            {...register('source')}
                            {...errorProps('problem-source', errors.source?.message)}
                        />
                        <FieldError id="problem-source" message={errors.source?.message} />
                    </div>
                    <EntityPicker
                        id="problem-authors"
                        label={tProblems('authors')}
                        value={watch('author_ids') ?? []}
                        onChange={ids => setValue('author_ids', ids)}
                        search={searchPublicUsers}
                        queryKey="users"
                        initialOptions={initialAuthors}
                    />
                    <div>
                        <label htmlFor="problem-license" className={labelClass}>{t('licenseLabel')}</label>
                        <Select
                            id="problem-license"
                            value={watch('license_id') ?? ''}
                            onChange={e => setValue('license_id', e.target.value ? Number(e.target.value) : undefined)}
                        >
                            <option value="">{t('licenseNoneOption')}</option>
                            {licenses.map(license => <option key={license.id} value={license.id}>{license.name || license.key}</option>)}
                        </Select>
                    </div>
                </Fold>
            )}
        </>
    );
}
