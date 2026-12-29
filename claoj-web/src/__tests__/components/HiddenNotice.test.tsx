import { render, screen } from '@testing-library/react';
import { HiddenNotice } from '@/components/common/HiddenNotice';

jest.mock('@/navigation', () => ({ Link: ({ href, children }: { href: string; children: React.ReactNode }) => <a href={href}>{children}</a> }));

it('tells an editor that the page is hidden, and leads to the change', () => {
    render(<HiddenNotice kind="contest" canEdit visible={false} editHref="/admin/contests/x/edit" />);
    expect(screen.getByText('contest')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'edit' })).toHaveAttribute('href', '/admin/contests/x/edit');
});

it.each([[true, true], [true, undefined], [false, false], [undefined, false]])('is silent for canEdit %s, visible %s', (canEdit, visible) => {
    const { container } = render(<HiddenNotice kind="problem" canEdit={canEdit} visible={visible} editHref="/x" />);
    expect(container).toBeEmptyDOMElement();
});
