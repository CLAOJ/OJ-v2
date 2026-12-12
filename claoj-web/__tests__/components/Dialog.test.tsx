import React, { useState } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { describe, it, expect, jest, beforeEach } from '@jest/globals';
import {
    Dialog,
    DialogHeader,
    DialogTitle,
    DialogDescription,
    DialogContent,
    DialogFooter,
    DialogClose,
    DialogTrigger
} from '@/components/ui/Dialog';
import { EntityPicker } from '@/components/admin/EntityPicker';

// Mock framer-motion for simpler testing
jest.mock('framer-motion', () => ({
    motion: {
        div: ({ children, ...props }: any) => <div {...props}>{children}</div>,
    },
    AnimatePresence: ({ children }: any) => <>{children}</>,
    useReducedMotion: () => false,
}));

// The shared defaults are translated now; give this file real labels so the
// accessible names stay readable.
jest.mock('next-intl', () => ({
    useTranslations: () => (key: string) =>
        ({ close: 'Close', closeDialog: 'Close dialog' })[key] ?? key,
    NextIntlClientProvider: ({ children }: { children: React.ReactNode }) => children,
}));

describe('Dialog Component', () => {
    const TestDialog = ({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) => (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogHeader>
                <DialogTitle id="test-title">Test Dialog Title</DialogTitle>
                <DialogClose />
            </DialogHeader>
            <DialogDescription id="test-desc">Test description</DialogDescription>
            <DialogContent>
                <p>Dialog content goes here</p>
            </DialogContent>
            <DialogFooter>
                <button>Action</button>
            </DialogFooter>
        </Dialog>
    );

    beforeEach(() => {
        jest.clearAllMocks();
        // Clean up body overflow style
        document.body.style.overflow = '';
    });

    it('renders nothing when closed', () => {
        const onOpenChange = jest.fn();
        const { container } = render(<TestDialog open={false} onOpenChange={onOpenChange} />);

        expect(container.querySelector('[role="dialog"]')).not.toBeInTheDocument();
    });

    it('renders when open', () => {
        const onOpenChange = jest.fn();
        render(<TestDialog open={true} onOpenChange={onOpenChange} />);

        expect(screen.getByRole('dialog')).toBeInTheDocument();
        expect(screen.getByText('Test Dialog Title')).toBeInTheDocument();
        expect(screen.getByText('Test description')).toBeInTheDocument();
        expect(screen.getByText('Dialog content goes here')).toBeInTheDocument();
    });

    it('calls onOpenChange when backdrop is clicked', () => {
        const onOpenChange = jest.fn();
        const { container } = render(<TestDialog open={true} onOpenChange={onOpenChange} />);

        // Find and click the backdrop (the element with aria-hidden)
        const backdrop = container.querySelector('[aria-hidden="true"]');
        if (backdrop) {
            fireEvent.click(backdrop);
            expect(onOpenChange).toHaveBeenCalledWith(false);
        }
    });

    it('has correct ARIA attributes', () => {
        const onOpenChange = jest.fn();
        render(<TestDialog open={true} onOpenChange={onOpenChange} />);

        const dialog = screen.getByRole('dialog');
        expect(dialog).toHaveAttribute('aria-modal', 'true');
        expect(dialog).toHaveAttribute('aria-labelledby', 'test-title');
        expect(dialog).toHaveAttribute('aria-describedby', 'test-desc');
        expect(dialog).toHaveAttribute('tabIndex', '-1');
    });

    it('renders DialogClose button with correct aria-label', () => {
        const onOpenChange = jest.fn();
        render(<TestDialog open={true} onOpenChange={onOpenChange} />);

        const closeButton = screen.getByLabelText('Close dialog');
        expect(closeButton).toBeInTheDocument();
    });

    it('renders DialogFooter with children', () => {
        const onOpenChange = jest.fn();
        render(<TestDialog open={true} onOpenChange={onOpenChange} />);

        expect(screen.getByRole('button', { name: 'Action' })).toBeInTheDocument();
    });
});

describe('Dialog layout classes', () => {
    it('moves max-w-* from DialogContent to the panel and nothing else', () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogContent className="sm:max-w-md p-8">
                    <p>content</p>
                </DialogContent>
            </Dialog>
        );

        const panel = screen.getByRole('dialog');
        expect(panel).toHaveClass('sm:max-w-md');
        expect(panel).not.toHaveClass('p-8');
    });

    it('moves unprefixed max-w-* to the panel', () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogContent className="max-w-2xl">
                    <p>content</p>
                </DialogContent>
            </Dialog>
        );

        expect(screen.getByRole('dialog')).toHaveClass('max-w-2xl');
    });

    it('sizes the panel against the dynamic viewport and scrolls the body, not the panel', () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogContent>
                    <p>content</p>
                </DialogContent>
            </Dialog>
        );

        const panel = screen.getByRole('dialog');
        expect(panel).toHaveClass('max-h-[calc(100dvh-2rem)]');
        expect(panel).not.toHaveClass('max-h-[90vh]');
        expect(panel).toHaveClass('flex-col', 'overflow-hidden', 'p-4', 'sm:p-6');
        expect(panel).not.toHaveClass('overflow-y-auto');

        const body = panel.querySelector('[data-dialog-body]');
        // `-mx-1 px-1` / `-mb-1 pb-1` give the focus rings room inside the scroller
        // without moving the layout.
        expect(body).toHaveClass('min-h-0', 'flex-1', 'overflow-y-auto', '-mx-1', 'px-1', '-mb-1', 'pb-1');
    });

    it('pins a header handed to the Dialog and scrolls everything below it', () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogHeader>
                    <DialogTitle>Pinned</DialogTitle>
                </DialogHeader>
                <DialogContent>
                    <p>scrolls</p>
                </DialogContent>
                <DialogFooter>
                    <button>Action</button>
                </DialogFooter>
            </Dialog>
        );

        const panel = screen.getByRole('dialog');
        const body = panel.querySelector('[data-dialog-body]');
        expect(body).toContainElement(screen.getByText('scrolls'));
        expect(body).toContainElement(screen.getByRole('button', { name: 'Action' }));
        expect(body).not.toContainElement(screen.getByText('Pinned'));
        // Pinned header: shrink-0 keeps its height, mb-0 keeps the old 16px gap
        // to the body (flex columns do not collapse margins).
        expect(screen.getByText('Pinned').parentElement).toHaveClass('shrink-0', 'mb-0');
    });

    it('has a 40px close button', () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogClose />
            </Dialog>
        );

        expect(screen.getByLabelText('Close dialog')).toHaveClass('h-10', 'w-10');
    });

    it('stacks the footer on mobile and keeps the row on desktop', () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogFooter>
                    <button>Action</button>
                </DialogFooter>
            </Dialog>
        );

        const footer = screen.getByRole('button', { name: 'Action' }).parentElement;
        expect(footer).toHaveClass('flex-col-reverse', 'gap-2', 'sm:flex-row', 'sm:justify-end');
    });
});

describe('DialogTrigger Component', () => {
    it('renders trigger with children', () => {
        const DialogWithTrigger = () => {
            const [open, setOpen] = useState(false);
            return (
                <>
                    <Dialog open={open} onOpenChange={setOpen}>
                        <DialogContent>
                            <DialogTitle>Test</DialogTitle>
                            <p>Content</p>
                        </DialogContent>
                    </Dialog>
                    {/* Render trigger outside Dialog when not open */}
                    <button data-testid="open-btn" onClick={() => setOpen(true)}>Open Dialog</button>
                </>
            );
        };

        render(<DialogWithTrigger />);
        const btn = screen.getByTestId('open-btn');
        expect(btn).toBeInTheDocument();
        fireEvent.click(btn);
        expect(screen.getByRole('dialog')).toBeInTheDocument();
    });

    it('supports asChild prop', () => {
        const DialogWithAsChild = () => (
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogContent>
                    <DialogTitle>Title</DialogTitle>
                    <DialogTrigger asChild>
                        <button data-testid="custom-trigger">Custom Button</button>
                    </DialogTrigger>
                </DialogContent>
            </Dialog>
        );

        const { container } = render(<DialogWithAsChild />);
        expect(container.querySelector('[data-testid="custom-trigger"]')).toBeInTheDocument();
    });

    it('asChild opens the dialog on click and still runs the child handler', () => {
        const childClick = jest.fn();
        const setOpen = jest.fn();
        const Trigger = () => (
            <Dialog open={false} onOpenChange={setOpen}>
                <DialogTrigger asChild>
                    <button data-testid="open" onClick={childClick}>Add</button>
                </DialogTrigger>
                <DialogContent><DialogTitle>Title</DialogTitle></DialogContent>
            </Dialog>
        );

        render(<Trigger />);
        fireEvent.click(screen.getByTestId('open'));

        expect(childClick).toHaveBeenCalledTimes(1);
        expect(setOpen).toHaveBeenCalledWith(true);
    });

    it('asChild leaves a cancelled click alone', () => {
        const childClick = jest.fn((e: React.MouseEvent) => e.preventDefault());
        const setOpen = jest.fn();
        render(
            <Dialog open={false} onOpenChange={setOpen}>
                <DialogTrigger asChild>
                    <button data-testid="open" onClick={childClick}>Add</button>
                </DialogTrigger>
            </Dialog>
        );

        fireEvent.click(screen.getByTestId('open'));

        expect(childClick).toHaveBeenCalledTimes(1);
        expect(setOpen).not.toHaveBeenCalled();
    });
});

describe('Dialog focus handling', () => {
    it('traps Tab inside a dialog whose last control is disabled', async () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogHeader><DialogTitle>Form</DialogTitle></DialogHeader>
                <DialogFooter>
                    <input data-testid="first" aria-label="first" />
                    <button data-testid="middle">Middle</button>
                    <button data-testid="last" disabled>Create</button>
                </DialogFooter>
            </Dialog>
        );

        const first = screen.getByTestId('first');
        const middle = screen.getByTestId('middle');
        const last = screen.getByTestId('last');

        await waitFor(() => expect(document.activeElement).toBe(first));

        // The disabled Create button is the DOM end, so Tab must wrap from the
        // last *enabled* control instead of escaping the modal.
        middle.focus();
        fireEvent.keyDown(middle, { key: 'Tab' });
        expect(document.activeElement).toBe(first);

        // Shift+Tab from the first enabled control lands on the last one that
        // can actually be focused.
        first.focus();
        fireEvent.keyDown(first, { key: 'Tab', shiftKey: true });
        expect(document.activeElement).toBe(middle);

        // Focusing the disabled control directly and pressing Tab still stays
        // inside the modal instead of escaping it.
        last.focus();
        fireEvent.keyDown(last, { key: 'Tab' });
        expect(document.activeElement).toBe(first);
    });

    it('returns focus to the opener when the dialog unmounts while open', async () => {
        const opener = document.createElement('button');
        opener.textContent = 'opener';
        document.body.appendChild(opener);
        opener.focus();

        const Wrapper = ({ show }: { show: boolean }) => (
            <>
                {show && (
                    <Dialog open={true} onOpenChange={() => {}}>
                        <DialogHeader><DialogTitle>Title</DialogTitle></DialogHeader>
                    </Dialog>
                )}
            </>
        );

        const { rerender } = render(<Wrapper show={true} />);
        await waitFor(() => expect(screen.getByRole('dialog')).toBeInTheDocument());

        rerender(<Wrapper show={false} />);

        expect(document.activeElement).toBe(opener);
        document.body.removeChild(opener);
    });

    it('lets only the topmost of two stacked dialogs answer Escape', async () => {
        const onOuter = jest.fn();
        const onInner = jest.fn();

        render(
            <Dialog open={true} onOpenChange={onOuter}>
                <DialogHeader><DialogTitle>Outer</DialogTitle></DialogHeader>
                <Dialog open={true} onOpenChange={onInner}>
                    <DialogHeader><DialogTitle>Inner</DialogTitle></DialogHeader>
                </Dialog>
            </Dialog>
        );

        await waitFor(() => expect(screen.getAllByRole('dialog')).toHaveLength(2));

        fireEvent.keyDown(document, { key: 'Escape' });

        expect(onInner).toHaveBeenCalledTimes(1);
        expect(onOuter).not.toHaveBeenCalled();
    });

    it('contains Escape in the picker popup and still closes on the next Escape', async () => {
        // The real thing: a real Dialog and the real useFocusTrap around the real
        // EntityPicker, so this covers the production path where the dialog closes
        // because the trap's native document listener saw an unconsumed Escape.
        const search = jest.fn(async (term: string) => [{ id: 7, label: `${term}-match` }]);
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

        const ContestForm = () => {
            const [open, setOpen] = useState(true);
            return (
                <QueryClientProvider client={client}>
                    <Dialog open={open} onOpenChange={setOpen}>
                        <DialogHeader><DialogTitle>New contest</DialogTitle></DialogHeader>
                        <EntityPicker
                            id="authors"
                            label="Authors"
                            value={[]}
                            onChange={() => {}}
                            search={search}
                            queryKey="users"
                        />
                    </Dialog>
                </QueryClientProvider>
            );
        };

        render(<ContestForm />);
        const input = screen.getByRole('combobox');

        fireEvent.change(input, { target: { value: 'an' } });
        await screen.findByRole('option', { name: /an-match/ });

        // Escape dismisses the suggestion list and is consumed by the picker.
        fireEvent.keyDown(input, { key: 'Escape' });
        expect(screen.queryByRole('option')).not.toBeInTheDocument();
        expect(screen.getByRole('dialog')).toBeInTheDocument();

        // Nothing is left to dismiss, so the next Escape reaches the dialog.
        fireEvent.keyDown(input, { key: 'Escape' });
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    });

    it('ignores an Escape another layer already consumed', async () => {
        const onOpenChange = jest.fn();
        render(
            <Dialog open={true} onOpenChange={onOpenChange}>
                <DialogHeader><DialogTitle>Outer</DialogTitle></DialogHeader>
            </Dialog>
        );
        await waitFor(() => expect(screen.getByRole('dialog')).toBeInTheDocument());

        // React's root is the document in this app, so a popup's synthetic
        // stopPropagation cannot keep the key from the trap; only preventDefault
        // can. Dispatch straight at the document, as the shared node sees it.
        const consumed = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true });
        consumed.preventDefault();
        document.dispatchEvent(consumed);

        expect(onOpenChange).not.toHaveBeenCalled();

        fireEvent.keyDown(document, { key: 'Escape' });
        expect(onOpenChange).toHaveBeenCalledWith(false);
    });
});

describe('DialogTitle Component', () => {
    it('registers title ID with context', () => {
        const TestComponent = () => {
            const [open, setOpen] = useState(true);
            return (
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTitle id="custom-title">Custom Title</DialogTitle>
                    <DialogContent>Content</DialogContent>
                </Dialog>
            );
        };

        render(<TestComponent />);
        const title = screen.getByText('Custom Title');
        expect(title).toHaveAttribute('id', 'custom-title');
        expect(title.tagName).toBe('H2');
    });

    it('names the dialog even when the caller supplies no id', async () => {
        render(
            <Dialog open={true} onOpenChange={() => {}}>
                <DialogHeader>
                    <DialogTitle>Edit language</DialogTitle>
                </DialogHeader>
                <DialogDescription>No id passed by the caller.</DialogDescription>
                <DialogContent>Content</DialogContent>
            </Dialog>
        );

        const title = screen.getByText('Edit language');
        expect(title).toHaveAttribute('id');
        expect(title.id).not.toBe('');

        const dialog = screen.getByRole('dialog');
        expect(dialog).toHaveAttribute('aria-labelledby', title.id);
        expect(dialog).toHaveAccessibleName('Edit language');

        const desc = screen.getByText('No id passed by the caller.');
        expect(dialog).toHaveAttribute('aria-describedby', desc.id);
    });
});

describe('DialogDescription Component', () => {
    it('registers description ID with context', () => {
        const TestComponent = () => {
            const [open, setOpen] = useState(true);
            return (
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTitle>Title</DialogTitle>
                    <DialogDescription id="custom-desc">Custom Description</DialogDescription>
                    <DialogContent>Content</DialogContent>
                </Dialog>
            );
        };

        render(<TestComponent />);
        const desc = screen.getByText('Custom Description');
        expect(desc).toHaveAttribute('id', 'custom-desc');
        expect(desc.tagName).toBe('P');
    });
});
