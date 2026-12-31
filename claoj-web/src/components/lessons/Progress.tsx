import { useTranslations } from 'next-intl';

export default function Progress({ label, of, done, total }: { label: string; /** What tells it from other bars on the page. */ of?: string; done: number; total: number }) {
    const t = useTranslations('Learn');
    // Rounded down, so 100% always means every lesson.
    const percent = Math.floor((done * 100) / total);
    const count = t('lessonsDone', { done, total });
    return (
        <div className="space-y-2">
            <div className="flex items-baseline justify-between gap-3 tabular-nums">
                <span className="font-medium">{label}</span>
                <span className="text-sm text-muted-foreground"><span>{count}</span> · <b className="font-semibold text-foreground">{percent}%</b></span>
            </div>
            <div
                className="h-2.5 overflow-hidden rounded-full bg-muted"
                role="progressbar"
                aria-label={of ? `${label}: ${of}` : label}
                aria-valuenow={percent}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuetext={count}
            >
                <div className="h-full rounded-full bg-success" style={{ width: `${percent}%` }} />
            </div>
        </div>
    );
}
