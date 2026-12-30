import { createElement } from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ProblemExams } from '@/components/problems/ProblemExams';
import api from '@/lib/api';

jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (path: string): string | undefined => {
        let node: any = messages;
        for (const k of path.split('.')) node = node?.[k];
        return typeof node === 'string' ? node : undefined;
    };
    const useTranslations = (ns?: string) => {
        const full = (key: string) => (ns ? `${ns}.${key}` : key);
        const t = (key: string, values?: Record<string, string | number>) => {
            const s = get(full(key)) ?? full(key);
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('@/navigation', () => ({ Link: ({ href, children, prefetch: _, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: mockLoading }) }));

let mockUser: { username: string } | null = null;
let mockLoading = false;
const get = api.get as jest.Mock;
beforeEach(() => { get.mockReset(); mockUser = null; mockLoading = false; });
const show = () => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <ProblemExams code="b" />
    </QueryClientProvider>,
);

it('links every exam and its problems, and marks this one', async () => {
    const problems = [{ code: 'a', name: 'A' }, { code: 'b', name: 'B' }];
    get.mockResolvedValue({ data: { data: [{ slug: 'x', name: 'Exam X', problems }, { slug: 'y', name: 'Exam Y', problems: [problems[1]] }] } });
    show();
    expect(await screen.findByRole('link', { name: 'Exam X' })).toHaveAttribute('href', '/exams/x');
    expect(screen.getByRole('link', { name: 'Exam Y' })).toHaveAttribute('href', '/exams/y');
    expect(screen.getByRole('link', { name: 'A' })).toHaveAttribute('href', '/problem/a');
    expect(screen.queryByRole('link', { name: 'B' })).toBeNull();
    expect(screen.getAllByText('B').map(b => b.getAttribute('aria-current'))).toEqual(['page', 'page']);
});

it.each([
    ['in no exam', () => get.mockResolvedValue({ data: { data: [] } })],
    ['when the read fails', () => get.mockRejectedValue(new Error('down'))],
])('shows nothing %s', async (_, answer) => {
    answer();
    const { container } = show();
    await waitFor(() => expect(get).toHaveBeenCalledWith('/problem/b/exams'));
    expect(container).toBeEmptyDOMElement();
});

describe('for a signed-in reader whose access token has expired', () => {
    const guestAnswer = { data: { signed_in: false, data: [{ slug: 'x', name: 'Exam X', problems: [{ code: 'b', name: 'B' }] }] } };
    beforeEach(() => { mockUser = { username: 'student' }; });

    it('refreshes the session and reads again, so a contest hides the exams', async () => {
        get.mockResolvedValueOnce(guestAnswer).mockResolvedValueOnce({}).mockResolvedValueOnce({ data: { signed_in: true, data: [] } });
        const { container } = show();
        await waitFor(() => expect(get).toHaveBeenCalledTimes(3));
        expect(get.mock.calls[1][0]).toBe('/user/me');
        await new Promise(done => setTimeout(done, 0));
        expect(container).toBeEmptyDOMElement();
    });

    it("never shows a guest's answer", async () => {
        get.mockImplementation(async (url: string) => {
            if (url === '/user/me') throw new Error('401');
            return guestAnswer;
        });
        const { container } = show();
        await waitFor(() => expect(get).toHaveBeenCalledWith('/user/me', expect.anything()));
        await new Promise(done => setTimeout(done, 0));
        expect(container).toBeEmptyDOMElement();
    });
});

it('waits until the reader is known, and then asks once', async () => {
    mockLoading = true;
    get.mockResolvedValue({ data: { signed_in: true, data: [{ slug: 'x', name: 'Exam X', problems: [{ code: 'b', name: 'B' }] }] } });
    const client = new QueryClient();
    const page = () => <QueryClientProvider client={client}><ProblemExams code="b" /></QueryClientProvider>;
    const { rerender } = render(page());
    expect(get).not.toHaveBeenCalled();
    mockLoading = false;
    mockUser = { username: 'student' };
    rerender(page());
    expect(await screen.findByRole('link', { name: 'Exam X' })).toBeInTheDocument();
    expect(get).toHaveBeenCalledTimes(1);
});
