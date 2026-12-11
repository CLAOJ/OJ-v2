import { render, screen, fireEvent } from '@testing-library/react';
import { CommentActions } from '@/components/comments/CommentActions';
import type { CommentNode } from '@/components/comments/CommentNode';

const node: CommentNode = {
    id: 7,
    author: 'alice',
    time: '2026-01-01T00:00:00Z',
    body: 'hello',
    score: 0,
    hidden: false,
    revisions: [],
} as unknown as CommentNode;

const t = (key: string) => key;

function renderActions(overrides: Partial<React.ComponentProps<typeof CommentActions>> = {}) {
    const props = {
        node,
        isEditable: true,
        canModerate: false,
        t,
        onEdit: jest.fn(),
        onDelete: jest.fn(),
        onShowRevisions: jest.fn(),
        onHide: jest.fn(),
        ...overrides,
    };
    render(<CommentActions {...props} />);
    return props;
}

// The ⋮ trigger used to be hover-only, so it was invisible and unnamed on touch
// devices. It must now be visible below md, reveal on desktop hover/focus, and
// carry an accessible name.
test('the actions trigger is named and revealed without hover on phones', () => {
    renderActions();
    const trigger = screen.getByRole('button', { name: 'moreActions' });
    expect(trigger).toHaveClass('opacity-100');
    expect(trigger.className).toContain('md:opacity-0');
    expect(trigger.className).toContain('md:group-hover:opacity-100');
    expect(trigger.className).toContain('focus-visible:opacity-100');
    // 40px floor for the icon button on touch, desktop padding restored at md.
    expect(trigger).toHaveClass('h-10', 'w-10');
    expect(trigger.className).toContain('md:h-auto');
});

test('the menu still opens on tap and offers the editable actions', () => {
    const props = renderActions();
    fireEvent.click(screen.getByRole('button', { name: 'moreActions' }));
    expect(screen.getByRole('button', { name: /edit/ })).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /edit/ }));
    expect(props.onEdit).toHaveBeenCalledWith(node);
});
