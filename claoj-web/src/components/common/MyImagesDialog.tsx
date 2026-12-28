'use client';

import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { Trash2 } from 'lucide-react';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogClose, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { apiErrorMessage } from '@/lib/api';
import { userImageApi, type UserImage } from '@/lib/imageUpload';

interface MyImagesDialogProps {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    onInsert: (image: UserImage) => void;
}

/** The images the signed-in user has uploaded: put one in again, or delete it. */
export function MyImagesDialog({ open, onOpenChange, onInsert }: MyImagesDialogProps) {
    const t = useTranslations('MyImages');
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogHeader>
                <DialogTitle>{t('title')}</DialogTitle>
                <DialogClose />
            </DialogHeader>
            <DialogContent className="max-w-3xl">
                <ImageGrid onInsert={(image) => { onOpenChange(false); onInsert(image); }} />
            </DialogContent>
        </Dialog>
    );
}

function ImageGrid({ onInsert }: { onInsert: (image: UserImage) => void }) {
    const t = useTranslations('MyImages');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { data, isPending, isError, refetch, hasNextPage, fetchNextPage, isFetchingNextPage } = useInfiniteQuery({
        queryKey: ['user-images'],
        queryFn: ({ pageParam }) => userImageApi.list(pageParam),
        initialPageParam: 1,
        getNextPageParam: (last) => (last.page * last.page_size < last.total ? last.page + 1 : undefined),
        // An image uploaded a moment ago must be there when the dialog opens.
        staleTime: 0,
    });
    const remove = useMutation({
        mutationFn: (id: number) => userImageApi.remove(id),
        onSuccess: () => {
            toast.success(t('deleted'));
            return queryClient.invalidateQueries({ queryKey: ['user-images'] });
        },
        onError: (err: { response?: { status?: number } }) =>
            toast.error(err.response?.status === 409 ? t('inUse') : apiErrorMessage(err, t('deleteFailed'))),
    });

    if (isPending) return <LoadingSpinner />;
    if (isError) {
        return (
            <div className="space-y-3 text-sm">
                <p>{t('loadFailed')}</p>
                <Button type="button" variant="outline" size="sm" onClick={() => refetch()}>{t('retry')}</Button>
            </div>
        );
    }

    const images = data.pages.flatMap((page) => page.images);
    if (images.length === 0) return <p className="text-sm text-muted-foreground">{t('empty')}</p>;

    return (
        <div className="space-y-4">
            <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                {images.map((image) => (
                    <li key={image.id} className="flex min-w-0 flex-col gap-2 rounded-md border p-2">
                        {/* White, as most figures are drawn in black on nothing. */}
                        {/* eslint-disable-next-line @next/next/no-img-element */}
                        <img src={image.url} alt={image.name} loading="lazy" className="h-28 w-full rounded bg-white object-contain" />
                        <span className="truncate text-xs" title={image.name}>{image.name || t('unnamed')}</span>
                        <span className="truncate text-xs text-muted-foreground" title={image.used_in.join(', ')}>
                            {image.used_in.length > 0 ? t('usedIn', { codes: image.used_in.join(', ') }) : t('notUsed')}
                        </span>
                        <div className="mt-auto flex items-center justify-between gap-2">
                            <Button type="button" variant="outline" size="sm" onClick={() => onInsert(image)}>{t('insert')}</Button>
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                aria-label={t('deleteLabel', { name: image.name || t('unnamed') })}
                                title={image.used_in.length > 0 ? t('inUse') : t('delete')}
                                disabled={remove.isPending || image.used_in.length > 0}
                                onClick={async () => {
                                    if (await confirm(t('deleteConfirm'), { variant: 'danger', confirmText: t('delete') })) remove.mutate(image.id);
                                }}
                            >
                                <Trash2 size={16} />
                            </Button>
                        </div>
                    </li>
                ))}
            </ul>
            {hasNextPage && (
                <Button type="button" variant="outline" size="sm" loading={isFetchingNextPage} onClick={() => fetchNextPage()}>
                    {t('more')}
                </Button>
            )}
        </div>
    );
}
