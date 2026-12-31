import { createElement } from 'react';
import fs from 'fs';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { NotificationActions, registrationOf } from '@/components/notifications/NotificationActions';
import { NotificationLink } from '@/components/notifications/NotificationLink';
import { notificationText } from '@/components/notifications/useNotificationText';
import NotificationSettingsTab, { NOTIFICATION_GROUPS } from '@/components/settings/NotificationSettingsTab';
import AdminUpdatesPage from '@/app/[locale]/admin/updates/page';
import { UpdateEntry } from '@/components/updates/UpdateEntry';
import api from '@/lib/api';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';

const { IntlMessageFormat } = new Function(
    `${fs.readFileSync('node_modules/intl-messageformat/intl-messageformat.iife.js', 'utf8')};return IntlMessageFormat`)();
const mockLookup = (key: string, all: unknown = en) => key.split('.').reduce<unknown>((node, part) => (node as Record<string, unknown> | undefined)?.[part], all);
const mockFormat = (key: string, values?: Record<string, unknown>, all?: unknown) => {
    const text = mockLookup(key, all);
    if (typeof text !== 'string') throw new Error(`no text for ${key}`);
    return new IntlMessageFormat(text, 'en').format(values);
};
jest.mock('next-intl', () => {
    const cache: Record<string, unknown> = {};
    return {
        useTranslations: (ns: string) => (cache[ns] ??= Object.assign((key: string, values?: Record<string, unknown>) => mockFormat(`${ns}.${key}`, values),
            { has: (key: string) => typeof mockLookup(`${ns}.${key}`) === 'string' })),
        useLocale: () => 'en',
    };
});
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: { href: string; children?: React.ReactNode }) => createElement('a', { href, ...rest }, children) }));
jest.mock('next/link', () => ({ __esModule: true, default: ({ href, children, ...rest }: { href: string; children?: React.ReactNode }) => createElement('a', { href, ...rest }, children) }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: null, refresh: jest.fn() }) }));
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: ({ content }: { content: string }) => createElement('div', null, content) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/components/common/MarkdownEditor', () => ({
    MarkdownEditor: ({ value, onChange, textareaProps }: { value: string; onChange: (v: string) => void; textareaProps: object }) =>
        createElement('textarea', { ...textareaProps, value, onChange: (e: React.ChangeEvent<HTMLTextAreaElement>) => onChange(e.target.value) }),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), patch: jest.fn(), delete: jest.fn(), defaults: { baseURL: '/api' } } }));

const get = api.get as jest.Mock, post = api.post as jest.Mock, patch = api.patch as jest.Mock;
const show = (node: React.ReactNode) => render(createElement(QueryClientProvider, { client: new QueryClient({ defaultOptions: { queries: { retry: false } } }) }, node));
beforeEach(() => { jest.clearAllMocks(); post.mockResolvedValue({ data: {} }); patch.mockResolvedValue({ data: {} }); });

const text = (title: string, values: object, all: unknown = en) => notificationText({ title, message: JSON.stringify(values) },
    Object.assign((key: string, v?: Record<string, unknown>) => mockFormat(`Notification.templates.${key}`, v, all) as string,
        { has: (key: string) => typeof mockLookup(`Notification.templates.${key}`, all) === 'string' }), all === vi ? 'vi' : 'en');

describe('texts', () => {
    const times = { name: 'Round', start: '2026-05-01T08:00:00Z', end: '2026-05-01T10:30:00Z', oldStart: '2026-05-01T07:00:00Z', oldEnd: '2026-05-01T09:00:00Z' };
    it('says the length of a contest, by the personal limit if there is one', () => {
        expect(text('@ratedContest', { ...times, limit: 0 }).message).toMatch(/lasts 2h 30m\.$/);
        expect(text('@ratedContest', { ...times, limit: 5400000000 }).message).toMatch(/lasts 1h 30m\.$/);
    });
    it('names both times of a contest that moved', () => {
        const { message } = text('@contestMoved', { ...times, limit: 0, oldLimit: 0 });
        expect(message).toMatch(/^New time: May 1, 2026.*lasts 2h 30m\. Old time: May 1, 2026.*lasts 2h/);
    });
    it('counts merged replies in both languages', () => {
        const one = { user: 'lan', name: 'A + B', count: 1 };
        expect(text('@commentReply', one)).toMatchObject({ title: 'lan replied to your comment', message: 'On: A + B' });
        expect(text('@commentReply', { ...one, count: 3 }).title).toBe('3 new replies to your comment');
        expect(text('@commentReply', one, vi).title).toBe('lan đã trả lời bình luận của bạn');
        expect(text('@commentReply', { ...one, count: 3 }, vi)).toMatchObject({ title: '3 câu trả lời mới cho bình luận của bạn', message: 'Mới nhất từ lan. Trong: A + B' });
    });
    it('leaves out the place of who was not in the corrected contest', () => {
        expect(text('@ratingCorrected', { name: 'R', new: '1500', old: '1480', place: '0' }).message).toBe('R was rated again. Rating before: 1480.');
    });
    it('shows an update in the language of the reader', () => {
        const values = { nameVi: 'Mới', nameEn: 'New' };
        expect([text('@siteUpdate', values).title, text('@siteUpdate', values, vi).title]).toEqual(['New', 'Mới']);
    });
});

describe('registering from a notification', () => {
    const row = (values: object) => ({ title: '@ratedContest', message: JSON.stringify({ name: 'Round', open: true, registered: false, ...values }), link: '/contest/r1', read: false });
    const contest = { start_time: '2099-01-01T00:00:00Z', end_time: '2099-01-01T02:00:00Z' };
    it('is offered only before the start', () => {
        expect(registrationOf(row({}))).toEqual({ key: 'r1', name: 'Round', registered: false });
        expect(registrationOf(row({ open: false }))).toBeNull();
        expect(registrationOf({ ...row({}), title: '@contestMoved' })).toBeNull();
    });
    it('registers at once', async () => {
        get.mockResolvedValue({ data: contest });
        const onRead = jest.fn();
        show(<NotificationActions notification={row({})} onRead={onRead} />);
        fireEvent.click(screen.getByRole('button', { name: 'Register' }));
        await waitFor(() => expect(onRead).toHaveBeenCalled());
        expect(post).toHaveBeenCalledWith('/contest/r1/register');
    });
    it('warns first when the contest is strict', async () => {
        get.mockResolvedValue({ data: { ...contest, strict: true } });
        show(<NotificationActions notification={row({})} onRead={jest.fn()} />);
        fireEvent.click(screen.getByRole('button', { name: 'Register' }));
        await screen.findByRole('dialog');
        expect(post).not.toHaveBeenCalled();
    });
    it('answers an invitation that is about to expire', () => {
        show(<NotificationActions notification={{ title: '@invitationExpires', message: '{}', link: '/organization/4', read: false }} onRead={jest.fn()} />);
        expect(screen.getAllByRole('button')).toHaveLength(2);
    });
});

it('moves to the comment on the page one is on', () => {
    window.history.replaceState(null, '', '/post/1');
    show(<NotificationLink href="/post/1#comment-7" onOpen={jest.fn()}>go</NotificationLink>);
    expect(fireEvent.click(screen.getByText('go'))).toBe(false);
    expect(window.location.hash).toBe('#comment-7');
});

describe('settings', () => {
    const kinds = NOTIFICATION_GROUPS.flatMap(g => [...g.kinds]);
    const all = Object.fromEntries(kinds.filter(k => k !== 'contest_moved').map(k => [`web_on_${k}`, k !== 'organization_post']));
    it('lists every kind with a sentence; one is always on', async () => {
        get.mockResolvedValue({ data: all });
        show(<NotificationSettingsTab />);
        expect(await screen.findAllByRole('switch')).toHaveLength(kinds.length - 1);
        expect(screen.getByText('Always on')).toBeTruthy();
        expect(screen.getByRole('switch', { name: 'New posts in your organizations' }).getAttribute('aria-checked')).toBe('false');
        for (const kind of kinds) for (const m of [en, vi]) expect((m.Settings.notify as unknown as Record<string, { when: string }>)[kind].when).toMatch(/\.$/);
    });
    it('switches at once and back when saving fails', async () => {
        get.mockResolvedValue({ data: all });
        let fail: (e: Error) => void = () => {};
        patch.mockReturnValue(new Promise((_, reject) => { fail = reject; }));
        show(<NotificationSettingsTab />);
        const toggle = await screen.findByRole('switch', { name: 'Changed rating' });
        fireEvent.click(toggle);
        await waitFor(() => expect(toggle.getAttribute('aria-checked')).toBe('false'));
        expect(patch).toHaveBeenCalledWith('/notifications/preferences', { web_on_rating: false });
        await act(async () => fail(new Error('x')));
        await waitFor(() => expect(toggle.getAttribute('aria-checked')).toBe('true'));
    });
});

describe('what is new', () => {
    const entry = { id: 3, title_vi: 'Mới', title_en: 'New', text_vi: 'Chữ', text_en: 'Text', published_at: '2026-05-01T00:00:00Z', created_at: '', updated_at: '' };
    it('is shown in the language of the reader', () => {
        show(<UpdateEntry update={entry} linked />);
        expect(screen.getByRole('link', { name: 'New' }).getAttribute('href')).toBe('/updates/3');
    });
    it('is published only with both languages and after a question', async () => {
        get.mockResolvedValue({ data: { data: [], total: 0 } });
        show(<AdminUpdatesPage />);
        fireEvent.click(await screen.findByRole('button', { name: 'New entry' }));
        const publish = () => screen.getByRole('button', { name: 'Publish' }) as HTMLButtonElement;
        for (const [label, value] of [['Title (Vietnamese)', 'a'], ['Title (English)', 'b'], ['Text (Vietnamese)', 'c']]) fireEvent.change(screen.getByLabelText(label), { target: { value } });
        expect(publish().disabled).toBe(true);
        fireEvent.change(screen.getByLabelText('Text (English)'), { target: { value: 'd' } });
        mockConfirm.mockResolvedValueOnce(false);
        await act(async () => { fireEvent.click(publish()); });
        expect(post).not.toHaveBeenCalled();
        mockConfirm.mockResolvedValueOnce(true);
        await act(async () => { fireEvent.click(publish()); });
        expect(post).toHaveBeenCalledWith('/admin/updates', { title_vi: 'a', title_en: 'b', text_vi: 'c', text_en: 'd', published: true });
    });
});
