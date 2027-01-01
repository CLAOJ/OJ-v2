'use client';

import { useTheme } from 'next-themes';
import { useTranslations } from 'next-intl';
import Logo from '@/components/navbar/Logo';
import { AcceptedLabel } from '@/components/submission/AcceptedLabel';
import { Badge } from '@/components/ui/Badge';
import { SEASONS, seasonImage, type Greeting, type Season } from '@/lib/season';
import { cn } from '@/lib/utils';

/** A piece of the site in the theme's own colours, whatever the site shows now. */
export function ThemePreview({ season, greeting }: { season: Season; greeting: Greeting }) {
    const texts = [greeting.vi.trim(), greeting.en.trim()].filter(Boolean);
    const t = useTranslations('Admin.siteTheme');
    const { resolvedTheme } = useTheme();
    return (
        <div data-season={season} className={cn(resolvedTheme, 'overflow-hidden rounded-md border bg-background text-foreground')} aria-hidden="true">
            <div className="site-nav relative flex h-14 items-center border-b bg-card px-5">
                <Logo season={season} />
            </div>
            <div className="flex items-center gap-3 p-3 text-sm">
                <span className="rounded bg-primary px-2 py-1 font-medium text-primary-foreground">{t('previewButton')}</span>
                <span className="font-medium text-accent">{t('previewAccent')}</span>
                <span className="ml-auto flex gap-1.5">
                    {SEASONS[season].falling.map((image) => <img key={image} src={seasonImage(image)} alt="" className="size-5" />)}
                </span>
            </div>
            <div className="flex flex-col items-start gap-1.5 px-3 pb-3">
                {(texts.length > 0 ? texts : [null]).map((text, i) => (
                    <Badge key={i} variant="success" className="px-2.5 py-1 text-sm font-medium">
                        <AcceptedLabel greeting={text ? { season, text } : null} />
                    </Badge>
                ))}
            </div>
        </div>
    );
}
