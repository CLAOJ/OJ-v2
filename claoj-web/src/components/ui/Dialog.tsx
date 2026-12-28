'use client';

import React, { useCallback } from 'react';
import { motion, AnimatePresence, useReducedMotion } from 'framer-motion';
import { useTranslations } from 'next-intl';
import { X } from 'lucide-react';
import { cn } from '@/lib/utils';
import { useFocusTrap } from '@/hooks/useFocusTrap';

// Dialog Components - Compound component pattern
interface DialogContextType {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    titleId: string | undefined;
    descriptionId: string | undefined;
    setTitleId: (id: string | undefined) => void;
    setDescriptionId: (id: string | undefined) => void;
}

const DialogContext = React.createContext<DialogContextType | undefined>(undefined);

interface DialogProps {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    children: React.ReactNode;
    className?: string;
}

export function Dialog({ open, onOpenChange, children, className }: DialogProps) {
    const [titleId, setTitleId] = React.useState<string | undefined>(undefined);
    const [descriptionId, setDescriptionId] = React.useState<string | undefined>(undefined);
    const reduceMotion = useReducedMotion();

    // Use consolidated focus trap hook
    const dialogRef = useFocusTrap({
        isActive: open,
        onEscape: () => onOpenChange(false),
        lockBodyScroll: true,
        restoreFocus: true,
    });

    const handleBackdropClick = useCallback((e: React.MouseEvent<HTMLDivElement>) => {
        if (e.target === e.currentTarget) {
            onOpenChange(false);
        }
    }, [onOpenChange]);

    // A DialogTrigger must stay visible while the dialog is closed; everything
    // else is the modal body.
    const all = React.Children.toArray(children);
    const triggers = all.filter((c) => React.isValidElement(c) && c.type === DialogTrigger);
    const rest = all.filter((c) => !(React.isValidElement(c) && c.type === DialogTrigger));
    // Callers size the dialog on DialogContent (`max-w-2xl`, `sm:max-w-md`);
    // the width limit has to sit on the panel, which is what the user sees.
    const contentWidth = rest.flatMap((c) =>
        React.isValidElement<{ className?: string }>(c) && c.type === DialogContent
            ? (c.props.className ?? '').split(/\s+/).filter((k) => /^(\w+:)?max-w-/.test(k))
            : []);

    // The panel is a bounded flex column: a DialogHeader handed to <Dialog>
    // directly stays pinned, and everything else (content, footer, and any
    // wrapper a caller puts around them) scrolls below it. A header a caller
    // nests inside its own content keeps scrolling with it, as before.
    const isHeader = (c: React.ReactNode) => React.isValidElement(c) && c.type === DialogHeader;
    const pinned = rest.filter(isHeader);
    const scrollable = rest.filter((c) => !isHeader(c));

    return (
        <DialogContext.Provider value={{ open, onOpenChange, titleId, descriptionId, setTitleId, setDescriptionId }}>
            {triggers}
            <AnimatePresence>
                {open && (
                    <>
                        <motion.div
                            initial={{ opacity: 0 }}
                            animate={{ opacity: 1 }}
                            exit={{ opacity: 0 }}
                            transition={{ duration: reduceMotion ? 0 : 0.2 }}
                            onClick={handleBackdropClick}
                            className="fixed inset-0 bg-black/50 z-50"
                            aria-hidden="true"
                        />
                        <motion.div
                            ref={dialogRef}
                            role="dialog"
                            aria-modal="true"
                            aria-labelledby={titleId}
                            aria-describedby={descriptionId}
                            tabIndex={-1}
                            initial={{ opacity: 0 }}
                            animate={{ opacity: 1 }}
                            exit={{ opacity: 0 }}
                            transition={{ duration: reduceMotion ? 0 : 0.2 }}
                            className={cn(
                                "fixed left-1/2 top-1/2 z-50 flex max-h-[calc(100dvh-2rem)] w-[90vw] max-w-lg -translate-x-1/2 -translate-y-1/2 flex-col overflow-hidden rounded-lg bg-popover p-4 shadow-lg outline-none sm:p-6",
                                contentWidth,
                                className
                            )}
                            onClick={(e) => e.stopPropagation()}
                        >
                            {pinned.map((h) =>
                                // Pinned headers sit in a flex column, where margins do
                                // not collapse: their `mb-4` would stack on top of the
                                // body's `mt-4`. Headers nested in a caller's content
                                // keep their own spacing.
                                React.isValidElement<{ className?: string }>(h)
                                    ? React.cloneElement(h, { className: cn(h.props.className, 'mb-0') })
                                    : h
                            )}
                            {scrollable.length > 0 && (
                                // `-mx-1 px-1` / `-mb-1 pb-1`: `overflow-y-auto` also
                                // scrolls in x, so the scroller would cut the 4px focus
                                // rings that stick out of every control. The negative
                                // margins eat the padding again, so the layout is the
                                // same as without them.
                                <div data-dialog-body className="-mx-1 -mb-1 min-h-0 flex-1 overflow-y-auto px-1 pb-1">
                                    {scrollable}
                                </div>
                            )}
                        </motion.div>
                    </>
                )}
            </AnimatePresence>
        </DialogContext.Provider>
    );
}

interface DialogHeaderProps {
    children: React.ReactNode;
    className?: string;
}

export function DialogHeader({ children, className }: DialogHeaderProps) {
    // `shrink-0` keeps the header at its own height when the panel is capped.
    return <div className={cn("flex shrink-0 items-center justify-between mb-4", className)}>{children}</div>;
}

interface DialogTitleProps {
    children: React.ReactNode;
    className?: string;
    id?: string;
}

export function DialogTitle({ children, className, id }: DialogTitleProps) {
    const context = React.useContext(DialogContext);
    const setTitleId = context?.setTitleId;
    // Most callers render a visible heading with no id, which left the modal
    // unnamed (`aria-labelledby` undefined). Generate one so every dialog is
    // named by its heading; an explicit id still wins.
    const autoId = React.useId();
    const effectiveId = id ?? autoId;

    React.useEffect(() => {
        setTitleId?.(effectiveId);
        return () => setTitleId?.(undefined);
    }, [effectiveId, setTitleId]);

    return <h2 id={effectiveId} className={cn("text-xl font-semibold", className)}>{children}</h2>;
}

interface DialogDescriptionProps {
    children: React.ReactNode;
    className?: string;
    id?: string;
}

export function DialogDescription({ children, className, id }: DialogDescriptionProps) {
    const context = React.useContext(DialogContext);
    const setDescriptionId = context?.setDescriptionId;
    const autoId = React.useId();
    const effectiveId = id ?? autoId;

    React.useEffect(() => {
        setDescriptionId?.(effectiveId);
        return () => setDescriptionId?.(undefined);
    }, [effectiveId, setDescriptionId]);

    return <p id={effectiveId} className={cn("text-sm text-muted-foreground mt-1", className)}>{children}</p>;
}

interface DialogContentProps {
    children: React.ReactNode;
    className?: string;
}

export function DialogContent({ children, className }: DialogContentProps) {
    return <div className={cn("mt-4", className)}>{children}</div>;
}

interface DialogFooterProps {
    children: React.ReactNode;
    className?: string;
}

export function DialogFooter({ children, className }: DialogFooterProps) {
    return (
        <div className={cn("flex flex-col-reverse gap-2 sm:flex-row sm:justify-end mt-6 pt-4 border-t", className)}>
            {children}
        </div>
    );
}

interface DialogCloseProps {
    className?: string;
    ariaLabel?: string;
}

export function DialogClose({ className, ariaLabel }: DialogCloseProps) {
    const t = useTranslations('Common');
    return (
        <button
            type="button"
            onClick={(e) => {
                e.stopPropagation();
                e.currentTarget.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
            }}
            className={cn("h-10 w-10 inline-flex items-center justify-center rounded-lg hover:bg-muted transition-colors", className)}
            aria-label={ariaLabel ?? t('closeDialog')}
        >
            <X size={20} />
        </button>
    );
}

interface DialogTriggerProps {
    children: React.ReactNode;
    className?: string;
    asChild?: boolean;
}

export function DialogTrigger({ children, className, asChild }: DialogTriggerProps) {
    const { onOpenChange } = React.useContext(DialogContext) || {};

    if (asChild) {
        // Compose the child's own handler with opening: returning the child as
        // it is left callers with a trigger button that does nothing.
        const all = React.Children.toArray(children);
        const child = all.length === 1 ? all[0] : null;
        if (
            React.isValidElement<{ onClick?: React.MouseEventHandler }>(child) &&
            child.type !== React.Fragment
        ) {
            return React.cloneElement(child, {
                onClick: (e: React.MouseEvent) => {
                    child.props.onClick?.(e);
                    if (!e.defaultPrevented) onOpenChange?.(true);
                },
            });
        }
        return <>{children}</>;
    }

    return (
        <div
            onClick={() => onOpenChange?.(true)}
            className={cn("cursor-pointer", className)}
        >
            {children}
        </div>
    );
}
