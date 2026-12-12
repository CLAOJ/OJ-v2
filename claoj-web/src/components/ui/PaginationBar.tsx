'use client';

import { useId } from 'react';
import { useTranslations } from 'next-intl';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { cn } from '@/lib/utils';
import { Select, SelectOption } from '@/components/ui/Select';

export const PAGE_SIZE_OPTIONS = [10, 20, 50];

/** Page numbers a phone-width bar has room for; desktop keeps the full window. */
const PHONE_PAGE_COUNT = 3;

interface PaginationBarProps {
    page: number;
    onPageChange: (page: number) => void;
    /** Total matching rows. Omit only when the endpoint cannot report one. */
    total?: number;
    pageSize: number;
    /** Omit to hide the rows-per-page selector. */
    onPageSizeChange?: (size: number) => void;
    pageSizeOptions?: number[];
    /** Fallback for totalless endpoints: whether a next page likely exists. */
    hasMore?: boolean;
    className?: string;
}

/**
 * The single pagination control for public list pages: rows-per-page on the
 * left, page navigation in the middle, range summary on the right. Always sits
 * below the list it pages. Below `sm` the bar tightens its padding and shows
 * three page numbers instead of five, so a phone-width row still fits.
 *
 * @example
 * <PaginationBar
 *   page={page}
 *   onPageChange={setPage}
 *   total={data?.total}
 *   pageSize={pageSize}
 *   onPageSizeChange={setPageSize}
 * />
 */
export function PaginationBar({
    page,
    onPageChange,
    total,
    pageSize,
    onPageSizeChange,
    pageSizeOptions = PAGE_SIZE_OPTIONS,
    hasMore,
    className,
}: PaginationBarProps) {
    const t = useTranslations('Common');
    const pageSizeSelectId = useId();

    const knowsTotal = typeof total === 'number';
    const totalPages = knowsTotal ? Math.max(1, Math.ceil(total / pageSize)) : 0;
    const canGoPrevious = page > 1;
    const canGoNext = knowsTotal ? page < totalPages : !!hasMore;

    // Slide a five-wide window over the page range, clamped at both ends.
    const windowSize = Math.min(5, totalPages);
    const windowStart = Math.min(
        Math.max(1, page - 2),
        Math.max(1, totalPages - windowSize + 1)
    );
    const pageNumbers = Array.from({ length: windowSize }, (_, i) => windowStart + i);

    // Below `sm` only PHONE_PAGE_COUNT numbers survive. Which ones are dropped
    // is decided by distance from the current page, never by position in the
    // window, so the page you are on is never the one that gets hidden. The
    // survivors hide through `max-sm:hidden`, not `hidden sm:flex`, so above
    // `sm` the buttons keep their default display and desktop renders as before.
    const hiddenOnPhone = (pageNum: number) =>
        windowSize > PHONE_PAGE_COUNT &&
        pageNumbers.filter(
            other => other !== pageNum && Math.abs(other - page) < Math.abs(pageNum - page)
        ).length >= PHONE_PAGE_COUNT;

    const firstItem = total === 0 ? 0 : (page - 1) * pageSize + 1;
    const lastItem = knowsTotal ? Math.min(page * pageSize, total) : page * pageSize;

    // A size outside the options would make the dropdown show the wrong value.
    const sizeChoices = pageSizeOptions.includes(pageSize)
        ? pageSizeOptions
        : [...pageSizeOptions, pageSize].sort((a, b) => a - b);

    return (
        <div
            className={cn(
                'flex flex-col-reverse sm:flex-row items-center justify-between gap-4 px-3 sm:px-6 py-5 rounded-md bg-card border',
                className
            )}
        >
            {onPageSizeChange ? (
                <div className="flex items-center gap-3">
                    <label
                        htmlFor={pageSizeSelectId}
                        className="text-xs font-medium text-muted-foreground"
                    >
                        {t('perPage')}
                    </label>
                    <Select
                        id={pageSizeSelectId}
                        value={pageSize}
                        onChange={e => onPageSizeChange(Number(e.target.value))}
                        className="w-20 pr-8 bg-muted/30 font-medium cursor-pointer"
                    >
                        {sizeChoices.map(size => (
                            <SelectOption key={size} value={size}>
                                {size}
                            </SelectOption>
                        ))}
                    </Select>
                </div>
            ) : (
                <div className="hidden sm:block" />
            )}

            <div className="flex items-center gap-2">
                <button
                    onClick={() => onPageChange(page - 1)}
                    disabled={!canGoPrevious}
                    aria-label={t('previous')}
                    className="w-10 h-10 rounded-xl bg-muted/30 border flex items-center justify-center transition-all hover:bg-muted disabled:opacity-20 disabled:pointer-events-none"
                >
                    <ChevronLeft size={18} />
                </button>

                {knowsTotal ? (
                    pageNumbers.map(pageNum => (
                        <button
                            key={pageNum}
                            onClick={() => onPageChange(pageNum)}
                            aria-current={page === pageNum ? 'page' : undefined}
                            className={cn(
                                'min-w-10 h-10 px-3 rounded-xl text-xs font-medium transition-all',
                                hiddenOnPhone(pageNum) && 'max-sm:hidden',
                                page === pageNum
                                    ? 'bg-primary text-primary-foreground'
                                    : 'bg-muted/30 border hover:bg-muted text-muted-foreground'
                            )}
                        >
                            {pageNum}
                        </button>
                    ))
                ) : (
                    <div className="h-10 px-4 rounded-xl bg-primary text-primary-foreground font-medium text-xs flex items-center">
                        {t('page')} {page}
                    </div>
                )}

                <button
                    onClick={() => onPageChange(page + 1)}
                    disabled={!canGoNext}
                    aria-label={t('next')}
                    className="w-10 h-10 rounded-xl bg-muted/30 border flex items-center justify-center transition-all hover:bg-muted disabled:opacity-20 disabled:pointer-events-none"
                >
                    <ChevronRight size={18} />
                </button>
            </div>

            {knowsTotal ? (
                <div className="text-xs font-medium text-muted-foreground">
                    {t.rich('paginationShowing', {
                        from: firstItem,
                        to: lastItem,
                        total,
                        b: chunks => <span className="font-medium text-foreground">{chunks}</span>,
                    })}
                </div>
            ) : (
                <div className="hidden sm:block" />
            )}
        </div>
    );
}
