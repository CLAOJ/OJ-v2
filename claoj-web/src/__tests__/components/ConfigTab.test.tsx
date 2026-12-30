import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ConfigTab } from '@/components/admin/problem-data/ConfigTab';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
jest.mock('@/lib/adminApi', () => ({ adminProblemDataApi: { upload: jest.fn() } }));

const show = (organizationOnly?: boolean, grader = 'standard') => render(
    <QueryClientProvider client={new QueryClient()}>
        <ConfigTab code="a" data={{ checker: 'bridged', grader }} organizationOnly={organizationOnly} />
    </QueryClientProvider>);
const file = () => document.querySelector('#config-file-custom_checker')!.getAttribute('accept');

it('offers an organization only what runs in the sandbox', () => {
    show(true);
    expect(screen.getByText('sandboxOnly')).toBeInTheDocument();
    expect(screen.getByRole('option', { name: 'interactive' })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: 'custom_judge' })).toBeNull();
    expect(file()).not.toContain('.py');
});

it('still shows a custom judge that staff set', () => {
    show(true, 'custom_judge');
    expect(screen.getByLabelText('graderTypeLabel')).toHaveValue('custom_judge');
});

it('offers staff everything', () => {
    show();
    expect(screen.queryByText('sandboxOnly')).toBeNull();
    expect(screen.getByRole('option', { name: 'custom_judge' })).toBeInTheDocument();
    expect(file()).toContain('.py');
});
