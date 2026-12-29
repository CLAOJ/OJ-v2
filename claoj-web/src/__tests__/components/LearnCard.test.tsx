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
    lessonApi: { path: jest.fn(), tracks: jest.fn() },
}));

const me = api_.get as jest.Mock;
const fetchPath = lessonApi.path as jest.Mock;

const path: LearnPath = {
    signed_in: true, following: null, stages: [], enrolled: true, total: 31, completed: 12,
    next: { slug: 'vong-lap', title: 'Vòng lặp', number: 2 },
};
const guestPath: LearnPath = { ...path, signed_in: false, enrolled: false, completed: 0 };
const signedIn = { user: { username: 'student' }, loading: false };
const guest = { user: null, loading: false };

const first = { slug: 'nhap-xuat', title: 'Nhập xuất', number: 1 };
const show = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const view = render(<QueryClientProvider client={client}><LearnCard first={first} /></QueryClientProvider>);
    return { container: view.container, client };
};
const settled = (client: QueryClient) => waitFor(() => {
    expect(fetchPath).toHaveBeenCalled();
    expect(client.isFetching()).toBe(0);
});

beforeEach(() => {
    jest.resetAllMocks();
    mockAuth = signedIn;
});

it('only keeps its place while the session is loading', () => {
    mockAuth = { user: null, loading: true };
    expect(show().container.firstChild).toHaveClass('invisible');
    expect(fetchPath).not.toHaveBeenCalled();
});

it('sends a guest to the first lesson without a request', () => {
    mockAuth = guest;
    show();
    expect(screen.getByRole('link', { name: /Bắt đầu từ Bài 1 · Nhập xuất/ })).toHaveAttribute('href', '/learn/nhap-xuat');
    expect(fetchPath).not.toHaveBeenCalled();
});

it('sends a reader who has not joined to the first lesson', async () => {
    const lesson = { ...first, summary: '', required_total: 1, required_solved: 0, is_complete: false };
    fetchPath.mockResolvedValue({ data: { ...path, enrolled: false, stages: [{ id: 1, title: '', summary: '', lessons: [lesson] }] } });
    const view = show();
    expect(view.container.firstChild).toHaveClass('invisible');
    await settled(view.client);
    expect(view.container.firstChild).not.toHaveClass('invisible');
    expect(screen.getByRole('link', { name: /Bắt đầu từ Bài 1 · Nhập xuất/ })).toHaveAttribute('href', '/learn/nhap-xuat');
});

it('sends a reader who joined the path to the next lesson', async () => {
    fetchPath.mockResolvedValue({ data: path });
    show();
    const link = await screen.findByRole('link', { name: 'Tiếp tục: Bài 2 · Vòng lặp' });
    expect(link).toHaveAttribute('href', '/learn/vong-lap');
});

it('follows the chosen track, and falls back to the course when it cannot be loaded', async () => {
    const lesson = (slug: string, number: number) => ({ slug, title: slug, summary: '', number, required_total: 1, required_solved: 0, is_complete: false });
    fetchPath.mockResolvedValue({ data: {
        ...path, following: { slug: 'voi', title: 'VOI' }, stages: [{ id: 1, title: '', summary: '', lessons: [lesson('vong-lap', 2), lesson('hld', 71)] }],
    } });
    const fetchTracks = lessonApi.tracks as jest.Mock;
    fetchTracks.mockResolvedValue({ data: { requires: {}, tracks: [{ slug: 'voi', title: 'VOI', summary: '', note: '', kind: 'exam', after: null, items: [{ slug: 'hld', level: 1 }] }] } });
    show();
    expect(await screen.findByRole('link', { name: /Bài 71 · hld.*VOI/ })).toHaveAttribute('href', '/learn/hld?lt=voi&muc=1');
    fetchTracks.mockRejectedValue(new Error('500'));
    show();
    expect(await screen.findByRole('link', { name: 'Tiếp tục: Bài 2 · Vòng lặp' })).toBeInTheDocument();
});

it.each([
    ['a course without lessons', { ...path, enrolled: false }],
    ['an expired session answered as a guest', guestPath],
    ['a reader who has finished', { ...path, next: null }],
])('renders nothing for %s', async (_, data) => {
    me.mockRejectedValue(new Error('401'));
    fetchPath.mockResolvedValue({ data });
    const view = show();
    await settled(view.client);
    expect(view.container).toBeEmptyDOMElement();
});

it('renders nothing when the request fails', async () => {
    fetchPath.mockRejectedValue(new Error('500'));
    const view = show();
    await settled(view.client);
    expect(view.container).toBeEmptyDOMElement();
});
