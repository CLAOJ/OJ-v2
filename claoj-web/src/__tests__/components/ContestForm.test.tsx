import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ContestForm, { type ContestFormData } from '@/components/admin/ContestForm';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(async () => ({ data: { data: [] } })) } }));
jest.mock('@/navigation', () => ({ Link: ({ children }: { children: React.ReactNode }) => <a>{children}</a> }));

const data = { key: 'round1', name: 'Round 1' } as ContestFormData;
const show = (props: object) => {
    render(<QueryClientProvider client={new QueryClient()}><ContestForm onSubmit={jest.fn()} {...props} /></QueryClientProvider>);
    return screen.getByText('contestForm.moreTitle').closest('details')!;
};

it('folds what a new contest can do without', () => {
    expect(show({}).open).toBe(false);
    expect(screen.getByRole('button', { name: 'contestForm.createContestButton' })).toBeInTheDocument();
});

it('shows everything when editing', () => {
    expect(show({ initialData: data }).open).toBe(true);
    expect(screen.getByRole('button', { name: 'contestForm.updateContestButton' })).toBeInTheDocument();
});

it('is a new contest when only some fields come filled in', () => {
    expect(show({ initialData: data, editing: false }).open).toBe(false);
    expect(screen.getByRole('button', { name: 'contestForm.createContestButton' })).toBeInTheDocument();
});

it('unfolds when the browser refuses a field in it', () => {
    const more = show({});
    fireEvent.invalid(more.querySelector('input')!);
    expect(more.open).toBe(true);
});
