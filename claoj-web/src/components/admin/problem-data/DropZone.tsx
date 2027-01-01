'use client';

import { useEffect, useState, type DragEvent } from 'react';
import { useTranslations } from 'next-intl';
import { Upload } from 'lucide-react';
import { toast } from 'sonner';
import { cn } from '@/lib/utils';

const KINDS = ['.zip', '.in', '.inp', '.out', '.ans'];

/** Takes the files of tests, picked or dropped. */
export function DropZone({ onFiles, disabled }: { onFiles: (files: File[]) => void; disabled?: boolean }) {
    const t = useTranslations('Admin.problemData');
    const [over, setOver] = useState(false);

    // A file dropped beside the box would open in place of this page.
    useEffect(() => {
        const stay = (e: Event) => e.preventDefault();
        window.addEventListener('dragover', stay);
        window.addEventListener('drop', stay);
        return () => {
            window.removeEventListener('dragover', stay);
            window.removeEventListener('drop', stay);
        };
    }, []);

    const take = (list: FileList | null) => {
        const files = Array.from(list ?? []);
        if (disabled || files.length === 0) return;
        const other = files.find(f => !KINDS.some(kind => f.name.toLowerCase().endsWith(kind)));
        if (other) {
            toast.error(t('dropKinds', { name: other.name, kinds: KINDS.join(', ') }));
            return;
        }
        onFiles(files);
    };
    const onDrop = (e: DragEvent) => {
        e.preventDefault();
        setOver(false);
        take(e.dataTransfer.files);
    };

    return (
        <label
            onDragOver={(e) => { e.preventDefault(); setOver(!disabled); }}
            onDragLeave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setOver(false); }}
            onDrop={onDrop}
            className={cn(
                'flex cursor-pointer flex-col items-center gap-2 rounded-lg border-2 border-dashed p-8 text-center transition-colors focus-within:ring-2 focus-within:ring-ring',
                over && 'border-primary bg-primary/10',
                disabled && 'cursor-not-allowed opacity-50'
            )}
        >
            <input
                type="file"
                multiple
                accept={KINDS.join(',')}
                disabled={disabled}
                onChange={(e) => {
                    take(e.target.files);
                    e.target.value = ''; // let the same files be picked again
                }}
                className="sr-only"
            />
            <Upload size={48} aria-hidden className={over ? 'text-primary' : 'text-muted-foreground'} />
            <span className="text-sm text-muted-foreground">{t(over ? 'dropNow' : 'dragDropHint')}</span>
            <span className="text-xs text-muted-foreground">{KINDS.join(', ')}</span>
        </label>
    );
}
