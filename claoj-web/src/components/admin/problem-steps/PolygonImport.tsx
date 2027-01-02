'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import api from '@/lib/api';
import { adminErrorMessage, adminPolygonApi, type PolygonMessage, type PolygonUpload } from '@/lib/adminApi';
import { validTimeLimit } from '@/lib/adminForms';
import { usePackageWords } from '@/lib/packageNotes';
import { cn, formatMemoryLimit, formatTestPts } from '@/lib/utils';
import { Link, useRouter } from '@/navigation';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/Alert';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/Table';
import { TagSelect } from '@/components/ui/TagSelect';
import { MAX_CODE, validCode } from '@/lib/problemCode';
import { DEFAULT_POINTS } from '@/lib/problemSteps';
import { FieldError, errorProps } from '../FormErrorList';
import { PartHead } from './Fold';
import { keepPackageNotes } from './PackageNotes';
import { PointsGuide } from './PointsGuide';

const MAX_PACKAGE = 512 << 20; // the server's limit for the unpacked package
const CODE_REFUSALS = ['bad_code', 'code_taken', 'files_exist'];

/** Memory as the forms ask for it, from KB. */
const megabytes = (kb: number) => +(kb / 1024).toFixed(3);

type Failure = { response?: { status?: number; data?: Partial<PolygonMessage> } };

/** A server fault, a proxy timeout or a lost connection, and not an answer about the package. */
function isFault(err: unknown): boolean {
    const res = (err as Failure).response;
    return !res?.data?.code && (res?.status ?? 500) >= 500;
}

/** Makes a hidden problem of a Polygon package. */
export function PolygonImport() {
    const t = useTranslations('Admin.polygonImport');
    const tForm = useTranslations('Admin.problemForm');
    const words = usePackageWords();
    const tAdmin = useTranslations('Admin');
    const tCommon = useTranslations('Common');
    const router = useRouter();
    const queryClient = useQueryClient();
    const [progress, setProgress] = useState(0);
    const [uploaded, setUploaded] = useState<PolygonUpload | null>(null);
    const [form, setForm] = useState({ code: '', name: '', points: String(DEFAULT_POINTS), groupId: '', languageIds: null as number[] | null, time: '', memory: '', partial: true });

    const { data: groups } = useQuery<{ data: { id: number; name: string }[] }>({
        queryKey: ['problem-groups'],
        queryFn: async () => (await api.get('/problem-groups')).data,
    });
    const { data: languages, isError: languagesFailed, refetch: loadLanguages } = useQuery<{ data: { id: number; name: string }[] }>({
        queryKey: ['languages'],
        queryFn: async () => (await api.get('/languages')).data,
    });

    // Every language until the setter chooses, as for a problem written here.
    const allLanguageIds = languages?.data.map(l => l.id) ?? [];
    const chosen = form.languageIds ?? allLanguageIds;

    // Takes a new file, or the upload to read again.
    const load = useMutation({
        mutationFn: async (source: File | PolygonUpload) => {
            let upload = source;
            if (upload instanceof File) {
                setUploaded(null);
                setProgress(0);
                if (upload.size > MAX_PACKAGE) {
                    return Promise.reject({ response: { status: 400, data: { code: 'too_big', args: { max: String(MAX_PACKAGE) } } } });
                }
                upload = await adminPolygonApi.upload(upload, setProgress);
                setUploaded(upload);
            }
            return (await adminPolygonApi.preview(upload)).data;
        },
    });

    const memoryChanged = !load.data || form.memory !== String(megabytes(load.data.memory_limit));

    const create = useMutation({
        mutationFn: (upload: PolygonUpload) => adminPolygonApi.create(upload, {
            code: form.code,
            name: form.name,
            points: Number(form.points),
            group_id: form.groupId ? Number(form.groupId) : undefined,
            allowed_lang_ids: chosen,
            time_limit: Number(form.time),
            // The server's own rounding of bytes to KB stays when nobody changed it.
            memory_limit: memoryChanged ? Math.round(Number(form.memory) * 1024) : undefined,
            partial: load.data?.choose_scoring ? form.partial : undefined,
        }),
        // Here and not in mutate(): a failed Create may have made the problem, and so may one the user walked away from.
        onSettled: () => { queryClient.invalidateQueries({ queryKey: ['admin-problems'] }); },
    });

    const start = (source: File | PolygonUpload) => {
        create.reset();
        load.mutate(source, {
            onSuccess: (pkg) => setForm(f => ({
                ...f,
                code: pkg.short_name.replace(/[^A-Za-z0-9_]/g, '_').replace(/^[^A-Za-z0-9]+/, '').slice(0, MAX_CODE),
                name: pkg.name,
                time: String(pkg.time_limit),
                memory: String(megabytes(pkg.memory_limit)),
                partial: true,
            })),
        });
    };

    const edit = (patch: Partial<typeof form>) => {
        setForm(f => ({ ...f, ...patch }));
        create.reset();
    };

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        if (!uploaded) return;
        create.mutate(uploaded, {
            onSuccess: ({ data }) => {
                toast.success(t('created'));
                keepPackageNotes(data.problem.code, (data.notes ?? []).map(inWords));
                router.push(`/admin/problems/${data.problem.code}/edit`);
            },
        });
    };

    const inWords = (note: PolygonMessage) => words(note) ?? note.text;
    const errorText = (err: unknown, fallback: string) =>
        words((err as Failure).response?.data ?? {}) ?? adminErrorMessage(err, fallback);

    const pkg = load.data;
    const refusedCode = (create.error as Failure | null)?.response?.data?.code ?? '';
    const createError = create.error && errorText(create.error, t('createFailed'));
    const codeError = CODE_REFUSALS.includes(refusedCode) && createError;
    const languageError = refusedCode === 'no_language' && createError;
    const canReadAgain = uploaded && load.error
        && (isFault(load.error) || (load.error as Failure).response?.data?.code === 'busy');

    const codeFits = validCode(form.code);
    const timeError = validTimeLimit(Number(form.time)) ? undefined : tForm('timeLimitInvalid');
    const memoryError = Number(form.memory) >= 1 ? undefined : tForm('memoryLimitInvalid');
    const ready = codeFits && !!form.name.trim() && Number(form.points) > 0 && chosen.length > 0 && !timeError && !memoryError;
    const phase = progress < 100 && !uploaded ? t('uploading') : t('reading');
    const allLanguages = allLanguageIds.length > 0 && allLanguageIds.every(id => chosen.includes(id));

    const warnings = pkg?.notes.map(inWords) ?? [];

    return (
        <div className="space-y-6">
            <PartHead title={t('title')} purpose={t('subtitle')} />

            <section className="bg-card rounded-md border p-4 sm:p-6 space-y-3">
                <Label htmlFor="polygon-package">{t('fileLabel')}</Label>
                <Input
                    id="polygon-package"
                    type="file"
                    accept=".zip"
                    disabled={load.isPending || create.isPending}
                    aria-invalid={load.isError}
                    aria-describedby={load.isError ? 'polygon-package-hint polygon-package-error' : 'polygon-package-hint'}
                    // Cleared, so a rebuilt package with the same file name can be chosen again.
                    onClick={(e) => { e.currentTarget.value = ''; }}
                    onChange={(e) => { const file = e.target.files?.[0]; if (file) start(file); }}
                />
                <p id="polygon-package-hint" className="text-sm text-muted-foreground">{t('fileHint')}</p>
                <p role="status" className="text-sm">
                    {load.isPending ? phase : pkg ? t('ready') : ''}
                </p>
                {load.isPending && (
                    <progress
                        aria-label={phase}
                        max={100}
                        value={uploaded ? undefined : progress}
                        className="block h-2 w-full accent-primary"
                    />
                )}
                {load.isError && (
                    <p id="polygon-package-error" role="alert" className="text-sm text-destructive break-words">
                        {errorText(load.error, uploaded ? t('readFailed') : t('uploadFailed'))}
                    </p>
                )}
                {canReadAgain && (
                    <Button variant="outline" onClick={() => start(uploaded)}>{tAdmin('common.retry')}</Button>
                )}
            </section>

            {pkg && (
                <>
                    <section className="bg-card rounded-md border p-4 sm:p-6 space-y-4">
                        <h2 className="text-lg font-semibold break-words">{pkg.name || pkg.short_name}</h2>
                        <dl className="grid grid-cols-2 md:grid-cols-3 gap-4 text-sm">
                            {[
                                [t('timeLimit'), t('seconds', { seconds: String(pkg.time_limit) }), !pkg.limits_ok.time],
                                [t('memoryLimit'), formatMemoryLimit(pkg.memory_limit), !pkg.limits_ok.memory],
                                [t('tests'), pkg.tests],
                                [t('checker'), t(`checkers.${pkg.checker}`)],
                                [t('statement'), t(`statements.${pkg.statement.kind}`, { language: pkg.statement.language })],
                            ].map(([label, value, wrong]) => (
                                <div key={String(label)}>
                                    <dt className="text-muted-foreground">{label}</dt>
                                    <dd className={cn('font-medium break-words', wrong && 'text-destructive')}>
                                        {value}{wrong && <span className="block text-xs font-normal">{t('limitRefused')}</span>}
                                    </dd>
                                </div>
                            ))}
                        </dl>
                        {pkg.single_tests.count > 0 && (
                            <p className="text-sm">
                                <span className="font-medium">{t('singleTests', { count: pkg.single_tests.count })}</span>{' '}
                                {pkg.single_tests.each !== null
                                    ? t('singleEach', { each: formatTestPts(pkg.single_tests.each), points: formatTestPts(pkg.single_tests.points) })
                                    : t('singleTotal', { points: formatTestPts(pkg.single_tests.points) })}
                            </p>
                        )}
                        {pkg.subtasks.length > 0 && <div className="max-h-96 overflow-y-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>{t('subtask')}</TableHead>
                                        <TableHead>{t('subtaskPoints')}</TableHead>
                                        <TableHead>{t('tests')}</TableHead>
                                        <TableHead>{t('needs')}</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {pkg.subtasks.map((sub, i) => (
                                        <TableRow key={i}>
                                            <TableCell>{i + 1}</TableCell>
                                            <TableCell>{formatTestPts(sub.points)}</TableCell>
                                            <TableCell>{sub.tests}</TableCell>
                                            <TableCell>{sub.needs.join(', ') || '-'}</TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>}
                        {warnings.length > 0 && (
                            <Alert variant="warning">
                                <AlertTitle>{t('warnings')}</AlertTitle>
                                <AlertDescription>
                                    <ul className="list-disc pl-5 space-y-1 break-words">
                                        {warnings.map((text, i) => <li key={i}>{text}</li>)}
                                    </ul>
                                </AlertDescription>
                            </Alert>
                        )}
                    </section>

                    <form onSubmit={submit} className="bg-card rounded-md border p-4 sm:p-6 space-y-4">
                        <fieldset disabled={create.isPending} className="min-w-0 grid grid-cols-1 md:grid-cols-2 gap-4">
                            <div className="space-y-2">
                                <Label htmlFor="polygon-code">{t('code')}</Label>
                                <Input
                                    id="polygon-code"
                                    maxLength={MAX_CODE}
                                    value={form.code}
                                    onChange={(e) => edit({ code: e.target.value })}
                                    aria-invalid={!codeFits || !!codeError}
                                    aria-describedby={codeError ? 'polygon-code-hint polygon-code-error' : 'polygon-code-hint'}
                                />
                                <p id="polygon-code-hint" className="text-xs text-muted-foreground">{t('codeHint')}</p>
                                {codeError && <p id="polygon-code-error" role="alert" className="text-sm text-destructive">{codeError}</p>}
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="polygon-name">{t('name')}</Label>
                                <Input
                                    id="polygon-name"
                                    maxLength={100}
                                    value={form.name}
                                    onChange={(e) => edit({ name: e.target.value })}
                                />
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="polygon-points">{t('points')}</Label>
                                <Input
                                    id="polygon-points"
                                    type="number"
                                    step="any"
                                    value={form.points}
                                    onChange={(e) => edit({ points: e.target.value })}
                                    aria-describedby="polygon-points-guide"
                                />
                                <PointsGuide id="polygon-points-guide" />
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="polygon-group">{t('group')}</Label>
                                <Select id="polygon-group" value={form.groupId} onChange={(e) => edit({ groupId: e.target.value })}>
                                    <option value="">{t('groupDefault')}</option>
                                    {groups?.data.map(g => <option key={g.id} value={g.id}>{g.name}</option>)}
                                </Select>
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="polygon-time">{tForm('timeLimitLabel')}</Label>
                                <Input id="polygon-time" type="number" step="any" value={form.time} onChange={(e) => edit({ time: e.target.value })} {...errorProps('polygon-time', timeError)} />
                                <FieldError id="polygon-time" message={timeError} />
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="polygon-memory">{tForm('memoryLimitLabel')}</Label>
                                <Input id="polygon-memory" type="number" step="any" value={form.memory} onChange={(e) => edit({ memory: e.target.value })} {...errorProps('polygon-memory', memoryError)} />
                                <FieldError id="polygon-memory" message={memoryError} />
                            </div>
                            {pkg.choose_scoring && (
                                <fieldset className="md:col-span-2">
                                    <legend className="text-sm font-medium">{t('scoring')}</legend>
                                    <p className="text-xs text-muted-foreground">{t('scoringHint')}</p>
                                    {[true, false].map(partial => (
                                        <label key={String(partial)} className="flex min-h-10 cursor-pointer items-center gap-2 text-sm">
                                            <input type="radio" name="polygon-scoring" className="h-5 w-5" checked={form.partial === partial} onChange={() => edit({ partial })} />
                                            {t(partial ? 'scoringPartial' : 'scoringWhole')}
                                        </label>
                                    ))}
                                </fieldset>
                            )}
                            <div className="space-y-2 md:col-span-2">
                                <div className="flex items-center justify-between">
                                    <Label htmlFor="polygon-languages">{t('languages')}</Label>
                                    <button
                                        type="button"
                                        onClick={() => edit({ languageIds: allLanguages ? [] : allLanguageIds })}
                                        disabled={allLanguageIds.length === 0}
                                        className="text-xs font-medium text-primary hover:underline disabled:opacity-50"
                                    >
                                        {allLanguages ? tCommon('deselectAll') : tCommon('selectAll')}
                                    </button>
                                </div>
                                <TagSelect
                                    id="polygon-languages"
                                    options={(languages?.data ?? []).map(l => ({ id: l.id, label: l.name }))}
                                    value={chosen}
                                    onChange={(ids) => edit({ languageIds: ids })}
                                    placeholder={t('addLanguage')}
                                    removeLabel={(name) => t('removeLanguage', { name })}
                                    errorId={languageError ? 'polygon-languages-error' : undefined}
                                />
                                {languagesFailed && <ErrorState message={t('languagesFailed')} onRetry={() => loadLanguages()} />}
                                {languageError && (
                                    <p id="polygon-languages-error" role="alert" className="text-sm text-destructive">{languageError}</p>
                                )}
                            </div>
                        </fieldset>

                        {create.error && !codeError && !languageError && (
                            <Alert variant="destructive">
                                <AlertDescription>
                                    {isFault(create.error) ? (
                                        <>
                                            <p>{t('maybeCreated')}</p>
                                            {/* A new tab keeps the upload and the typed values here. */}
                                            <Link
                                                href={`/admin/problems?search=${encodeURIComponent(form.code)}`}
                                                target="_blank"
                                                className="font-medium underline"
                                            >
                                                {t('checkList')}
                                            </Link>
                                        </>
                                    ) : createError}
                                </AlertDescription>
                            </Alert>
                        )}

                        <div className="flex flex-wrap items-center justify-end gap-3">
                            <p id="polygon-create-hint" role="status" className="text-sm text-muted-foreground">
                                {create.isPending ? t('creating') : ready ? '' : t('createNeeds')}
                            </p>
                            <Button
                                type="submit"
                                loading={create.isPending}
                                disabled={!ready || create.isPending}
                                aria-describedby="polygon-create-hint"
                            >
                                {t('create')}
                            </Button>
                        </div>
                    </form>
                </>
            )}
        </div>
    );
}
