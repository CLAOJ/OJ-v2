'use client';

import { useEffect, useRef, useState } from 'react';
import { useForm } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import api from '@/lib/api';
import { fetchPublicLicenses } from '@/lib/publicSearch';
import type { AdminLicense, SubmissionSourceVisibilityMode, TestcaseVisibilityMode } from '@/types';
import { BasicInfoSection } from './problem-form/BasicInfoSection';
import type { EntityOption } from './EntityPicker';

import { ClassificationSection } from './problem-form/ClassificationSection';
import { AuthorsSection } from './problem-form/AuthorsSection';
import { PeopleSection } from './problem-form/PeopleSection';
import { PublishingSection } from './problem-form/PublishingSection';
import { AccessSection } from './problem-form/AccessSection';
import { SettingsSection } from './problem-form/SettingsSection';

export interface ProblemFormData {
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
    source?: string;
    /** `datetime-local` value, converted to ISO on submit. */
    date?: string;
    license_id?: number;
    og_image?: string;
    summary?: string;
    is_full_markup?: boolean;
    submission_source_visibility_mode?: SubmissionSourceVisibilityMode;
    testcase_visibility_mode?: TestcaseVisibilityMode;
    is_organization_private?: boolean;
    organization_ids?: number[];
    banned_user_ids?: number[];
    suggester_id?: number;
    curator_ids?: number[];
    tester_ids?: number[];
}

export interface ProblemFormProps {
    initialData?: ProblemFormData;
    initialAuthors?: EntityOption[];
    /** Chips for users/organizations already linked to the problem. */
    initialOptions?: {
        curator_ids?: EntityOption[];
        tester_ids?: EntityOption[];
        suggester_id?: EntityOption[];
        organization_ids?: EntityOption[];
        banned_user_ids?: EntityOption[];
    };
    /** `saved` holds the values the form was opened with, or last saved. */
    onSubmit: (data: ProblemFormData, saved: ProblemFormData) => Promise<void>;
    isLoading?: boolean;
    /** Leave out what the suggester of a draft does not decide on. */
    draftOnly?: boolean;
    /** Leave out what site staff decides on for a problem of an organization. */
    organizationOnly?: boolean;
    /** false for a new problem that starts with some fields filled in. */
    editing?: boolean;
}

interface ProblemGroup {
    id: number;
    full_name: string;
}

interface ProblemType {
    id: number;
    full_name: string;
}

interface Language {
    id: number;
    name: string;
    key: string;
}

export default function ProblemForm({ initialData, initialAuthors, initialOptions, onSubmit, isLoading, draftOnly, organizationOnly, editing = !!initialData?.code }: ProblemFormProps) {
    const t = useTranslations('Admin.problemForm');
    const { register, handleSubmit, formState: { errors }, setValue, getValues, watch } = useForm<ProblemFormData>({
        defaultValues: {
            code: initialData?.code || '',
            name: initialData?.name || '',
            description: initialData?.description || '',
            points: initialData?.points ?? 100,
            partial: initialData?.partial ?? true,
            is_public: initialData?.is_public ?? false,
            time_limit: initialData?.time_limit ?? 1,
            // memory_limit is stored in KB but presented/edited in MB (see inKb). Not
            // rounded: 64000 KB is 62.5 MB.
            memory_limit: (initialData?.memory_limit ?? 262144) / 1024,
            is_manually_managed: initialData?.is_manually_managed ?? false,
            pdf_url: initialData?.pdf_url || '',
            group_id: initialData?.group_id,
            type_ids: initialData?.type_ids ?? [],
            author_ids: initialData?.author_ids ?? initialAuthors?.map(a => a.id) ?? [],
            allowed_lang_ids: initialData?.allowed_lang_ids ?? [],
            source: initialData?.source || '',
            date: initialData?.date || '',
            license_id: initialData?.license_id ?? undefined,
            og_image: initialData?.og_image || '',
            summary: initialData?.summary || '',
            is_full_markup: initialData?.is_full_markup ?? false,
            submission_source_visibility_mode: initialData?.submission_source_visibility_mode || 'F',
            testcase_visibility_mode: initialData?.testcase_visibility_mode || 'C',
            is_organization_private: initialData?.is_organization_private ?? false,
            organization_ids: initialData?.organization_ids ?? [],
            banned_user_ids: initialData?.banned_user_ids ?? [],
            suggester_id: initialData?.suggester_id,
            curator_ids: initialData?.curator_ids ?? [],
            tester_ids: initialData?.tester_ids ?? [],
        }
    });

    const [description, setDescription] = useState(initialData?.description || '');

    // Problem taxonomy is read from the public /problem-groups and
    // /problem-types lists: the admin lists are staff-only, and organization
    // admins create problems through this same form.
    const { data: groups } = useQuery<{ data: ProblemGroup[] }>({
        queryKey: ['problem-groups'],
        queryFn: async () => {
            const res = await api.get('/problem-groups');
            return res.data;
        }
    });

    const { data: types } = useQuery<{ data: ProblemType[] }>({
        queryKey: ['problem-types'],
        queryFn: async () => {
            const res = await api.get('/problem-types');
            return res.data;
        }
    });

    const { data: languages } = useQuery<{ data: Language[] }>({
        queryKey: ['languages'],
        queryFn: async () => {
            const res = await api.get('/languages');
            return res.data;
        }
    });

    // A new problem accepts every language: with none ticked nobody could submit.
    const languagesSet = useRef(editing);
    useEffect(() => {
        if (languagesSet.current || !languages) return;
        languagesSet.current = true;
        setValue('allowed_lang_ids', languages.data.map(l => l.id));
    }, [languages, setValue]);

    const { data: licenses } = useQuery<{ data: AdminLicense[] }>({
        queryKey: ['public-licenses'],
        queryFn: fetchPublicLicenses
    });

    const selectedGroup = watch('group_id');
    const selectedTypes = watch('type_ids') || [];
    const selectedAuthors = watch('author_ids') || [];
    const selectedLangs = watch('allowed_lang_ids') || [];
    const selectedPeople = {
        suggester_id: watch('suggester_id'),
        curator_ids: watch('curator_ids') || [],
        tester_ids: watch('tester_ids') || [],
    };

    const handleMultiSelect = (
        field: 'type_ids' | 'author_ids' | 'allowed_lang_ids',
        id: number,
        checked: boolean
    ) => {
        const current = (watch(field) as number[] | undefined) || [];
        if (checked) {
            setValue(field, [...current, id]);
        } else {
            setValue(field, current.filter(i => i !== id));
        }
    };

    // The form field is in MB; storage/judge expect KB. Convert on the way out.
    const inKb = (data: ProblemFormData) => ({ ...data, memory_limit: Math.round((Number(data.memory_limit) || 0) * 1024) });
    // Kept apart from initialData, which is fetched again in the background: a change
    // that somebody else made must not look like one made here.
    const [saved, setSaved] = useState(() => inKb(getValues()));
    const submit = async (values: ProblemFormData) => {
        const data = inKb(values);
        try {
            await onSubmit(data, saved);
        } catch {
            return; // the page says why; what was typed is still to be saved
        }
        setSaved(data);
    };

    return (
        <form onSubmit={handleSubmit(submit)} className="space-y-6">
            <BasicInfoSection
                formData={{
                    code: watch('code'),
                    name: watch('name'),
                    description: watch('description'),
                    points: watch('points'),
                    time_limit: watch('time_limit'),
                    memory_limit: watch('memory_limit')
                }}
                errors={errors}
                register={register}
                saved={{ points: saved.points, time_limit: saved.time_limit, memory_limit: saved.memory_limit / 1024 }}
                onTimeLimitChange={(seconds) => setValue('time_limit', seconds, { shouldValidate: true })}
                onDescriptionChange={(value) => {
                    setDescription(value);
                    setValue('description', value);
                }}
                isEditMode={editing}
                hasPdf={!!initialData?.code && !!watch('pdf_url')}
                codeFixed={draftOnly}
                markdownOnly={!!initialData?.is_full_markup}
            />

            <ClassificationSection
                typesOnly={draftOnly}
                groups={groups}
                types={types}
                selectedGroup={selectedGroup}
                selectedTypes={selectedTypes}
                onGroupChange={(groupId) => setValue('group_id', groupId)}
                onTypeToggle={(typeId, checked) => handleMultiSelect('type_ids', typeId, checked)}
            />

            {!draftOnly && <>
            <AuthorsSection
                languages={languages}
                selectedAuthors={selectedAuthors}
                initialAuthors={initialAuthors}
                selectedLangs={selectedLangs}
                onAuthorsChange={(ids) => setValue('author_ids', ids)}
                onLangToggle={(langId, checked) => handleMultiSelect('allowed_lang_ids', langId, checked)}
                onLangsChange={(ids) => setValue('allowed_lang_ids', ids)}
            />

            <PeopleSection
                organizationOnly={organizationOnly}
                suggesterId={selectedPeople.suggester_id}
                curatorIds={selectedPeople.curator_ids}
                testerIds={selectedPeople.tester_ids}
                initialOptions={initialOptions}
                onSuggesterChange={(id) => setValue('suggester_id', id)}
                onCuratorsChange={(ids) => setValue('curator_ids', ids)}
                onTestersChange={(ids) => setValue('tester_ids', ids)}
            />

            <PublishingSection
                organizationOnly={organizationOnly}
                licenses={licenses?.data}
                values={{
                    source: watch('source') || '',
                    date: watch('date') || '',
                    license_id: watch('license_id'),
                    submissionSourceMode: watch('submission_source_visibility_mode') || 'F',
                    testcaseMode: watch('testcase_visibility_mode') || 'C',
                    is_full_markup: watch('is_full_markup') || false,
                    og_image: watch('og_image') || '',
                    summary: watch('summary') || '',
                }}
                register={register}
                onDateChange={(value) => setValue('date', value)}
                onLicenseChange={(id) => setValue('license_id', id)}
                onSubmissionSourceModeChange={(mode) => setValue('submission_source_visibility_mode', mode as SubmissionSourceVisibilityMode)}
                onTestcaseModeChange={(mode) => setValue('testcase_visibility_mode', mode as TestcaseVisibilityMode)}
            />

            <AccessSection
                organizationOnly={organizationOnly}
                isOrganizationPrivate={watch('is_organization_private') || false}
                organizationIds={watch('organization_ids') || []}
                bannedUserIds={watch('banned_user_ids') || []}
                initialOptions={initialOptions}
                register={register}
                onOrganizationsChange={(ids) => setValue('organization_ids', ids)}
                onBannedUsersChange={(ids) => setValue('banned_user_ids', ids)}
            />

            <SettingsSection
                organizationOnly={organizationOnly}
                settings={{
                    is_public: watch('is_public') || false,
                    partial: watch('partial') || false,
                    is_manually_managed: watch('is_manually_managed') || false,
                    pdf_url: watch('pdf_url')
                }}
                register={register}
            />
            </>}

            <div className="flex justify-end gap-3">
                <button
                    type="submit"
                    disabled={isLoading}
                    className="px-6 py-2.5 rounded-lg bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors disabled:opacity-50"
                >
                    {isLoading
                        ? t('submitSave')
                        : editing
                            ? t('submitUpdate')
                            : t('submitCreate')}
                </button>
            </div>
        </form>
    );
}
