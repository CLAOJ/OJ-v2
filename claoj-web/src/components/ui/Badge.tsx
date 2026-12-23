import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"

import { cn } from "@/lib/utils"

const badgeVariants = cva(
    "inline-flex items-center rounded border px-1.5 py-0.5 text-xs font-semibold transition-colors focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2",
    {
        variants: {
            variant: {
                default:
                    "border-transparent bg-primary text-primary-foreground hover:bg-primary/80",
                secondary:
                    "border-transparent bg-secondary text-secondary-foreground hover:bg-secondary/80",
                destructive:
                    "border-transparent bg-destructive text-destructive-foreground hover:bg-destructive/80",
                outline: "text-foreground",
                success: "border-transparent bg-success text-success-foreground hover:bg-success/90",
                warning: "border-transparent bg-warning text-warning-foreground hover:bg-warning/90",
                // Verdicts: TLE yellow (apart from WA red), RTE orange, CE grey (as DMOJ).
                caution: "border-transparent bg-yellow-400 text-black hover:bg-yellow-400/90",
                verdictError: "border-transparent bg-orange-500 text-black hover:bg-orange-500/90",
                verdictNeutral: "border-transparent bg-zinc-500 text-white hover:bg-zinc-500/90",
            },
        },
        defaultVariants: {
            variant: "default",
        },
    }
)

export interface BadgeProps
    extends React.HTMLAttributes<HTMLDivElement>,
    VariantProps<typeof badgeVariants> { }

function Badge({ className, variant, ...props }: BadgeProps) {
    return (
        <div data-badge className={cn(badgeVariants({ variant }), className)} {...props} />
    )
}

export { Badge, badgeVariants }
