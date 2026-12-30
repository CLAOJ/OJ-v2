import { useTranslations } from 'next-intl';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';

const upTo = (last: number) => Array.from({ length: last }, (_, i) => String(i + 1).padStart(2, '0'));
const DAYS = upTo(31);
const MONTHS = upTo(12);

/**
 * A day of a schedule row as day / month, with the year only when the row needs one: a
 * date input can hold neither a lunar day nor a day without a year. `value` is MM-DD or
 * YYYY-MM-DD, and `onChange` gives back the same, with a year only when `withYear`.
 */
export function DayMonthField({ value, label, lunar, withYear, onChange }: {
    value: string;
    label: string;
    lunar: boolean;
    withYear: boolean;
    onChange: (value: string) => void;
}) {
    const t = useTranslations('Admin.siteTheme');
    const [month = '', day = ''] = value.slice(-5).split('-');
    const year = value.slice(0, -6);
    const change = (y: string, m: string, d: string) => onChange(withYear ? `${y}-${m}-${d}` : `${m}-${d}`);

    return (
        <div role="group" aria-label={label} className="flex items-center gap-1">
            <div className="w-[4.5rem] sm:w-16">
                <Select className="sm:h-9" value={day} aria-label={`${label} ${t('day')}`} onChange={e => change(year, month, e.target.value)}>
                    {day === '' && <option value="" />}
                    {DAYS.slice(0, lunar ? 30 : 31).map(d => <option key={d} value={d}>{d}</option>)}
                </Select>
            </div>
            <span aria-hidden>/</span>
            <div className="w-[4.5rem] sm:w-16">
                <Select className="sm:h-9" value={month} aria-label={`${label} ${t('month')}`} onChange={e => change(year, e.target.value, day)}>
                    {month === '' && <option value="" />}
                    {MONTHS.map(m => <option key={m} value={m}>{m}</option>)}
                </Select>
            </div>
            {withYear && (
                <>
                    <span aria-hidden>/</span>
                    <Input
                        className="w-[4.5rem] sm:h-9 sm:w-16"
                        inputMode="numeric"
                        maxLength={4}
                        value={year}
                        aria-label={`${label} ${t('year')}`}
                        onChange={e => change(e.target.value.replace(/\D/g, ''), month, day)}
                    />
                </>
            )}
        </div>
    );
}
