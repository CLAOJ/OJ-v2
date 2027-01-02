'use client';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { adminProblemDataApi, adminErrorMessage } from '@/lib/adminApi';
import { problemChanged } from '@/components/admin/problem-steps/useProblemSolutions';
import { FolderOpen, FileText, Trash2, Loader2 } from 'lucide-react';
import { toast } from 'sonner';

interface FilesTabProps {
    code: string;
}

export function FilesTab({ code }: FilesTabProps) {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const queryClient = useQueryClient();

    const { data: filesData, isLoading } = useQuery({
        queryKey: ['problem-data-files', code],
        queryFn: async () => {
            const res = await adminProblemDataApi.files(code);
            return res.data.files;
        }
    });

    const deleteFileMutation = useMutation({
        mutationFn: (path: string) =>
            adminProblemDataApi.deleteFile(code, path),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['problem-data-files', code] });
            problemChanged(queryClient, code);
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('problemData.fileDeleteFailed'))),
    });

    if (isLoading) {
        return (
            <div className="flex items-center justify-center py-12">
                <Loader2 size={32} className="animate-spin text-muted-foreground" />
            </div>
        );
    }

    return (
        <div className="border rounded-xl overflow-hidden">
            <div className="bg-muted/30 px-4 py-3 border-b font-medium flex items-center gap-2">
                <FolderOpen size={18} />
                {t('problemData.filesTitle')}
            </div>
            <div className="divide-y">
                {filesData?.map((file) => (
                    <div key={file.path} className="flex items-center gap-4 p-4 hover:bg-muted/30 transition-colors">
                        <div className="w-10 h-10 shrink-0 rounded-lg bg-primary/10 flex items-center justify-center">
                            {file.is_dir ? (
                                <FolderOpen size={20} className="text-primary" />
                            ) : (
                                <FileText size={20} className="text-primary" />
                            )}
                        </div>
                        <div className="min-w-0 flex-1 break-all">
                            <div className="font-medium">{file.name}</div>
                            <div className="text-sm text-muted-foreground">{file.path}</div>
                        </div>
                        {!file.is_dir && (
                            <button
                                type="button"
                                onClick={async () => {
                                    if (await confirm(t('problemData.deleteFileConfirm'), { variant: 'danger' })) {
                                        deleteFileMutation.mutate(file.path);
                                    }
                                }}
                                disabled={deleteFileMutation.isPending}
                                aria-label={`${t('common.delete')} ${file.name}`}
                                className="p-1.5 min-h-10 min-w-10 sm:min-h-0 sm:min-w-0 max-sm:inline-flex max-sm:items-center max-sm:justify-center hover:bg-destructive/10 rounded-lg transition-colors text-destructive"
                            >
                                <Trash2 size={18} />
                            </button>
                        )}
                    </div>
                ))}
                {filesData?.length === 0 && (
                    <div className="p-8 text-center text-muted-foreground">
                        <FolderOpen size={48} className="mx-auto mb-4 opacity-50" />
                        <p className="font-medium">{t('problemData.noFilesFound')}</p>
                        <p className="text-sm mt-1">{t('problemData.noFilesHint')}</p>
                    </div>
                )}
            </div>
        </div>
    );
}
