'use client';

import { useId, useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { Copy } from 'lucide-react';
import { adminProblemApi } from '@/lib/adminApi';
import { problemRefusal } from '@/lib/problemRefusal';
import { FieldError, errorProps } from '@/components/admin/FormErrorList';
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { Button } from '@/components/ui/Button';
import { useRouter } from '@/navigation';

interface CloneProblemModalProps {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    problemCode: string;
    problemName: string;
    onSuccess?: (problem: { id: number; code: string; name: string }) => void;
}

/** v1 CloneProblem: a copy of the problem under a new code. */
export function CloneProblemModal({ open, onOpenChange, problemCode, problemName, onSuccess }: CloneProblemModalProps) {
    const codeFieldId = useId();
    const nameFieldId = useId();
    const titleId = useId();
    const t = useTranslations('Admin');
    const tForm = useTranslations('Admin.problemForm');
    const [newCode, setNewCode] = useState('');
    const [newName, setNewName] = useState('');
    const [copyData, setCopyData] = useState(false);
    const [copyAuthors, setCopyAuthors] = useState(true);
    const [copySettings, setCopySettings] = useState(true);

    const cloneMutation = useMutation({
        mutationFn: () => adminProblemApi.clone(problemCode, {
            new_code: newCode,
            new_name: newName,
            copy_data: copyData,
            copy_authors: copyAuthors,
            copy_settings: copySettings,
        }),
        onSuccess: (data) => {
            onSuccess?.(data.data.new_problem);
            onOpenChange(false);
            setNewCode('');
            setNewName('');
            alert(t('problems.cloneSuccess', { name: data.data.new_problem.name, code: data.data.new_problem.code }));
        },
    });

    const refusal = cloneMutation.error ? problemRefusal(cloneMutation.error, tForm, t('problems.cloneError')) : undefined;
    const codeError = refusal?.field === 'code' ? refusal.message : undefined;
    const nameError = refusal?.field === 'name' ? refusal.message : undefined;

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        cloneMutation.mutate();
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange} className="max-w-md">
            <DialogHeader>
                <div>
                    <DialogTitle id={titleId}>{t('problems.cloneModalTitle')}</DialogTitle>
                    <DialogDescription>
                        {t('problems.cloneModalSubtitle', { name: problemName })}
                    </DialogDescription>
                </div>
                <DialogClose ariaLabel={t('common.close')} />
            </DialogHeader>

            <form onSubmit={handleSubmit}>
                <DialogContent>
                    <div className="space-y-4">
                        <div>
                            <label htmlFor={codeFieldId} className="block text-sm font-medium mb-2">{t('problems.newCodeLabel')}</label>
                            <input
                                id={codeFieldId}
                                type="text"
                                value={newCode}
                                onChange={(e) => { setNewCode(e.target.value); cloneMutation.reset(); }}
                                {...errorProps(codeFieldId, codeError)}
                                placeholder={t('problems.newCodePlaceholder')}
                                className="w-full px-4 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                                data-dialog-initial-focus
                                required
                            />
                            <FieldError id={codeFieldId} message={codeError} />
                        </div>

                        <div>
                            <label htmlFor={nameFieldId} className="block text-sm font-medium mb-2">{t('problems.newNameLabel')}</label>
                            <input
                                id={nameFieldId}
                                type="text"
                                value={newName}
                                onChange={(e) => { setNewName(e.target.value); cloneMutation.reset(); }}
                                {...errorProps(nameFieldId, nameError)}
                                placeholder={t('problems.newNamePlaceholder')}
                                className="w-full px-4 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                                required
                            />
                            <FieldError id={nameFieldId} message={nameError} />
                        </div>

                        <div className="space-y-2">
                            <label className="flex min-h-10 items-center gap-2 cursor-pointer sm:min-h-0">
                                <input
                                    type="checkbox"
                                    checked={copyAuthors}
                                    onChange={(e) => setCopyAuthors(e.target.checked)}
                                    className="rounded"
                                />
                                <span className="text-sm">{t('problems.copyAuthorsLabel')}</span>
                            </label>

                            <label className="flex min-h-10 items-center gap-2 cursor-pointer sm:min-h-0">
                                <input
                                    type="checkbox"
                                    checked={copySettings}
                                    onChange={(e) => setCopySettings(e.target.checked)}
                                    className="rounded"
                                />
                                <span className="text-sm">{t('problems.copySettingsLabel')}</span>
                            </label>

                            <label className="flex min-h-10 items-center gap-2 cursor-pointer sm:min-h-0">
                                <input
                                    type="checkbox"
                                    checked={copyData}
                                    onChange={(e) => setCopyData(e.target.checked)}
                                    className="rounded"
                                />
                                <span className="text-sm">{t('problems.copyDataLabel')}</span>
                            </label>
                        </div>
                        {refusal && !refusal.field && <p role="alert" className="text-sm text-destructive">{refusal.message}</p>}
                    </div>
                </DialogContent>

                <DialogFooter>
                    <button
                        type="button"
                        onClick={() => onOpenChange(false)}
                        className="min-h-10 flex-none px-4 rounded-lg bg-muted hover:bg-muted/80 transition-colors font-medium inline-flex items-center justify-center sm:h-10 sm:flex-1"
                    >
                        {t('common.cancel')}
                    </button>
                    <button
                        type="submit"
                        disabled={cloneMutation.isPending}
                        className="min-h-10 flex-none px-4 rounded-lg bg-primary text-primary-foreground hover:bg-primary/90 transition-colors font-medium disabled:opacity-50 inline-flex items-center justify-center sm:h-10 sm:flex-1"
                    >
                        {cloneMutation.isPending ? t('common.cloning') : t('problems.cloneModalTitle')}
                    </button>
                </DialogFooter>
            </form>
        </Dialog>
    );
}

/** A toolbar button that opens the clone dialog and lands on the new copy. */
export function CloneProblemButton({ code, name }: { code: string; name: string }) {
    const t = useTranslations('Admin');
    const router = useRouter();
    const [open, setOpen] = useState(false);

    return (
        <>
            <Button variant="outline" onClick={() => setOpen(true)}>
                <Copy size={16} />
                {t('problems.cloneModalTitle')}
            </Button>
            <CloneProblemModal
                open={open}
                onOpenChange={setOpen}
                problemCode={code}
                problemName={name}
                onSuccess={(problem) => router.push(`/admin/problems/${problem.code}/edit`)}
            />
        </>
    );
}