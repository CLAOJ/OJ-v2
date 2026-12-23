'use client';

import { useTranslations } from 'next-intl';
import type { Season } from '@/lib/season';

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
            {season === 'noel' && (
                <img src="/static/seasonal/santa-hat.svg" alt="" className="absolute -left-2.5 -top-2.5 w-8 max-w-none -rotate-12" />
            )}
            {season === 'tet' && (
                <>
                    <img src="/static/seasonal/mai.svg" alt="" className="absolute -left-2 -top-2 w-5 max-w-none" />
                    <img src="/static/seasonal/dao.svg" alt="" className="absolute -top-2 left-2 w-3.5 max-w-none" />
                    <img src="/static/seasonal/dao.svg" alt="" className="absolute -bottom-1.5 left-6 w-4 max-w-none" />
                </>
            )}
        </span>
    );
}
