import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import NavigationBarsPage from '@/app/[locale]/admin/navigation-bars/page';
import { adminNavigationBarApi } from '@/lib/adminApi';

jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, values?: Record<string, string>) => (values ? `${key} ${Object.values(values).join(' ')}` : key),
    useLocale: () => 'vi',
}));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { is_admin: true } }) }));
jest.mock('@/lib/permissions', () => ({ hasPerm: () => true }));
jest.mock('@/hooks/useDebounce', () => ({ useDebounce: (value: string) => value }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/lib/adminApi', () => ({ adminNavigationBarApi: { list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn(), order: jest.fn() } }));

const api = adminNavigationBarApi as jest.Mocked<typeof adminNavigationBarApi>;
const bar = (id: number, label: string, more = {}) => ({ id, key: `k${id}`, label, path: `/${id}`, regex: '', order: id, level: 0, parent_id: null, ...more });
const answer = (data: unknown) => Promise.resolve({ data }) as never;
const bars = [bar(1, 'Problems'), bar(2, 'Bách khoa', { labels: { en: 'Wiki' } }), bar(3, 'Con A', { parent_id: 2 }), bar(4, 'Con B', { parent_id: 2 }), bar(5, 'About')];

const grips = () => screen.getAllByRole('button', { name: /moveLabel/ });
const grip = (label: string) => screen.getByRole('button', { name: `navigationBars.moveLabel ${label}` });

beforeEach(() => {
    jest.clearAllMocks();
    api.list.mockImplementation(() => answer({ data: bars, total: bars.length }));
    api.order.mockImplementation(() => answer({}));
});

test('shows what visitors read in each language and saves the order of one level', async () => {
    render(<NavigationBarsPage />);
    expect(await screen.findByText('Bài tập')).toBeTruthy();
    expect(screen.getByText('navigationBars.languages.en: Wiki')).toBeTruthy();
    expect(screen.getAllByText('navigationBars.untranslated')).toHaveLength(2);
    expect(grips()).toHaveLength(5);

    fireEvent.keyDown(grip('Con B'), { key: 'ArrowUp' });
    await waitFor(() => expect(api.order).toHaveBeenLastCalledWith([1, 2, 4, 3, 5]));
    // The first of its level stays where it is.
    fireEvent.keyDown(grip('Con B'), { key: 'ArrowUp' });
    fireEvent.keyDown(grip('Giới thiệu'), { key: 'ArrowUp' });
    await waitFor(() => expect(api.order).toHaveBeenLastCalledWith([1, 5, 4, 3, 2]));
    expect(api.order).toHaveBeenCalledTimes(2);
    expect(grips().map(g => g.getAttribute('aria-label')!.split('moveLabel ')[1])).toEqual(['Bài tập', 'Giới thiệu', 'Bách khoa', 'Con B', 'Con A']);
});

test('loads the list again when the order was refused', async () => {
    api.order.mockRejectedValue({ response: { status: 409 } });
    render(<NavigationBarsPage />);
    await screen.findByText('Bài tập');
    fireEvent.keyDown(grip('Bách khoa'), { key: 'ArrowUp' });
    await waitFor(() => expect(api.list).toHaveBeenCalledTimes(2));
    await waitFor(() => expect(grips()[0].getAttribute('aria-label')).toContain('Bài tập'));
});

test('a search shows a flat list that cannot be put in order', async () => {
    render(<NavigationBarsPage />);
    await screen.findByText('Bài tập');
    api.list.mockImplementation(() => answer({ data: [bars[2], bars[3]], total: 2 }));
    fireEvent.change(screen.getByLabelText('navigationBars.searchPlaceholder'), { target: { value: 'con' } });
    await waitFor(() => expect(screen.queryByText('Bài tập')).toBeNull());
    expect(screen.queryAllByRole('button', { name: /moveLabel/ })).toHaveLength(0);
    expect(screen.getByText('navigationBars.orderNeedsAll')).toBeTruthy();
});

test('names a tab in each language', async () => {
    api.detail.mockImplementation(() => answer({ ...bars[1], lft: 1, rght: 2, tree_id: 1 }));
    api.update.mockImplementation(() => answer({}));
    render(<NavigationBarsPage />);
    await screen.findByText('Bài tập');
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'navigationBars.editNamed Bách khoa' })); });
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.getByLabelText<HTMLInputElement>('navigationBars.languages.vi').placeholder).toBe('Bách khoa');
    fireEvent.change(dialog.getByLabelText('navigationBars.languages.vi'), { target: { value: 'Tra cứu' } });
    await act(async () => { fireEvent.click(dialog.getByText('common.saveChanges')); });
    expect(api.update).toHaveBeenCalledWith(2, { labels: { vi: 'Tra cứu' } });
});
