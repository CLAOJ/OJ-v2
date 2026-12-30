import type { NameStyle } from '@/components/providers/NameStyles';
import { cn, getRankColor } from '@/lib/utils';

/** A name as the site shows it with this style, or in its rating colour without one. */
export function StyledName({ name, look, rating }: { name: string; look?: NameStyle; rating?: number | null }) {
    return (
        <span
            className={cn('font-medium', getRankColor(rating))}
            style={look && {
                color: look.color || undefined,
                fontWeight: look.bold ? 700 : undefined,
                fontStyle: look.italic ? 'italic' : undefined,
                textDecoration: [look.underline && 'underline', look.strike && 'line-through'].filter(Boolean).join(' ') || 'none',
            }}
        >
            {look?.prefix && <span className="mr-[.2em] inline-block">{look.prefix}</span>}
            {name}
        </span>
    );
}
