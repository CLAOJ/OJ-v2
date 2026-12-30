'use client';

import { useId, useState } from 'react';
import { ChevronDown, ChevronUp, HeartHandshake } from 'lucide-react';
import { useTranslations } from 'next-intl';
import type { ContributionBreakdown as Breakdown } from '@/types';

// Also the order for equal points.
const SOURCES: [keyof Breakdown, string][] = [
    ['problems', 'contributionProblems'],
    ['contests', 'contributionContests'],
    ['editorials', 'contributionEditorials'],
    ['suggestions', 'contributionSuggestions'],
    ['exams', 'contributionExams'],
    ['tickets', 'contributionTickets'],
    ['comments', 'contributionComments'],
    ['blogs', 'contributionBlogs'],
];

const signed = (points: number) => (points < 0 ? `−${-points}` : String(points));

/** Where a user's contribution points come from; the parts add up to the total. */
export default function ContributionBreakdown({ breakdown, total }: { breakdown: Breakdown; total: number }) {
    const t = useTranslations('Users');
    const [open, setOpen] = useState(false);
    const panel = useId();
    const rows = SOURCES
        .map(([source, label]) => ({ label, ...breakdown[source] }))
        .filter((row) => row.count > 0)
        .sort((a, b) => b.points - a.points);
    const Chevron = open ? ChevronUp : ChevronDown;

    return (
        <div className="bg-card border rounded-md p-4 md:p-6 shadow-sm">
            <button
                type="button"
                onClick={() => setOpen(!open)}
                aria-expanded={open}
                aria-controls={panel}
                className="w-full flex items-center justify-between gap-3"
            >
                <span className="flex items-center gap-3 text-left">
                    <span className="p-2 rounded-xl bg-primary/10">
                        <HeartHandshake size={20} className="text-primary" />
                    </span>
                    <span>
                        <span className="block text-lg font-semibold tracking-tight">{t('contributionTitle')}</span>
                        <span className="block text-xs text-muted-foreground">{t('contributionSubtitle')}</span>
                    </span>
                </span>
                <span className="flex items-center gap-2">
                    <span className="text-2xl font-semibold text-primary">{signed(total)}</span>
                    <Chevron size={20} className="text-muted-foreground" />
                </span>
            </button>

            <div id={panel} hidden={!open} className="pt-6">
                {open && (rows.length === 0 ? (
                    <p className="text-sm text-muted-foreground">{t('contributionEmpty')}</p>
                ) : (
                    <table className="w-full text-left border-collapse text-sm">
                        <thead>
                            <tr className="bg-muted/30 border-b text-xs text-muted-foreground">
                                <th scope="col" className="px-3 py-3 font-medium">{t('contributionSource')}</th>
                                <th scope="col" className="px-3 py-3 font-medium text-right">{t('contributionCount')}</th>
                                <th scope="col" className="px-3 py-3 font-medium text-right">{t('points')}</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-muted/50">
                            {rows.map((row) => (
                                <tr key={row.label}>
                                    <td className="px-3 py-3">{t(row.label)}</td>
                                    <td className="px-3 py-3 text-right text-muted-foreground">{row.count}</td>
                                    <td className="px-3 py-3 text-right font-medium">{signed(row.points)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                ))}
            </div>
        </div>
    );
}
