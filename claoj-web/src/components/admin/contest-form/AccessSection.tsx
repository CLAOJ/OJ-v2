'use client';

import { UseFormRegister } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { EntityPicker } from '../EntityPicker';
import { searchClasses, searchOrganizations, searchUsers } from '@/lib/adminSearch';
import type { ContestFormOptions, ContestFormData } from '../ContestForm';
import type { EntityOption } from '../EntityPicker';

type PickerField =
    | 'organization_ids'
    | 'private_contestant_ids'
    | 'banned_user_ids'
    | 'view_scoreboard_user_ids'
    | 'join_organization_ids'
    | 'class_ids';

interface AccessSectionProps {
    /** The organizations it is private to are not chosen here. */
    organizationFixed?: boolean;
    selected: Record<PickerField, number[]>;
    initialOptions?: ContestFormOptions;
    register: UseFormRegister<ContestFormData>;
    onChange: (field: PickerField, ids: number[]) => void;
    /**
     * Public search sources for non-staff editors (the admin search endpoints
     * are staff-only). With a public organizations source the class picker
     * is hidden too: classes have no public search.
     */
    search?: {
        users?: (term: string) => Promise<EntityOption[]>;
        organizations?: (term: string) => Promise<EntityOption[]>;
        key?: string;
    };
}

export function AccessSection({ organizationFixed, selected, initialOptions = {}, register, onChange, search: sources }: AccessSectionProps) {
    const t = useTranslations('Admin');
    const users = sources?.users ?? searchUsers;
    const orgs = sources?.organizations ?? searchOrganizations;
    const ns = sources?.key ?? '';
    const pickers: {
        field: PickerField;
        label: string;
        search: (term: string) => Promise<{ id: number; label: string; detail?: string }[]>;
        queryKey: string;
    }[] = [
        { field: 'private_contestant_ids', label: t('contestForm.privateContestantsLabel'), search: users, queryKey: `${ns}users` },
        { field: 'banned_user_ids', label: t('contestForm.bannedUsersLabel'), search: users, queryKey: `${ns}users` },
        { field: 'view_scoreboard_user_ids', label: t('contestForm.viewScoreboardUsersLabel'), search: users, queryKey: `${ns}users` },
        { field: 'join_organization_ids', label: t('contestForm.joinOrganizationsLabel'), search: orgs, queryKey: `${ns}organizations` },
        ...(sources?.organizations ? [] : [{ field: 'class_ids' as const, label: t('contestForm.classesLabel'), search: searchClasses, queryKey: 'classes' }]),
    ];

    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold">{t('contestForm.accessTitle')}</h3>

            {organizationFixed && <p className="text-sm text-muted-foreground">{t('contestForm.organizationFixed', { name: initialOptions.organization_ids?.map(o => o.label).join(', ') ?? '' })}</p>}

            <div className="flex flex-wrap items-center gap-4">
                <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('is_private')}
                    />
                    <span className="text-sm font-medium">{t('contestForm.privateContestLabel')}</span>
                </label>

                {!organizationFixed && <label className="flex items-center gap-2 cursor-pointer">
                    <input
                        type="checkbox"
                        className="rounded w-5 h-5"
                        {...register('is_organization_private')}
                    />
                    <span className="text-sm font-medium">{t('contestForm.privateToOrgLabel')}</span>
                </label>}
            </div>

            <label className="flex min-h-10 cursor-pointer items-start gap-3">
                <input type="checkbox" className="mt-0.5 size-5 shrink-0 rounded" {...register('unlisted')} />
                <span>
                    <span className="block text-sm font-medium">{t('contestForm.unlistedLabel')}</span>
                    <span className="block text-sm text-muted-foreground">{t('contestForm.unlistedHint')}</span>
                </span>
            </label>

            {!organizationFixed && <EntityPicker
                id="contest-organizations"
                label={t('contestForm.organizationsLabel')}
                value={selected.organization_ids}
                onChange={ids => onChange('organization_ids', ids)}
                search={orgs}
                queryKey={`${ns}organizations`}
                initialOptions={initialOptions.organization_ids}
            />}

            <label className="flex items-center gap-2 cursor-pointer">
                <input
                    type="checkbox"
                    className="rounded w-5 h-5"
                    {...register('limit_join_organizations')}
                />
                <span className="text-sm font-medium">{t('contestForm.limitJoinOrganizationsLabel')}</span>
            </label>

            {pickers.map(({ field, label, search, queryKey }) => (
                <EntityPicker
                    key={field}
                    id={`contest-${field}`}
                    label={label}
                    value={selected[field]}
                    onChange={ids => onChange(field, ids)}
                    search={search}
                    queryKey={queryKey}
                    initialOptions={initialOptions[field]}
                />
            ))}
        </div>
    );
}
