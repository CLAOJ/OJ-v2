'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { adminProblemDataApi } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';
import { Check, Trash2, Eye, Upload, Loader2 } from 'lucide-react';

/** The statement as a PDF: stored at once, apart from the form it stands in. */
export function PdfTab({ code, pdfUrl }: { code: string; pdfUrl: string }) {
    const t = useTranslations('Admin.problemData');
    const confirm = useConfirm();
    const queryClient = useQueryClient();

    const [selectedFile, setSelectedFile] = useState<File | null>(null);
    const [isUploading, setIsUploading] = useState(false);

    const uploadMutation = useMutation({
        mutationFn: async (file: File) => {
            setIsUploading(true);
            const res = await adminProblemDataApi.uploadPdf(code, file);
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code] });
            setSelectedFile(null);
            toast.success(t('pdfUploadSuccess'));
        },
        onError: (err: Error) => {
            toast.error(apiErrorMessage(err, t('pdfUploadError')));
        },
        onSettled: () => {
            setIsUploading(false);
        }
    });

    const deleteMutation = useMutation({
        mutationFn: () => adminProblemDataApi.deletePdf(code),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code] });
            toast.success(t('pdfDeleteSuccess'));
        },
        onError: (err: Error) => {
            toast.error(apiErrorMessage(err, t('pdfDeleteError')));
        }
    });

    const handleUpload = () => {
        if (!selectedFile) return;
        uploadMutation.mutate(selectedFile);
    };

    const hasPdf = !!pdfUrl;

    return (
        <div className="space-y-4">
            <div>
                {hasPdf ? (
                    <div className="space-y-4">
                        <div className="p-4 bg-success/10  border border-success/30  rounded-lg">
                            <div className="flex items-center gap-2 text-success ">
                                <Check size={18} />
                                <span className="font-medium">{t('pdfConfigured')}</span>
                            </div>
                            <p className="text-sm mt-2 text-success ">
                                {t('pdfCurrentFile', { file: pdfUrl })}
                            </p>
                        </div>

                        <div className="flex gap-4">
                            <a
                                href={`/api/problem/${code}/pdf`}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="px-4 py-2 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors inline-flex items-center gap-2"
                            >
                                <Eye size={16} />
                                {t('pdfView')}
                            </a>
                            <button
                                type="button"
                                onClick={async () => { if (await confirm(t('deleteFileConfirm'), { variant: 'danger' })) deleteMutation.mutate(); }}
                                disabled={deleteMutation.isPending}
                                className="px-4 py-2 bg-destructive text-destructive-foreground rounded-lg hover:bg-destructive/90 transition-colors disabled:opacity-50 inline-flex items-center gap-2"
                            >
                                <Trash2 size={16} />
                                {deleteMutation.isPending ? t('pdfDeleting') : t('pdfDelete')}
                            </button>
                        </div>
                    </div>
                ) : (
                    <div className="space-y-4">
                        <div className="p-4 bg-warning/10  border border-warning/30  rounded-lg">
                            <p className="text-warning ">
                                {t('pdfNotConfigured')}
                            </p>
                        </div>

                        <div className="flex flex-wrap items-center gap-4">
                            <input
                                type="file"
                                aria-label={t('pdfUploadTitle')}
                                accept=".pdf"
                                onChange={(e) => setSelectedFile(e.target.files?.[0] || null)}
                                className="block min-w-0 flex-1 basis-56 text-base sm:text-sm text-muted-foreground file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-sm file:font-semibold file:bg-primary/10 file:text-primary hover:file:bg-primary/20"
                            />
                            <button
                                type="button"
                                onClick={handleUpload}
                                disabled={!selectedFile || isUploading}
                                className="px-6 py-2 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 inline-flex items-center gap-2"
                            >
                                {isUploading ? (
                                    <Loader2 size={16} className="animate-spin" />
                                ) : (
                                    <Upload size={16} />
                                )}
                                {isUploading ? t('pdfUploading') : t('pdfUpload')}
                            </button>
                        </div>
                    </div>
                )}
            </div>
        </div>
    );
}
