import { Timer } from 'lucide-react';
import { useTranslations } from 'next-intl';
import type { RunningKind } from '@/lib/navbar';

/** On the exams or contests tab, and on the menu that holds it, while one runs. */
export function RunningMark({ kind, size = 14 }: { kind: RunningKind; size?: number }) {
    const label = useTranslations('Navbar')(kind === 'exam' ? 'examRunning' : 'contestRunning');
    return (
        <span title={label} className="inline-flex shrink-0 text-warning">
            <Timer size={size} role="img" aria-label={label} />
        </span>
    );
}
