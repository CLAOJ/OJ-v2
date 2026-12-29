import { Timer } from 'lucide-react';
import { useTranslations } from 'next-intl';

/** On the exams tab, and on the menu that holds it, while a mock exam runs. */
export function RunningMark({ size = 14 }: { size?: number }) {
    const label = useTranslations('Navbar')('examRunning');
    return (
        <span title={label} className="inline-flex shrink-0 text-warning">
            <Timer size={size} role="img" aria-label={label} />
        </span>
    );
}
