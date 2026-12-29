import { useTranslations } from 'next-intl';
import { EyeOff, KeyRound, Lock } from 'lucide-react';

/** Who can enter or find a contest, when that is not everyone. */
export function AccessIcons({ contest, size = 14 }: {
    contest: { has_access_code?: boolean; is_private?: boolean; is_organization_private?: boolean; unlisted?: boolean };
    size?: number;
}) {
    const t = useTranslations('Contest');
    const marks = [
        { show: contest.has_access_code, Icon: KeyRound, label: t('needsCode') },
        { show: contest.is_private || contest.is_organization_private, Icon: Lock, label: t('private') },
        { show: contest.unlisted, Icon: EyeOff, label: t('unlisted') },
    ].filter(m => m.show);
    return marks.map(({ Icon, label }) => (
        <span key={label} role="img" aria-label={label} title={label} className="inline-flex shrink-0 text-muted-foreground">
            <Icon size={size} aria-hidden />
        </span>
    ));
}
