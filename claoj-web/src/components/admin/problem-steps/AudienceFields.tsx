'use client';

import type { UseFormReturn } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { searchPublicOrganizations, searchPublicUsers } from '@/lib/publicSearch';
import { EntityPicker, type EntityOption } from '../EntityPicker';
import { FieldError, errorProps } from '../FormErrorList';
import type { ProblemFormData } from '../ProblemForm';
import { Fold, inputClass, labelClass } from './Fold';
import { Select } from '@/components/ui/Select';

const SOURCE_MODES = ['A', 'S', 'O', 'F'] as const;
const TESTCASE_MODES = ['A', 'C', 'O'] as const;

type People = 'suggester_id' | 'curator_ids' | 'tester_ids' | 'organization_ids' | 'banned_user_ids';
export type PeopleOptions = Partial<Record<People, EntityOption[]>>;

/** Who sees the problem and its insides, and who takes care of it. */
export function AudienceFields({ form, organizationOnly, initialOptions = {} }: {
    form: UseFormReturn<ProblemFormData>;
    organizationOnly?: boolean;
    initialOptions?: PeopleOptions;
}) {
    const t = useTranslations('Admin.problemForm');
    const tSteps = useTranslations('Admin.problemSteps');
    const { register, watch, setValue, formState: { errors, isSubmitted } } = form;
    const suggester = watch('suggester_id');
    const people = (id: string, label: string, field: Exclude<People, 'suggester_id' | 'organization_ids'>) => (
        <EntityPicker
            id={id}
            label={t(label)}
            value={watch(field) ?? []}
            onChange={ids => setValue(field, ids)}
            search={searchPublicUsers}
            queryKey="users"
            initialOptions={initialOptions[field]}
        />
    );

    return (
        <>
            <Fold title={tSteps('accessFold')} set={tSteps(watch('is_organization_private') ? 'accessOrganization' : 'accessAll')}>
                {organizationOnly ? (
                    <p className="text-sm text-muted-foreground">{t('organizationFixed', { name: initialOptions.organization_ids?.map(o => o.label).join(', ') ?? '' })}</p>
                ) : <>
                    <label className="flex min-h-10 items-center gap-2 cursor-pointer">
                        <input type="checkbox" className="rounded w-5 h-5" {...register('is_organization_private')} />
                        <span className="text-sm font-medium">{t('privateToOrgLabel')}</span>
                    </label>
                    <EntityPicker
                        id="problem-organizations"
                        label={t('organizationsLabel')}
                        value={watch('organization_ids') ?? []}
                        onChange={ids => setValue('organization_ids', ids)}
                        search={searchPublicOrganizations}
                        queryKey="organizations"
                        initialOptions={initialOptions.organization_ids}
                    />
                </>}
                {people('problem-banned-users', 'bannedUsersLabel', 'banned_user_ids')}
            </Fold>

            <Fold title={t('peopleTitle')}>
                {!organizationOnly && (
                    <EntityPicker
                        id="problem-suggester"
                        label={t('suggesterLabel')}
                        value={suggester ? [suggester] : []}
                        // Single select: the newest pick wins, removing the chip clears it.
                        onChange={ids => setValue('suggester_id', ids[ids.length - 1])}
                        search={searchPublicUsers}
                        queryKey="users"
                        initialOptions={initialOptions.suggester_id}
                    />
                )}
                {people('problem-curators', 'curatorsLabel', 'curator_ids')}
                {people('problem-testers', 'testersLabel', 'tester_ids')}
            </Fold>

            <Fold title={tSteps('insidesFold')}>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                        <label htmlFor="submission-visibility" className={labelClass}>{t('submissionVisibilityLabel')}</label>
                        <Select id="submission-visibility" {...register('submission_source_visibility_mode')}>
                            {SOURCE_MODES.map(mode => <option key={mode} value={mode}>{t(`submissionVisibility.${mode}`)}</option>)}
                        </Select>
                    </div>
                    <div>
                        <label htmlFor="testcase-visibility" className={labelClass}>{t('testcaseVisibilityLabel')}</label>
                        <Select id="testcase-visibility" {...register('testcase_visibility_mode')}>
                            {TESTCASE_MODES.map(mode => <option key={mode} value={mode}>{t(`testcaseVisibility.${mode}`)}</option>)}
                        </Select>
                    </div>
                    <div>
                        <label htmlFor="publish-date" className={labelClass}>{t('dateLabel')}</label>
                        <input
                            id="publish-date"
                            type="datetime-local"
                            className={inputClass}
                            value={watch('date') || ''}
                            onChange={e => setValue('date', e.target.value, { shouldValidate: isSubmitted })}
                            {...errorProps('publish-date', errors.date?.message)}
                        />
                        <FieldError id="publish-date" message={errors.date?.message} />
                    </div>
                </div>
            </Fold>
        </>
    );
}
