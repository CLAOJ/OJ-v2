import { render } from '@testing-library/react';
import { SampleNotice } from '@/components/problems/SampleNotice';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
jest.mock('@/navigation', () => ({ Link: ({ href, children }: { href: string; children: React.ReactNode }) => <a href={href}>{children}</a> }));

it.each([
    [{ can_edit: true, sample: 'failed', locked: '' }, true],
    [{ can_edit: true, sample: 'ok', locked: '' }, false],
    [{ can_edit: true, sample: '', locked: '' }, false], // needs none
    [{ can_edit: true, sample: 'none', locked: 'tests' }, false], // the blocker comes first
    [{ can_edit: false, sample: 'none', locked: '' }, false],
] as const)('with %j it shows: %s', (problem, shown) => {
    const { container } = render(<SampleNotice problem={{ code: 'a', ...problem }} />);
    expect(container.textContent !== '').toBe(shown);
    if (shown) expect(container.querySelector('a')).toHaveAttribute('href', '/admin/problems/a/edit?part=sample');
});
