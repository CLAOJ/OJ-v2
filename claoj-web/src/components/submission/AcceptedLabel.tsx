import { useTranslations } from 'next-intl';
import { CheckCircle2 } from 'lucide-react';
import { SEASONS, seasonImage, type SeasonGreeting } from '@/lib/season';

/**
 * What the badge of an accepted submission says. With a greeting both labels are in the
 * page, and globals.css shows the one that fits the look the reader chose, as with the
 * colours of the theme.
 */
export function AcceptedLabel({ greeting }: { greeting?: SeasonGreeting | null }) {
    const t = useTranslations('Submissions');
    const usual = t('status.AC');
    return (
        <>
            <span className={greeting ? 'season-off' : undefined}>
                <span className="flex items-center gap-1.5">
                    <CheckCircle2 size={20} aria-hidden />
                    {usual}
                </span>
            </span>
            {greeting && (
                <span className="season-on">
                    <span className="flex items-center gap-1.5" title={usual}>
                        <img src={seasonImage(SEASONS[greeting.season].logo[0].image)} alt="" className="size-5 shrink-0 object-contain" />
                        <span className="sr-only">{usual}: </span>
                        <span className="min-w-0 [overflow-wrap:anywhere]">
                            {greeting.text} <span aria-hidden>(AC)</span>
                        </span>
                    </span>
                </span>
            )}
        </>
    );
}
