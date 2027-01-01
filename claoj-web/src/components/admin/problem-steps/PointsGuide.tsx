'use client';

import { useTranslations } from 'next-intl';

/** What the points of a problem stand for. */
export function PointsGuide({ id }: { id?: string }) {
    const t = useTranslations('Admin.problemSteps.points');
    return (
        <div id={id} className="mt-2 text-xs text-muted-foreground">
            <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-0.5">
                {(['easy', 'middle', 'hard'] as const).map(level => (
                    <div key={level} className="contents">
                        <dt className="font-semibold tabular-nums">{t(`${level}Range`)}</dt>
                        <dd>{t(level)}</dd>
                    </div>
                ))}
            </dl>
            <p className="mt-1">{t('notSubtasks')}</p>
        </div>
    );
}
