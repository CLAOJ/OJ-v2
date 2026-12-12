import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ContestParticipationsPage from '@/app/[locale]/admin/contests/[key]/participations/page';
import api from '@/lib/api';
import { adminContestApi } from '@/lib/adminApi';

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
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('next/navigation', () => ({ useParams: () => ({ key: 'tet2026' }) }));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn() },
    apiErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminApi', () => ({
    adminContestApi: { disqualifyParticipation: jest.fn(), undisqualifyParticipation: jest.fn() },
}));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const apiGet = api.get as jest.Mock;
const contestApi = adminContestApi as jest.Mocked<typeof adminContestApi>;

function row(username: string, isDisqualified: boolean) {
    return {
        username,
        score: 100,
        cumtime: 65,
        rank: 1,
        breakdown: [],
        is_disqualified: isDisqualified,
        participation_id: 11,
    };
}

function mockRanking(rankings: ReturnType<typeof row>[]) {
    apiGet.mockResolvedValue({ data: { contest: 'tet2026', problems: [], rankings } });
}

function renderPage() {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}><ContestParticipationsPage /></QueryClientProvider>);
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    contestApi.disqualifyParticipation.mockResolvedValue({ data: { success: true } } as any);
    contestApi.undisqualifyParticipation.mockResolvedValue({ data: { success: true } } as any);
});

describe('contest participations disqualify', () => {
    it('asks first, naming the participant, and sends nothing when cancelled', async () => {
        mockRanking([row('bob', false)]);
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Disqualify/ }));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalled());
        expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining('bob'), { variant: 'danger' });
        expect(contestApi.disqualifyParticipation).not.toHaveBeenCalled();
        expect(contestApi.undisqualifyParticipation).not.toHaveBeenCalled();
    });

    it('disqualifies once when the confirm is accepted', async () => {
        mockConfirm.mockResolvedValue(true);
        mockRanking([row('bob', false)]);
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Disqualify/ }));
        await waitFor(() => expect(contestApi.disqualifyParticipation).toHaveBeenCalledTimes(1));
        expect(contestApi.disqualifyParticipation).toHaveBeenCalledWith('tet2026', 11);
    });

    it('asks first for un-disqualify too, and sends nothing when cancelled', async () => {
        mockRanking([row('carol', true)]);
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Undisqualify/ }));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalled());
        expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining('carol'), { variant: 'danger' });
        expect(contestApi.undisqualifyParticipation).not.toHaveBeenCalled();
    });

    it('un-disqualifies once when the confirm is accepted', async () => {
        mockConfirm.mockResolvedValue(true);
        mockRanking([row('carol', true)]);
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Undisqualify/ }));
        await waitFor(() => expect(contestApi.undisqualifyParticipation).toHaveBeenCalledTimes(1));
        expect(contestApi.undisqualifyParticipation).toHaveBeenCalledWith('tet2026', 11);
    });
});