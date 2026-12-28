'use client';

import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import { SEASONS, seasonImage, type Season } from '@/lib/season';

// The navbar is dark in both modes and in every holiday theme (see `.site-nav`
// in globals.css), so the light/white logo is always the right one.
export default function Logo({ season = null }: { season?: Season | null }) {
    const t = useTranslations('Navbar');

    return (
        <span className="relative block shrink-0">
            <img
                src="/static/claoj-logo-light.png"
                alt={t('logoAlt')}
                className="h-9 2xl:h-10 w-auto max-w-none shrink-0 object-contain block"
            />
            {season && SEASONS[season].logo.map(({ image, className }, i) => (
                <img key={i} src={seasonImage(image)} alt="" className={cn('season-logo absolute max-w-none', className)} />
            ))}
        </span>
    );
}
