import { render, screen } from '@testing-library/react';
import { LockedNotice } from '@/components/problems/LockedNotice';
jest.mock('@/navigation', () => ({ Link: ({ href, children }: { href: string; children: React.ReactNode }) => <a href={href}>{children}</a> }));


it.each([
    ['tests', 'addTests', '?part=tests'],
    ['languages', 'addLanguages', '?part=settings'],
] as const)('says that a problem without %s takes no submissions, and leads an editor there', (locked, label, part) => {
    const { rerender } = render(<LockedNotice problem={{ code: 'a', locked }} />);
    expect(screen.getByText(locked)).toBeInTheDocument();
    expect(screen.queryByRole('link')).toBeNull();
    rerender(<LockedNotice problem={{ code: 'a', locked, can_edit: true }} />);
    expect(screen.getByRole('link', { name: label })).toHaveAttribute('href', expect.stringContaining(`/admin/problems/a/edit${part}`));
});

it('is not there for a problem that can be submitted to', () => {
    const { container } = render(<LockedNotice problem={{ code: 'a', locked: '', can_edit: true }} />);
    expect(container).toBeEmptyDOMElement();
});
