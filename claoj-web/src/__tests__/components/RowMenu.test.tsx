import { fireEvent, render, screen } from '@testing-library/react';
import { RowMenu } from '@/components/ui/RowMenu';

jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode }) => <a href={href} {...props}>{children}</a>,
}));

const Icon = (() => null) as unknown as React.ComponentProps<typeof RowMenu>['items'][number]['Icon'];
const remove = jest.fn();
const copy = jest.fn();
const show = () => {
    render(<RowMenu label="More" items={[
        { label: 'Delete', Icon, danger: true, onSelect: remove },
        { label: 'View', Icon, href: '/problem/a' },
        { label: 'Copy', Icon, onSelect: copy },
    ]} />);
    fireEvent.click(screen.getByRole('button', { name: 'More' }));
};
const names = () => screen.getAllByRole('menuitem').map(i => i.textContent);

beforeEach(() => jest.clearAllMocks());

it('names every action, with the dangerous one last', () => {
    show();
    expect(names()).toEqual(['View', 'Copy', 'Delete']);
    expect(screen.getByRole('menuitem', { name: 'View' })).toHaveAttribute('href', '/problem/a');
});

it('is not there without actions', () => {
    const { container } = render(<RowMenu label="More" items={[]} />);
    expect(container).toBeEmptyDOMElement();
});

it('runs an action and closes', () => {
    show();
    fireEvent.click(screen.getByRole('menuitem', { name: 'Copy' }));
    expect(copy).toHaveBeenCalledTimes(1);
    expect(remove).not.toHaveBeenCalled();
    expect(screen.queryByRole('menu')).toBeNull();
});

it('works from the keyboard, and gives the focus back', () => {
    show();
    const menu = screen.getByRole('menu');
    expect(screen.getByRole('menuitem', { name: 'View' })).toHaveFocus();
    fireEvent.keyDown(menu, { key: 'ArrowUp' });
    expect(screen.getByRole('menuitem', { name: 'Delete' })).toHaveFocus();
    fireEvent.keyDown(menu, { key: 'ArrowDown' });
    expect(screen.getByRole('menuitem', { name: 'View' })).toHaveFocus();
    fireEvent.keyDown(menu, { key: 'Escape' });
    expect(screen.queryByRole('menu')).toBeNull();
    expect(screen.getByRole('button', { name: 'More' })).toHaveFocus();
});

it('closes on a click elsewhere', () => {
    show();
    fireEvent.pointerDown(document.body);
    expect(screen.queryByRole('menu')).toBeNull();
});
