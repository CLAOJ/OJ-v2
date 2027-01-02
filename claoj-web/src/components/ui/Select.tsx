import * as React from 'react';

import { cn } from '@/lib/utils';

export interface SelectProps extends React.SelectHTMLAttributes<HTMLSelectElement> {
    /** Says why there is nothing to choose, such as a list that is loading: the box shows it and stays shut. */
    busy?: string;
}

/**
 * The one select box of the site: the browser's own, drawn by `.select` in
 * globals.css. `className` is for its size and place.
 */
const Select = React.forwardRef<HTMLSelectElement, SelectProps>(
    ({ className, children, busy, disabled, ...props }, ref) => (
        <select
            className={cn(
                'select flex h-11 sm:h-10 w-full min-w-0 rounded-lg border border-input bg-card pl-3 pr-9 text-base sm:text-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-ring aria-[invalid=true]:border-destructive disabled:cursor-not-allowed disabled:opacity-50',
                className
            )}
            ref={ref}
            disabled={disabled || !!busy}
            aria-busy={busy ? true : undefined}
            {...props}
            {...(busy ? { value: '', onChange: () => {} } : {})}
        >
            {busy ? <option value="">{busy}</option> : children}
        </select>
    )
);
Select.displayName = 'Select';

const SelectOption = React.forwardRef<HTMLOptionElement, React.OptionHTMLAttributes<HTMLOptionElement>>(
    (props, ref) => <option ref={ref} {...props} />
);
SelectOption.displayName = 'SelectOption';

export { Select, SelectOption };
