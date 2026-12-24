import { fireEvent, render, screen } from '@testing-library/react';
import DesktopNav from '@/components/navbar/DesktopNav';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
jest.mock('@/navigation', () => ({
    Link: ({ children, ...props }: React.AnchorHTMLAttributes<HTMLAnchorElement> & { prefetch?: boolean }) => <a {...props} {...{ prefetch: undefined }}>{children}</a>,
    usePathname: () => '/organizations',
}));

test('a "#" row is a button that opens its children, not a link', () => {
    render(<DesktopNav links={[
        { key: 'more', href: '#', label: 'Thêm', children: [{ key: 'org', href: '/organizations', label: 'Tổ chức' }] },
    ]} />);
    expect(screen.queryByRole('link', { name: 'Thêm' })).toBeNull();
    const button = screen.getByRole('button', { name: 'Thêm' });
    fireEvent.click(button);
    expect(button).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('link', { name: 'Tổ chức' })).toHaveAttribute('href', '/organizations');
    fireEvent.click(button);
    expect(button).toHaveAttribute('aria-expanded', 'false');
});
