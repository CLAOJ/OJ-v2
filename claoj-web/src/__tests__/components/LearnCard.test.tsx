import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api_ from '@/lib/api';
import { lessonApi, type LearnPath } from '@/lib/lessons';
import LearnCard from '@/components/lessons/LearnCard';

// The real Vietnamese catalog, so the required copy is what gets asserted.
jest.mock('next-intl', () => {
    const vi = jest.requireActual('@/i18n/vi.json');
    return {
        useTranslations: (ns: string) => (key: string, values: Record<string, unknown> = {}) =>
            String(vi[ns]?.[key] ?? key).replace(/\{(\w+)\}/g, (_, name) => String(values[name])),
    };
});
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode }) => <a href={href} {...props}>{children}</a>,
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
let mockAuth: { user: { username: string } | null; loading: boolean };
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => mockAuth }));
jest.mock('@/lib/lessons', () => ({
    ...jest.requireActual('@/lib/lessons'),
    lessonApi: { path: jest.fn() },
}));

const me = api_.get as jest.Mock;
const fetchPath = lessonApi.path as jest.Mock;

const path: LearnPath = {
    signed_in: true, stages: [], total: 31, completed: 12, solved_count: 49,
    next: { slug: 'vong-lap', title: 'Vòng lặp', number: 2 },
};
const guestPath: LearnPath = { ...path, signed_in: false, completed: 0, solved_count: 0 };
const signedIn = { user: { username: 'student' }, loading: false };
const guest = { user: null, loading: false };

const show = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrap = () => <QueryClientProvider client={client}><LearnCard /></QueryClientProvider>;
    const view = render(wrap());
    return { container: view.container, client, rerender: () => view.rerender(wrap()) };
};
const settled = (client: QueryClient) => waitFor(() => {
    expect(fetchPath).toHaveBeenCalled();
    expect(client.isFetching()).toBe(0);
});

beforeEach(() => {
    jest.resetAllMocks();
    mockAuth = signedIn;
});

it('points a guest to the path with a single request', async () => {
    fetchPath.mockResolvedValue({ data: guestPath });
    mockAuth = { user: null, loading: true };
    const view = show();
    await settled(view.client);
    expect(view.container).toBeEmptyDOMElement(); // nothing while auth is loading

    mockAuth = guest;
    view.rerender();
    expect(screen.getByRole('link', { name: /Mới bắt đầu\?/ })).toHaveAttribute('href', '/learn');
    expect(screen.queryByText(/Tiếp tục/)).toBeNull();
    await settled(view.client);
    expect(fetchPath).toHaveBeenCalledTimes(1);
});

it('sends a signed-in reader under 50 solves to the next lesson', async () => {
    fetchPath.mockResolvedValue({ data: path });
    show();
    const link = await screen.findByRole('link', { name: 'Tiếp tục: Bài 2 · Vòng lặp' });
    expect(link).toHaveAttribute('href', '/learn/vong-lap');
    expect(screen.queryByText(/Mới bắt đầu/)).toBeNull();
});

it.each([
    ['a reader with 50 solves', signedIn, { ...path, solved_count: 50 }],
    ['an expired session answered as a guest', signedIn, guestPath],
    ['a reader with no lessons', signedIn, { ...path, total: 0 }],
    ['a reader who has finished', signedIn, { ...path, next: null }],
    ['a guest with no lessons', guest, { ...guestPath, total: 0 }],
    ['a guest with no next lesson', guest, { ...guestPath, next: null }],
])('renders nothing for %s', async (_, auth, data) => {
    mockAuth = auth;
    me.mockRejectedValue(new Error('401'));
    fetchPath.mockResolvedValue({ data });
    const view = show();
    await settled(view.client);
    expect(view.container).toBeEmptyDOMElement();
});

it.each([['a guest', guest], ['a signed-in reader', signedIn]])('renders nothing for %s when the request fails', async (_, auth) => {
    mockAuth = auth;
    fetchPath.mockRejectedValue(new Error('500'));
    const view = show();
    await settled(view.client);
    expect(view.container).toBeEmptyDOMElement();
});
