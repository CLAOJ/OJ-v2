'use client';

import { useState } from 'react';
import dynamic from 'next/dynamic';
import { useTranslations } from 'next-intl';
import { ArrowUpRight, FileText, RefreshCw, X } from 'lucide-react';
import { problemPdfApi } from '@/lib/api';
import { formatSize } from '@/lib/suggestions';
import { DropZone } from '../problem-data/DropZone';
import { FieldError } from '../FormErrorList';

const PdfStatementViewer = dynamic(() => import('@/components/ui/PdfStatementViewer'), { ssr: false });

/** As the server allows (claoj/storage). */
const MAX_PDF_MB = 20;
const buttonClass = 'inline-flex min-h-10 max-sm:min-h-11 cursor-pointer items-center gap-2 rounded-lg border px-3 text-sm font-medium hover:bg-muted focus-within:ring-2 focus-within:ring-ring';

/** The PDF of a statement: the stored one or one that was chosen, which goes with the rest of the form. */
export function PdfField({ shown, code, stored, file, onFile, error }: {
    /** The stored one is read only then. */
    shown: boolean;
    /** Of the stored problem; a new one has none. */
    code?: string;
    stored?: string;
    file: File | null;
    onFile: (file: File | null) => void;
    error?: string;
}) {
    const t = useTranslations('Admin.problemForm.pdf');
    const [refused, setRefused] = useState('');
    const [pages, setPages] = useState<{ file: File; count: number } | null>(null);

    const take = async (chosen?: File) => {
        if (!chosen) return;
        setRefused('');
        if (chosen.size > MAX_PDF_MB << 20) return setRefused(t('tooLarge', { name: chosen.name, max: MAX_PDF_MB }));
        // The name proves nothing, and some computers do not tell the type.
        if (await chosen.slice(0, 5).text().catch(() => '') !== '%PDF-') return setRefused(t('notPdf', { name: chosen.name }));
        onFile(new File([chosen], chosen.name, { type: 'application/pdf' }));
    };
    const message = refused || error;
    const replace = (
        <label className={buttonClass}>
            <input type="file" accept=".pdf,application/pdf" className="sr-only" onChange={e => { void take(e.target.files?.[0]); e.target.value = ''; }} />
            <RefreshCw size={16} aria-hidden />{t('replace')}
        </label>
    );

    return (
        <div className="space-y-3">
            {file || stored ? (
                <div id="problem-pdf" tabIndex={-1} className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-lg border p-3">
                    <FileText size={24} aria-hidden className="shrink-0 text-primary" />
                    <div className="min-w-0 flex-1 basis-44 text-sm">
                        <p className="font-medium [overflow-wrap:anywhere]">{file ? file.name : t('current')}</p>
                        <p className="text-muted-foreground">
                            {file ? [formatSize(file.size), pages?.file === file && t('pages', { count: pages.count }), t('unsent')].filter(Boolean).join(' · ') : t('seen')}
                        </p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        {replace}
                        {file ? (
                            <button type="button" className={buttonClass} onClick={() => { setRefused(''); onFile(null); }}><X size={16} aria-hidden />{t('drop')}</button>
                        ) : code && (
                            <a className={buttonClass} href={problemPdfApi.getPdfUrl(code)} target="_blank" rel="noopener noreferrer"><ArrowUpRight size={16} aria-hidden />{t('open')}</a>
                        )}
                    </div>
                </div>
            ) : (
                <DropZone id="problem-pdf" kinds={['.pdf']} single hint={t('choose', { max: MAX_PDF_MB })} describedBy={message ? 'problem-pdf-error' : undefined} onFiles={files => void take(files[0])} />
            )}
            <FieldError id="problem-pdf" message={message} />
            {file ? <PdfStatementViewer key="new" code="" file={file} onPages={count => setPages({ file, count })} />
                : stored && code && shown ? <PdfStatementViewer key={stored} code={code} /> : null}
        </div>
    );
}
