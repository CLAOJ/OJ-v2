import { useTranslations } from 'next-intl';
import { Badge } from '@/components/ui/Badge';

/** What to know about a contest before entering it. */
export function ModeBadges({ contest, className }: { contest: { strict?: boolean; delayed_results?: boolean }; className?: string }) {
    const t = useTranslations('Contest');
    return (
        <>
            {contest.strict && <Badge variant="outline" className={className} title={t('strictHint')}>{t('strict')}</Badge>}
            {contest.delayed_results && <Badge variant="outline" className={className} title={t('delayedHint')}>{t('delayed')}</Badge>}
        </>
    );
}
