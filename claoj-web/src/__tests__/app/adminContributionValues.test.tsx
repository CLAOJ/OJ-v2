import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { toast } from 'sonner';
import { adminContributionApi } from '@/lib/adminApi';
import ContributionValuesPage from '../../app/[locale]/admin/contribution-values/page';

const mockConfirm = jest.fn();
jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, args?: Record<string, unknown>) => (args ? `${key} ${Object.values(args).join(' ')}` : key),
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn(), warning: jest.fn() } }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { permissions: ['judge.change_miscconfig'] } }) }));
jest.mock('@/lib/adminApi', () => ({ adminContributionApi: { get: jest.fn(), save: jest.fn(), recalculate: jest.fn() } }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const contributionApi = adminContributionApi as unknown as Record<'get' | 'save' | 'recalculate', jest.Mock>;
const values = {
    problem_author: 20, problem_curator: 10, problem_tester: 5, contest_author: 30, contest_curator: 15, contest_tester: 10,
    editorial_author: 10, suggestion: 20, exam_suggestion: 5, ticket: 10, comment_vote: 1, blog_vote: 1,
};
const refused = (error: string) => ({ response: { data: { error } } });

const show = () => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <ContributionValuesPage />
    </QueryClientProvider>
);
const tester = async () => (await screen.findByLabelText('problem_tester')) as HTMLInputElement;
const type = async (value: string) => fireEvent.change(await tester(), { target: { value } });
const press = (name: string) => act(async () => { fireEvent.click(screen.getByRole('button', { name })); });

beforeEach(() => {
    jest.clearAllMocks();
    contributionApi.get.mockResolvedValue({ data: { values, defaults: values } });
    mockConfirm.mockResolvedValue(true);
});

it('shows the twelve values and saves them after a confirmation', async () => {
    contributionApi.save.mockResolvedValue({ data: { values: { ...values, problem_tester: 8 }, updated: 4, pending: false } });
    show();
    await type('8');
    expect(screen.getAllByRole('spinbutton')).toHaveLength(12);
    await press('save');
    expect(mockConfirm).toHaveBeenCalledWith('saveConfirm', expect.anything());
    expect(contributionApi.save).toHaveBeenCalledWith({ ...values, problem_tester: 8 });
    expect(toast.success).toHaveBeenCalledWith('saved 4');
    expect((await tester()).value).toBe('8');
});

it('sends nothing when the confirmation is cancelled', async () => {
    mockConfirm.mockResolvedValue(false);
    show();
    await type('8');
    await press('save');
    await press('recalculate');
    expect(mockConfirm).toHaveBeenCalledTimes(2);
    expect(contributionApi.save).not.toHaveBeenCalled();
    expect(contributionApi.recalculate).not.toHaveBeenCalled();
    expect((await tester()).value).toBe('8');
});

it.each(['', '-1', '1001', '1.5'])('names a field holding %p and does not send it', async (bad) => {
    show();
    await type(bad);
    await press('save');
    expect((await tester())).toHaveAccessibleDescription(expect.stringContaining('invalid'));
    expect(await tester()).toHaveAttribute('aria-invalid', 'true');
    expect(toast.error).toHaveBeenCalledWith('invalidField problem_tester');
    expect(mockConfirm).not.toHaveBeenCalled();
    expect(contributionApi.save).not.toHaveBeenCalled();
});

it('keeps the typed values and shows the message when saving fails', async () => {
    contributionApi.save.mockRejectedValue(refused('no luck'));
    show();
    await type('8');
    await press('save');
    expect(toast.error).toHaveBeenCalledWith('no luck');
    expect((await tester()).value).toBe('8');
});

it('says so when the totals could not follow yet', async () => {
    contributionApi.save.mockResolvedValue({ data: { values, updated: 0, pending: true } });
    show();
    await type('5');
    await press('save');
    expect(toast.warning).toHaveBeenCalledWith('savedPending');
});

it('shows an error state when loading fails', async () => {
    contributionApi.get.mockRejectedValueOnce(refused('Server exploded'));
    show();
    expect(await screen.findByText('Server exploded')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /retry/ }));
    expect(await tester()).toBeInTheDocument();
});

it('recalculates once, reports the count and keeps unsaved values', async () => {
    let finish: (value: unknown) => void = () => {};
    contributionApi.recalculate.mockReturnValue(new Promise((resolve) => { finish = resolve; }));
    show();
    await type('8');
    await press('recalculate');
    await waitFor(() => expect(screen.getByRole('button', { name: 'recalculate' })).toBeDisabled());
    expect(screen.getByRole('button', { name: 'save' })).toBeDisabled();
    await act(async () => finish({ data: { updated: 3 } }));
    expect(toast.success).toHaveBeenCalledWith('recalculated 3');
    await waitFor(() => expect(screen.getByRole('button', { name: 'recalculate' })).toBeEnabled());
    expect((await tester()).value).toBe('8');
    expect(contributionApi.recalculate).toHaveBeenCalledTimes(1);
});

it('shows why recalculating failed', async () => {
    contributionApi.recalculate.mockRejectedValue(refused('database is down'));
    show();
    await tester();
    await press('recalculate');
    expect(toast.error).toHaveBeenCalledWith('database is down');
});
