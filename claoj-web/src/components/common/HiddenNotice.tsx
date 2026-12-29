import { EyeOff } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/navigation';

/** Tells an editor that nobody else can see this page yet, and where to change that. */
export function HiddenNotice({ kind, canEdit, visible, editHref }: {
    kind: 'problem' | 'contest';
    canEdit?: boolean;
    /** Unknown from an API that does not say; then there is nothing to tell. */
    visible?: boolean;
    editHref: string;
}) {
    const t = useTranslations('HiddenNotice');
    if (!canEdit || visible !== false) return null;
    return (
        <p className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md border border-warning/40 bg-warning/10 px-4 py-2.5 text-sm">
            <EyeOff size={16} className="shrink-0 text-warning" aria-hidden />
            <span className="min-w-0 flex-1 basis-60">{t(kind)}</span>
            <Link href={editHref} className="font-medium text-primary underline underline-offset-4 max-sm:py-2">{t('edit')}</Link>
        </p>
    );
}
