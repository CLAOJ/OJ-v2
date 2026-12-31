'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { RefreshCw, Save } from 'lucide-react';
import { toast } from 'sonner';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { adminContributionApi, type ContributionValues } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';

const GROUPS = {
    problems: ['problem_author', 'problem_curator', 'problem_tester'],
    contests: ['contest_author', 'contest_curator', 'contest_tester'],
    others: ['editorial_author', 'suggestion', 'exam_suggestion', 'ticket', 'comment_vote', 'blog_vote'],
};

const isValid = (text: string) => /^\d+$/.test(text) && Number(text) <= 1000;

export default function ContributionValuesPage() {
    const t = useTranslations('Admin.contributionValues');
    const confirm = useConfirm();
    const canEdit = hasPerm(useAuth().user, 'judge.change_miscconfig');
    const queryClient = useQueryClient();
    const queryKey = ['admin-contribution-values'];
    // Only what was typed, so a refetch updates the other fields and keeps these.
    const [typed, setTyped] = useState<Record<string, string>>({});

    const { data, error, refetch } = useQuery({
        queryKey,
        queryFn: async () => (await adminContributionApi.get()).data,
    });

    const save = useMutation({
        mutationFn: (values: ContributionValues) => adminContributionApi.save(values),
        onSuccess: ({ data: saved }) => {
            queryClient.setQueryData<typeof data>(queryKey, (old) => old && { ...old, values: saved.values });
            setTyped({});
            if (saved.pending) toast.warning(t('savedPending'));
            else toast.success(t('saved', { count: saved.updated }));
        },
        onError: (err) => toast.error(apiErrorMessage(err, t('saveFailed'))),
    });
    const recalculate = useMutation({
        mutationFn: () => adminContributionApi.recalculate(),
        onSuccess: ({ data: done }) => toast.success(t('recalculated', { count: done.updated })),
        onError: (err) => toast.error(apiErrorMessage(err, t('recalculateFailed'))),
    });
    const busy = save.isPending || recalculate.isPending;

    if (!data) {
        return error
            ? <ErrorState message={apiErrorMessage(error, t('loadFailed'))} onRetry={() => refetch()} />
            : <p className="text-sm text-muted-foreground">{t('loading')}</p>;
    }

    const text = (key: string) => typed[key] ?? String(data.values[key]);

    const handleSave = async () => {
        const keys = Object.values(GROUPS).flat();
        const wrong = keys.find((key) => !isValid(text(key)));
        if (wrong) {
            toast.error(t('invalidField', { field: t(wrong) }));
            document.getElementById(wrong)?.focus();
            return;
        }
        const values = Object.fromEntries(keys.map((key) => [key, Number(text(key))]));
        if (await confirm(t('saveConfirm'), { title: t('saveConfirmTitle'), confirmText: t('save') })) save.mutate(values);
    };

    const handleRecalculate = async () => {
        const options = { title: t('recalculateConfirmTitle'), confirmText: t('recalculate') };
        if (await confirm(t('recalculateConfirm'), options)) recalculate.mutate();
    };

    return (
        <div className="space-y-6">
            <div>
                <h1 className="text-2xl font-bold">{t('title')}</h1>
                <p className="text-sm text-muted-foreground">{t('description')}</p>
            </div>

            <form
                noValidate
                className="space-y-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    if (!busy) handleSave();
                }}
            >
                {Object.entries(GROUPS).map(([group, keys]) => (
                    <fieldset key={group} disabled={save.isPending || !canEdit} className="rounded-lg border p-4">
                        <legend className="px-1 text-sm font-semibold">{t(group)}</legend>
                        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                            {keys.map((key) => {
                                const valid = isValid(text(key));
                                return (
                                    <div key={key} className="space-y-1.5">
                                        <Label htmlFor={key}>{t(key)}</Label>
                                        <Input
                                            id={key}
                                            type="number"
                                            inputMode="numeric"
                                            min={0}
                                            max={1000}
                                            step={1}
                                            value={text(key)}
                                            onChange={(e) => setTyped({ ...typed, [key]: e.target.value })}
                                            aria-invalid={!valid}
                                            aria-describedby={`${key}-hint`}
                                        />
                                        <p id={`${key}-hint`} className={`text-xs ${valid ? 'text-muted-foreground' : 'text-destructive'}`}>
                                            {valid ? t('default', { value: data.defaults[key] }) : t('invalid')}
                                        </p>
                                    </div>
                                );
                            })}
                        </div>
                    </fieldset>
                ))}
                {canEdit && (
                    <Button type="submit" loading={save.isPending} disabled={busy}>
                        {!save.isPending && <Save className="mr-2 h-4 w-4" />}
                        {t('save')}
                    </Button>
                )}
            </form>

            {canEdit && (
                <section className="space-y-3 rounded-lg border p-4">
                    <div>
                        <h2 className="font-semibold">{t('recalculateTitle')}</h2>
                        <p className="text-sm text-muted-foreground">{t('recalculateHint')}</p>
                    </div>
                    <Button variant="outline" onClick={handleRecalculate} loading={recalculate.isPending} disabled={busy}>
                        {!recalculate.isPending && <RefreshCw className="mr-2 h-4 w-4" />}
                        {t('recalculate')}
                    </Button>
                </section>
            )}
        </div>
    );
}
