'use client';

import { useEffect, useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { ExternalLink, FileUp, Link2, Paperclip, X } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { FILE_ACCEPT, FILE_LIMITS, formatSize, suggestionApi, suggestionError, type FileKind, type Material, type SuggestionError, type SuggestionFile } from '@/lib/suggestions';
import { ErrorNote, Field, useForm } from './form';

/** What the server recognised in an archive. */
export function FileReport({ file }: { file: SuggestionFile }) {
    const t = useTranslations('Suggest.report');
    if (file.kind !== 'archive') return null;
    const { report } = file;
    const groups = report.groups?.length ?? 0;
    return (
        <p className="text-xs text-muted-foreground">
            {report.package ? t('package', { name: report.name })
                : groups > 0 ? t('groups', { count: groups })
                    : report.tests > 0 ? t('tests', { count: report.tests }) : t('unknown')}
        </p>
    );
}

/** An upload with its progress, or a link to a cloud drive. */
export function FileField({ path, label, kind, value, onChange, onFile, hint, optional, link = true }: {
    path: string;
    label: string;
    kind: FileKind;
    value: Material;
    onChange: (value: Material) => void;
    onFile?: (file: SuggestionFile) => void;
    hint?: React.ReactNode;
    optional?: boolean;
    link?: boolean;
}) {
    const t = useTranslations('Suggest.file');
    const { files, addFile, busy } = useForm();
    const input = useRef<HTMLInputElement>(null);
    const [sending, setSending] = useState<{ name: string; percent: number } | null>(null);
    const [failed, setFailed] = useState<{ error: SuggestionError; file?: File } | null>(null);
    const [linking, setLinking] = useState(!!value.link);
    const gone = useRef(false);
    useEffect(() => {
        gone.current = false;
        return () => { gone.current = true; };
    }, []);
    const file = value.file ? files[value.file] : undefined;
    const max = FILE_LIMITS[kind] >> 20;

    const upload = async (picked: File) => {
        setFailed(null);
        if (picked.size > FILE_LIMITS[kind]) {
            setFailed({ error: { code: link ? 'file_too_big_link' : 'file_too_big', field: '', args: { max } } });
            if (link) setLinking(true);
            return;
        }
        if (picked.size === 0) {
            setFailed({ error: { code: `bad_file_${kind}`, field: '', args: {} } });
            return;
        }
        setSending({ name: picked.name, percent: 0 });
        busy(1);
        try {
            const stored = await suggestionApi.upload(picked, kind, percent => setSending({ name: picked.name, percent }));
            // Its problem may have been removed meanwhile.
            if (gone.current) return;
            addFile(stored);
            onChange({ file: stored.id });
            onFile?.(stored);
        } catch (err) {
            setFailed({ error: suggestionError(err), file: picked });
        } finally {
            busy(-1);
            setSending(null);
        }
    };

    return (
        <Field path={path} label={label} optional={optional} hint={hint} group>
            {({ id, ...aria }) => (
                <div className="grid gap-2"
                    onDragOver={e => e.preventDefault()}
                    onDrop={e => {
                        e.preventDefault();
                        const dropped = e.dataTransfer.files[0];
                        if (dropped && !sending) upload(dropped);
                    }}>
                    <input ref={input} id={id} type="file" accept={FILE_ACCEPT[kind]} className="sr-only" tabIndex={-1} aria-hidden
                        onChange={e => {
                            const picked = e.target.files?.[0];
                            e.target.value = '';
                            if (picked) upload(picked);
                        }} />
                    {sending ? (
                        <div className="grid gap-1.5 rounded-md border px-3 py-2 text-sm">
                            <span className="truncate">{t('uploading', sending)}</span>
                            <progress className="h-1.5 w-full accent-primary" max={100} value={sending.percent} aria-label={t('uploading', sending)} />
                        </div>
                    ) : file ? (
                        <div className="flex items-start gap-2 rounded-md border px-3 py-2">
                            <Paperclip size={16} aria-hidden className="mt-0.5 shrink-0 text-muted-foreground" />
                            <div className="min-w-0 flex-1">
                                <p className="text-sm [overflow-wrap:anywhere]">{file.name} <span className="text-muted-foreground">({formatSize(file.size)})</span></p>
                                <FileReport file={file} />
                            </div>
                            <Button type="button" variant="ghost" size="icon" className="-my-1.5 -mr-2 shrink-0" aria-label={t('remove', { name: file.name })} onClick={() => onChange({})}>
                                <X size={16} />
                            </Button>
                        </div>
                    ) : (
                        <>
                            <div className="flex flex-wrap items-center gap-2">
                                <Button type="button" variant="outline" {...aria} aria-label={`${label}: ${t('choose')}`} onClick={() => input.current?.click()}>
                                    <FileUp size={16} aria-hidden />{t('choose')}
                                </Button>
                                {link && !linking && (
                                    <Button type="button" variant="ghost" aria-label={`${label}: ${t('useLink')}`} onClick={() => setLinking(true)}>
                                        <Link2 size={16} aria-hidden />{t('useLink')}
                                    </Button>
                                )}
                                <span className="text-xs text-muted-foreground">{t(`limit.${kind}`, { max })}</span>
                            </div>
                            {link && linking && (
                                <div className="grid gap-1">
                                    <Input type="url" inputMode="url" placeholder="https://drive.google.com/…" aria-label={t('linkOf', { label })} {...aria}
                                        value={value.link ?? ''} onChange={e => onChange({ link: e.target.value })} />
                                    <p className="text-xs text-muted-foreground">{t('linkHint')}</p>
                                </div>
                            )}
                        </>
                    )}
                    {failed && !sending && (
                        <div className="grid gap-2">
                            <ErrorNote error={failed.error} />
                            {failed.file && (
                                <Button type="button" variant="outline" size="sm" className="justify-self-start" onClick={() => upload(failed.file!)}>{t('again')}</Button>
                            )}
                        </div>
                    )}
                </div>
            )}
        </Field>
    );
}

/** A file or link as its reader sees it. */
export function MaterialLink({ value, files, deleted }: { value: Material; files: Record<string, SuggestionFile>; deleted: boolean }) {
    const t = useTranslations('Suggest.file');
    const file = value.file ? files[value.file] : undefined;
    if (value.file && !file) return <p className="text-sm text-muted-foreground">{t(deleted ? 'deleted' : 'missing')}</p>;
    if (file) {
        return (
            <div>
                <a href={suggestionApi.fileUrl(file.id)} target="_blank" rel="noopener noreferrer"
                    className="inline-flex min-h-10 items-center gap-2 text-sm font-medium text-primary underline underline-offset-4 [overflow-wrap:anywhere] sm:min-h-0">
                    <Paperclip size={16} aria-hidden className="shrink-0" />{file.name} ({formatSize(file.size)})
                </a>
                <FileReport file={file} />
            </div>
        );
    }
    if (!value.link) return null;
    return (
        <a href={value.link} target="_blank" rel="noopener noreferrer nofollow"
            className="inline-flex min-h-10 items-center gap-2 text-sm font-medium text-primary underline underline-offset-4 [overflow-wrap:anywhere] sm:min-h-0">
            <ExternalLink size={16} aria-hidden className="shrink-0" />{value.link}
        </a>
    );
}
