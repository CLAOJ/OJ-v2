import { cn } from '@/lib/utils';

/** A number of things that wait, as on an app's icon. Nothing for zero. */
export function CountBadge({ count, label, className }: { count: number; /** Read out in place of the number. */ label: string; className?: string }) {
    if (count <= 0) return null;
    return (
        <span className={cn('inline-flex h-5 min-w-5 shrink-0 items-center justify-center rounded-full bg-destructive px-1 text-xs font-medium tabular-nums text-destructive-foreground', className)}>
            <span aria-hidden>{count > 99 ? '99+' : count}</span>
            <span className="sr-only">{label}</span>
        </span>
    );
}
