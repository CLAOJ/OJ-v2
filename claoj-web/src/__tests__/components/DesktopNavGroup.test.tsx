import { fireEvent, render, screen } from '@testing-library/react';
import { markRunning, onlyRunningTab } from '@/lib/navbar';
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

const more = [{ key: 'home', href: '/', label: 'Trang chủ' }, { key: 'more', href: '#', label: 'Thêm', children: [{ key: 'exams', href: '/exams', label: 'Đề thi' }] }];

test('a running exam marks its tab and the menu it is in, nothing else', () => {
    render(<DesktopNav links={markRunning(more, 'exam', '/exams/hsg')} />);
    expect(screen.getAllByRole('img', { name: 'examRunning' })).toHaveLength(1);
    fireEvent.click(screen.getByRole('button', { name: /Thêm/ }));
    expect(screen.getByRole('link', { name: 'Đề thi examRunning' })).toHaveAttribute('href', '/exams/hsg');
    expect(screen.getByRole('link', { name: 'Trang chủ' })).toBeInTheDocument();
});

test('exam mode leaves the marked exams tab alone, out of its menu', () => {
    render(<DesktopNav locked links={markRunning(onlyRunningTab(more, 'exam'), 'exam', '/exams/hsg')} />);
    expect(screen.getAllByRole('link').map(a => a.getAttribute('href'))).toEqual(['/exams/hsg']);
    expect(screen.getByRole('img', { name: 'examRunning' })).toBeInTheDocument();
});

test('a contest marks the contests tab, also when the site has no such tab', () => {
    const tabs = [{ key: 'contests', href: '/contests', label: 'Kỳ thi' }, ...more];
    render(<DesktopNav links={markRunning(tabs, 'contest', '/contest/live')} />);
    expect(screen.getByRole('link', { name: 'Kỳ thi contestRunning' })).toHaveAttribute('href', '/contest/live');
    expect(markRunning(onlyRunningTab(more, 'contest'), 'contest', '/contest/live')).toMatchObject([{ href: '/contest/live', running: 'contest' }]);
});
