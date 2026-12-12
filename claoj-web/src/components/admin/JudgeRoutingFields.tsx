'use client';

import { useTranslations } from 'next-intl';
import { EntityPicker, EntityOption } from './EntityPicker';
import { searchContests } from '@/lib/adminSearch';

export interface JudgeRouting {
    normal: boolean;
    contest: boolean;
    new_contests: boolean;
    contest_ids: number[];
}

/** The request fields for a routing value: unticking "contest" clears it. */
export function judgeRoutingPayload(r: JudgeRouting) {
    return {
        normal: r.normal,
        new_contests: r.contest && r.new_contests,
        contest_ids: r.contest ? r.contest_ids : [],
    };
}

interface Props {
    idPrefix: string;
    value: JudgeRouting;
    onChange: (next: JudgeRouting) => void;
    initialContests?: EntityOption[];
}

/** Which work a judge takes: normal submissions and/or dedicated contests. */
export function JudgeRoutingFields({ idPrefix, value, onChange, initialContests }: Props) {
    const t = useTranslations('Admin');
    const set = (change: Partial<JudgeRouting>) => onChange({ ...value, ...change });
    const box = 'mt-0.5 h-4 w-4 rounded border-input accent-primary';
    return (
        <fieldset className="space-y-3">
            <legend className="text-sm font-medium text-muted-foreground mb-2">{t('judgeDetail.routingTitle')}</legend>
            <label htmlFor={`${idPrefix}-normal`} className="flex min-h-10 items-start gap-2 text-sm sm:min-h-0">
                <input id={`${idPrefix}-normal`} type="checkbox" className={box}
                    checked={value.normal} onChange={e => set({ normal: e.target.checked })} />
                <span>
                    <span className="font-medium">{t('judgeDetail.routingNormal')}</span>
                    <span className="block text-xs text-muted-foreground">{t('judgeDetail.routingNormalHint')}</span>
                </span>
            </label>
            <label htmlFor={`${idPrefix}-contest`} className="flex min-h-10 items-start gap-2 text-sm sm:min-h-0">
                <input id={`${idPrefix}-contest`} type="checkbox" className={box}
                    checked={value.contest} onChange={e => set({ contest: e.target.checked })} />
                <span>
                    <span className="font-medium">{t('judgeDetail.routingContest')}</span>
                    <span className="block text-xs text-muted-foreground">{t('judgeDetail.routingContestHint')}</span>
                </span>
            </label>
            {value.contest && (
                <div className="ml-6 space-y-3">
                    <EntityPicker
                        id={`${idPrefix}-contests`}
                        label={t('judgeDetail.routingContestsLabel')}
                        value={value.contest_ids}
                        onChange={ids => set({ contest_ids: ids })}
                        search={searchContests}
                        queryKey="contests"
                        initialOptions={initialContests}
                        placeholder={t('judgeDetail.routingContestsPlaceholder')}
                    />
                    <label htmlFor={`${idPrefix}-new-contests`} className="flex min-h-10 items-start gap-2 text-sm sm:min-h-0">
                        <input id={`${idPrefix}-new-contests`} type="checkbox" className={box}
                            checked={value.new_contests} onChange={e => set({ new_contests: e.target.checked })} />
                        <span className="font-medium">{t('judgeDetail.routingNewContests')}</span>
                    </label>
                </div>
            )}
            {!value.normal && !(value.contest && (value.contest_ids.length > 0 || value.new_contests)) && (
                <p role="status" className="text-xs text-amber-600 dark:text-amber-400">{t('judgeDetail.routingIdle')}</p>
            )}
        </fieldset>
    );
}
