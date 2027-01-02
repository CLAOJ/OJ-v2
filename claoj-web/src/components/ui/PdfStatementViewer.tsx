'use client';

import { useEffect, useMemo, useRef, useState } from 'react';
import { Document, Page } from 'react-pdf';
import { useTranslations } from 'next-intl';
import { Loader2, FileText, Download, ArrowUpRight, ZoomIn, ZoomOut } from 'lucide-react';
import api, { problemPdfApi } from '@/lib/api';
import '@/components/ui/pdfSetup';

interface PdfStatementViewerProps {
    code: string;
    /** Another PDF to show instead of the statement of `code`: its API path and full address. */
    path?: string;
    fileUrl?: string;
    /** A PDF on this computer to show instead. */
    file?: File;
    onPages?: (count: number) => void;
    // 'inline' (default): sits in the page flow, scroll area capped at 80vh.
    // 'modal': fills its parent's height and scrolls internally (the parent must
    // establish a height, e.g. h-full inside a fixed-size modal).
    variant?: 'inline' | 'modal';
}

export default function PdfStatementViewer({ code, path = `/problem/${code}/pdf`, fileUrl, file: chosen, onPages, variant = 'inline' }: PdfStatementViewerProps) {
    const t = useTranslations('Problems');
    const [objectUrl, setObjectUrl] = useState<string | null>(null);
    const [status, setStatus] = useState<'loading' | 'error' | 'ready'>('loading');
    const [numPages, setNumPages] = useState(0);
    const [zoom, setZoom] = useState(1);
    const [width, setWidth] = useState(0);
    const containerRef = useRef<HTMLDivElement>(null);

    const downloadUrl = fileUrl ?? problemPdfApi.getPdfUrl(code);

    // Another problem: start over (adjusted during render, before the fetch effect).
    const source = chosen ?? path;
    const [pdfFor, setPdfFor] = useState<File | string>(source);
    if (pdfFor !== source) {
        setPdfFor(source);
        setStatus('loading');
        setNumPages(0);
        setObjectUrl(null);
    }

    // Fetch through the authenticated axios client (cookie session + CSRF/refresh
    // interceptors); the backend enforces CanViewProblem.
    useEffect(() => {
        if (chosen) return;
        let created: string | null = null;
        let cancelled = false;
        api.get(path, { params: { url: 1 }, responseType: 'blob' })
            .then(async (res) => {
                let blob = res.data as Blob;
                if (blob.type.includes('json')) {
                    const { url } = JSON.parse(await blob.text()) as { url: string };
                    const r = await fetch(url);
                    if (!r.ok) throw new Error(`pdf ${r.status}`);
                    blob = await r.blob();
                }
                if (cancelled) return;
                created = URL.createObjectURL(blob);
                setObjectUrl(created);
            })
            .catch(() => {
                if (!cancelled) setStatus('error');
            });
        return () => {
            cancelled = true;
            if (created) URL.revokeObjectURL(created);
        };
    }, [path, chosen]);

    // Measure container width so pages fit; re-measure on window resize.
    useEffect(() => {
        // 0 while it is hidden.
        const measure = () => setWidth(was => containerRef.current?.clientWidth || was);
        measure();
        window.addEventListener('resize', measure);
        return () => window.removeEventListener('resize', measure);
    }, []);

    const file = useMemo(() => chosen ?? (objectUrl ? { url: objectUrl } : null), [chosen, objectUrl]);
    const pageWidth = width > 0 ? Math.max(200, (width - 32) * zoom) : undefined;

    if (status === 'error' && chosen) return <p role="status" className="rounded-md border bg-card p-4 text-sm text-muted-foreground">{t('pdfViewer.noPreview')}</p>;
    if (status === 'error') {
        return (
            <div className="bg-card border rounded-md shadow-sm">
                <div className="flex flex-col items-center justify-center gap-4 p-4 text-center">
                    <FileText size={40} className="text-destructive" />
                    <p className="text-sm text-muted-foreground">{t('pdfViewer.error')}</p>
                    <div className="flex items-center gap-2">
                        <a href={downloadUrl} download className="flex items-center gap-2 px-4 py-2 bg-primary text-primary-foreground rounded-lg font-medium text-sm">
                            <Download size={16} /> {t('pdfViewer.download')}
                        </a>
                        <a href={downloadUrl} target="_blank" rel="noopener noreferrer" className="flex items-center gap-2 px-4 py-2 border rounded-lg font-medium text-sm">
                            <ArrowUpRight size={16} /> {t('pdfViewer.openNewTab')}
                        </a>
                    </div>
                </div>
            </div>
        );
    }

    return (
        <div className={`bg-card border rounded-md shadow-sm overflow-hidden flex flex-col ${variant === 'modal' ? 'h-full' : ''}`}>
            <div className="flex items-center justify-between gap-2 border-b p-3">
                <span className="text-xs font-medium text-muted-foreground">
                    {status === 'ready' ? t('pdfViewer.pageCount', { count: numPages }) : t('pdfViewer.loading')}
                </span>
                <div className="flex items-center gap-1">
                    <button type="button" onClick={() => setZoom((z) => Math.max(0.5, z - 0.1))} aria-label={t('pdfViewer.zoomOut')} className="p-2 rounded-lg hover:bg-muted transition-colors"><ZoomOut size={16} /></button>
                    <button type="button" onClick={() => setZoom((z) => Math.min(2.5, z + 0.1))} aria-label={t('pdfViewer.zoomIn')} className="p-2 rounded-lg hover:bg-muted transition-colors"><ZoomIn size={16} /></button>
                    {!chosen && (
                        <>
                            <a href={downloadUrl} download aria-label={t('pdfViewer.download')} className="p-2 rounded-lg hover:bg-muted transition-colors"><Download size={16} /></a>
                            <a href={downloadUrl} target="_blank" rel="noopener noreferrer" aria-label={t('pdfViewer.openNewTab')} className="p-2 rounded-lg hover:bg-muted transition-colors"><ArrowUpRight size={16} /></a>
                        </>
                    )}
                </div>
            </div>

            <div ref={containerRef} className={`overflow-auto overscroll-contain bg-muted/30 ${variant === 'modal' ? 'flex-1 min-h-0' : 'max-h-[80vh]'}`}>
                {status === 'loading' && !file && (
                    <div className="flex items-center justify-center p-10"><Loader2 className="animate-spin text-primary" size={28} /></div>
                )}
                {file && (
                    <Document
                        file={file}
                        onLoadSuccess={({ numPages: n }) => { setNumPages(n); setStatus('ready'); onPages?.(n); }}
                        onLoadError={() => setStatus('error')}
                        onPassword={chosen ? () => setStatus('error') : undefined}
                        loading={<div className="flex items-center justify-center p-10"><Loader2 className="animate-spin text-primary" size={28} /></div>}
                    >
                        <div className="flex flex-col items-center gap-4 py-4">
                            {Array.from({ length: numPages }, (_, i) => (
                                <Page key={i} pageNumber={i + 1} width={pageWidth} className="shadow-lg" />
                            ))}
                        </div>
                    </Document>
                )}
            </div>
        </div>
    );
}
