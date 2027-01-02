import { createElement } from 'react';
import fs from 'fs';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SuggestEntry } from '@/components/common/SuggestEntry';
import { SuggestForm } from '@/components/suggestions/SuggestForm';
import { AcceptForm, codesOf } from '@/components/suggestions/AcceptForm';
import { OrganizationForm } from '@/components/suggestions/OrganizationForm';
import ReviewPage from '@/app/[locale]/admin/suggestions/[id]/page';
import { OrganizationOverview } from '@/components/organization/OrganizationOverview';
import { AdminOverview } from '@/components/admin/AdminOverview';
import api from '@/lib/api';
import type { Eligibility, SuggestionDetail } from '@/lib/suggestions';
import en from '@/i18n/en.json';

let mockUser: Record<string, unknown> | null;
const { IntlMessageFormat } = new Function(
    `${fs.readFileSync('node_modules/intl-messageformat/intl-messageformat.iife.js', 'utf8')};return IntlMessageFormat`)();
const mockLookup = (key: string) => key.split('.').reduce<unknown>((node, part) => (node as Record<string, unknown> | undefined)?.[part], en);
const mockFormat = (key: string, values?: Record<string, unknown>) => {
    const text = mockLookup(key);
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
jest.mock('next/navigation', () => ({ useParams: () => ({ id: '9' }) }));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, prefetch: _, ...rest }: { href: string; prefetch?: boolean; children?: React.ReactNode }) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: jest.fn() }),
}));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
// react-markdown ships ESM only and is not transformed here.
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: ({ content }: { content: string }) => createElement('div', null, content) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/components/common/MarkdownEditor', () => ({
    MarkdownEditor: ({ value, onChange, textareaProps }: { value: string; onChange: (v: string) => void; textareaProps: object }) =>
        createElement('textarea', { ...textareaProps, value, onChange: (e: React.ChangeEvent<HTMLTextAreaElement>) => onChange(e.target.value) }),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), patch: jest.fn(), defaults: { baseURL: '/api' } } }));

const get = api.get as jest.Mock;
const post = api.post as jest.Mock;
const yes = { ok: true, reason: '' };
const no = { ok: false, reason: 'not_eligible' };
const eligibility = (changes: Partial<Eligibility> = {}): Eligibility => ({
    signed_in: true, rules: { min_rating: 1400, organization_rating: 1600 }, rating: 1500, rated: true,
    limits: { waiting: 0, waiting_max: 5, today: 0, today_max: 30, today_until: null, blocked_until: null, organization_waiting: false, organization_again: null },
    contacts: [{ type: 'email', value: 'lan@example.com' }], problem: yes, exam: yes, organization: { ...yes, needs_proof: true }, ...changes,
});
let answers: Record<string, unknown>;

beforeEach(() => {
    localStorage.clear();
    Element.prototype.scrollIntoView = jest.fn();
    window.scrollTo = jest.fn();
    (globalThis as { CSS?: unknown }).CSS = { escape: (s: string) => s.replace(/\./g, '\\.') };
    mockUser = { username: 'lan' };
    answers = { '/suggestions/eligibility': eligibility() };
    get.mockReset().mockImplementation(async (url: string) => {
        const key = Object.keys(answers).find(k => url.startsWith(k));
        return { data: key ? answers[key] : { data: [], categories: [{ id: 3, name: 'Provincial' }], places: [] } };
    });
    post.mockReset();
});

const show = (ui: React.ReactElement) => render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{ui}</QueryClientProvider>);

describe('SuggestEntry', () => {
    it('leads who may to the form', async () => {
        show(<SuggestEntry kind="exam" />);
        expect(await screen.findByRole('link', { name: en.SuggestEntry.exam })).toHaveAttribute('href', '/suggest?kind=exam');
    });
    it('tells who may not what is missing, on focus and tap', async () => {
        answers['/suggestions/eligibility'] = eligibility({ rating: 1320, problem: no });
        show(<SuggestEntry kind="problem" />);
        const button = screen.getByRole('button', { name: en.SuggestEntry.problem });
        expect(button).toHaveAttribute('aria-disabled', 'true');
        await waitFor(() => expect(screen.getByRole('note', { hidden: true })).toHaveTextContent('80 short'));
        expect(screen.getByRole('note', { hidden: true })).toHaveClass('hidden');
        fireEvent.focus(button);
        expect(screen.getByRole('note')).not.toHaveClass('hidden');
        fireEvent.keyDown(button, { key: 'Escape' });
        expect(screen.getByRole('note', { hidden: true })).toHaveClass('hidden');
        fireEvent.click(button);
        expect(screen.getByRole('note')).toHaveTextContent('1400');
    });
    it('asks a guest to sign in without asking the server', () => {
        mockUser = null;
        show(<SuggestEntry kind="problem" />);
        fireEvent.click(screen.getByRole('button'));
        expect(screen.getByRole('link', { name: en.SuggestEntry.signIn })).toHaveAttribute('href', '/login?next=%2Fsuggest%3Fkind%3Dproblem');
        expect(get).not.toHaveBeenCalled();
    });
    it('says that there is no rating yet instead of counting from 0', async () => {
        answers['/suggestions/eligibility'] = eligibility({ rating: null, rated: false, problem: no });
        show(<SuggestEntry kind="problem" />);
        expect(await screen.findByText(en.SuggestEntry.unrated)).toBeInTheDocument();
    });
    it('shows a teacher below blue the way with a proof', async () => {
        show(<SuggestEntry kind="organization" />);
        expect(await screen.findByText(en.SuggestEntry.withProof)).toHaveAttribute('href', '/suggest/organization');
    });
});

describe('SuggestForm', () => {
    const type = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

    it('sends a written problem with a contact that needed no typing, once', async () => {
        const onSent = jest.fn();
        post.mockResolvedValue({ data: { id: 12 } });
        show(<SuggestForm kind="problem" user="lan" eligibility={eligibility()} onSent={onSent} />);
        type(en.Suggest.fields.name, 'Chia kẹo');
        fireEvent.click(screen.getByLabelText(en.Suggest.modes.text));
        fireEvent.change(screen.getByRole('textbox', { name: en.Suggest.fields.statement }), { target: { value: 'Task' } });
        const send = screen.getByRole('button', { name: en.Suggest.send });
        await act(async () => { fireEvent.click(send); fireEvent.click(send); });
        expect(post).toHaveBeenCalledTimes(1);
        expect(post).toHaveBeenCalledWith('/suggestions', expect.objectContaining({
            kind: 'problem', contacts: [{ type: 'email', value: 'lan@example.com' }],
            content: { problem: expect.objectContaining({ name: 'Chia kẹo', statement: 'Task' }) },
        }));
        expect(onSent).toHaveBeenCalledWith(12);
        expect(screen.getByLabelText(en.Suggest.fields.name)).toHaveValue('');
    });

    it('keeps the text when sending fails, and when the page is opened again', async () => {
        post.mockRejectedValue({ response: { status: 400, data: { error: 'x', code: 'statement_required', field: 'statement' } } });
        const { unmount } = show(<SuggestForm kind="problem" user="lan" eligibility={eligibility()} onSent={jest.fn()} />);
        type(en.Suggest.fields.name, 'Chia kẹo');
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: en.Suggest.send })); });
        expect(screen.getAllByText(en.Suggest.errors.statement_required).length).toBeGreaterThan(0);
        expect(screen.getByLabelText(en.Suggest.fields.name)).toHaveValue('Chia kẹo');
        unmount();
        show(<SuggestForm kind="problem" user="lan" eligibility={eligibility()} onSent={jest.fn()} />);
        expect(screen.getByLabelText(en.Suggest.fields.name)).toHaveValue('Chia kẹo');
    });

    it('refuses a PDF over 20 MB before uploading and offers the link', async () => {
        const { container } = show(<SuggestForm kind="problem" user="lan" eligibility={eligibility()} onSent={jest.fn()} />);
        const file = new File(['x'], 'de.pdf', { type: 'application/pdf' });
        Object.defineProperty(file, 'size', { value: (20 << 20) + 1 });
        fireEvent.change(container.querySelector('input[type=file][accept*=pdf]')!, { target: { files: [file] } });
        expect(await screen.findByRole('alert')).toHaveTextContent('20 MB');
        expect(screen.getByPlaceholderText(/drive\.google/)).toBeInTheDocument();
        expect(post).not.toHaveBeenCalled();
    });

    it('replaces typed text by a file only when asked to, and takes no PDF', async () => {
        const { container } = show(<SuggestForm kind="problem" user="lan" eligibility={eligibility()} onSent={jest.fn()} />);
        fireEvent.click(screen.getByLabelText(en.Suggest.modes.text));
        const box = screen.getByRole('textbox', { name: en.Suggest.fields.statement });
        fireEvent.change(box, { target: { value: 'typed' } });
        const open = async (text: string) => {
            const file = new File([text], 'de.md');
            Object.defineProperty(file, 'slice', { value: () => ({ text: async () => text }) });
            await act(async () => { fireEvent.change(container.querySelector('input[accept*=markdown]')!, { target: { files: [file] } }); });
        };
        await open('%PDF-1.4');
        expect(mockConfirm).not.toHaveBeenCalled();
        mockConfirm.mockResolvedValueOnce(false);
        await open('from the file');
        expect(box).toHaveValue('typed');
        mockConfirm.mockResolvedValueOnce(true);
        await open('from the file');
        expect(box).toHaveValue('from the file');
    });

    it('stops at a limit and says when to go on', () => {
        show(<SuggestForm kind="problem" user="lan" eligibility={eligibility({ problem: { ok: false, reason: 'limit_waiting' } })} onSent={jest.fn()} />);
        expect(screen.getByRole('alert')).toHaveTextContent('You have 5 suggestions waiting');
        expect(screen.getByRole('button', { name: en.Suggest.send })).toBeDisabled();
    });

    it('takes a proposed category, points and the order of problems of an exam', async () => {
        post.mockResolvedValue({ data: { id: 1 } });
        show(<SuggestForm kind="exam" user="lan" eligibility={eligibility()} onSent={jest.fn()} />);
        type(en.Suggest.fields.examName, 'HSG');
        type(en.Suggest.fields.date, '2026-03-05');
        type(en.Suggest.fields.category, 'new');
        type(en.Suggest.fields.newCategory, 'Olympic 30/4');
        type(en.Suggest.fields.name, 'A');
        type(en.Suggest.fields.points, '7');
        fireEvent.click(screen.getByRole('button', { name: en.Suggest.addProblem }));
        const items = screen.getAllByRole('listitem');
        const second = items.find(i => within(i).queryByRole('heading', { name: 'Problem 2' }))!;
        fireEvent.change(within(second).getByLabelText(en.Suggest.fields.name), { target: { value: 'B' } });
        expect(within(second).getByLabelText(en.Suggest.fields.points)).toHaveValue('7');
        fireEvent.click(screen.getByRole('button', { name: 'Move Problem 2 up' }));
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: en.Suggest.send })); });
        const sent = post.mock.calls[0][1].content.exam;
        expect(sent).toMatchObject({ name: 'HSG', date: '2026-03-05', category_name: 'Olympic 30/4' });
        expect(sent.problems.map((p: { name: string }) => p.name)).toEqual(['B', 'A']);
    });
});

describe('AcceptForm', () => {
    it('proposes codes that differ', () => {
        expect(codesOf(['Chia kẹo', 'Chia kẹo', '???'])).toEqual(['chia_keo', 'chia_keo_2', 'problem']);
        const long = codesOf(['x'.repeat(40), 'x'.repeat(40)]);
        expect(long).toEqual(['x'.repeat(28), `${'x'.repeat(25)}_2`]);
    });
    it('sends the confirmed code and shows a refusal beside it', async () => {
        mockUser = { username: 'setter', permissions: [] };
        post.mockRejectedValueOnce({ response: { status: 409, data: { error: 'x', code: 'code_taken' } } }).mockResolvedValueOnce({ data: { result_id: 1, result_code: 'keo', notes: [] } });
        const onDone = jest.fn();
        show(<AcceptForm onDone={onDone} detail={{ version: 2, suggestion: { id: 9, kind: 'problem' }, content: { problem: { name: 'Chia kẹo', statement_file: {}, archive: {} } } } as unknown as SuggestionDetail} />);
        const code = screen.getByLabelText(en.Suggest.review.code);
        expect(code).toHaveValue('chia_keo');
        const accept = screen.getByRole('button', { name: en.Suggest.review.acceptDraft });
        await act(async () => { fireEvent.click(accept); });
        expect(code).toHaveAttribute('aria-invalid', 'true');
        fireEvent.change(code, { target: { value: 'keo' } });
        await act(async () => { fireEvent.click(accept); });
        expect(post).toHaveBeenLastCalledWith('/admin/suggestion/9/accept', expect.objectContaining({ version: 2, code: 'keo', points: 2 }));
        expect(onDone).toHaveBeenCalled();
    });
});

describe('AdminOverview', () => {
    const item = { title: 'Chia kẹo', sender: 'lan', since: '2026-12-01T00:00:00Z', link: '/admin/suggestions/9' };
    it('shows only what waits, and the direction in words', async () => {
        answers['/admin/overview'] = {
            waiting: [{ kind: 'problem', count: 1, items: [item], link: '/admin/suggestions?kind=problem' }, { kind: 'ticket', count: 0, items: [], link: '/admin/tickets' }],
            trends: { days: 7, submissions: { now: 1200, before: 1000 }, active: { now: 5, before: 10 } },
        };
        show(<AdminOverview />);
        expect(await screen.findByText('Chia kẹo')).toBeInTheDocument();
        expect(screen.queryByText(en.Overview.kinds.ticket)).not.toBeInTheDocument();
        expect(screen.getByText('up 20%')).toBeInTheDocument();
        expect(screen.getByText('down 50%')).toBeInTheDocument();
    });
    it('says so in one line when nothing waits', async () => {
        answers['/admin/overview'] = { waiting: [] };
        show(<AdminOverview />);
        expect(await screen.findByText(en.Overview.nothing)).toBeInTheDocument();
        expect(screen.queryByText(en.Overview.trends)).not.toBeInTheDocument();
    });
});

describe('OrganizationOverview', () => {
    it('shows the trends and questions of the organization', async () => {
        answers['/organization/9/overview'] = {
            name: 'CLB Tin', rights: { problems: false, contests: true }, trends: { days: 7, submissions: { now: 12, before: 10 }, active: { now: 3, before: 3 } },
            waiting: [{ kind: 'clarification', count: 1, items: [{ title: 'Đề sai?', sender: 'lan', since: '2026-12-01T00:00:00Z', link: '/contest/x' }], link: '' }],
        };
        show(<OrganizationOverview organizationId={9} />);
        expect(await screen.findByText('Đề sai?')).toBeInTheDocument();
        expect(screen.getByText('up 20%')).toBeInTheDocument();
    });
});

describe('OrganizationForm', () => {
    it('derives the address, asks for the proof and keeps the text when it is refused', async () => {
        post.mockRejectedValueOnce({ response: { status: 400, data: { error: 'x', code: 'proof_required', field: 'proof' } } });
        show(<OrganizationForm user="lan" eligibility={eligibility()} onSent={jest.fn()} />);
        const fill = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });
        fill(en.Suggest.fields.organizationName, 'Lớp Tin');
        expect(screen.getByLabelText(en.Suggest.fields.slug)).toHaveValue('lop-tin');
        fill(en.Suggest.fields.about, 'a'.repeat(50));
        fill(en.Suggest.fields.purpose, 'b'.repeat(30));
        await act(async () => { fireEvent.submit(screen.getByLabelText(en.Suggest.fields.slug).closest('form')!); });
        expect(post).toHaveBeenCalledWith('/suggestions', expect.objectContaining({ kind: 'organization', content: { organization: expect.objectContaining({ name: 'Lớp Tin', slug: 'lop-tin' }) } }));
        expect(screen.getAllByText(en.Suggest.errors.proof_required).length).toBeGreaterThan(0);
        expect(screen.getByLabelText(en.Suggest.fields.organizationName)).toHaveValue('Lớp Tin');
    });
});

describe('own problems of an organization', () => {
    it('is created at once without them, and waits with them', async () => {
        post.mockResolvedValueOnce({ data: { id: 5, organization_id: 7 } }).mockResolvedValueOnce({ data: { id: 6 } });
        const onSent = jest.fn();
        show(<OrganizationForm user="lan" eligibility={eligibility({ organization: { ...yes, at_once: true } })} onSent={onSent} />);
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: en.Suggest.createNow })); });
        expect(onSent).toHaveBeenLastCalledWith(5, 7);
        fireEvent.click(screen.getByLabelText(en.Suggest.ownProblemsYes));
        expect(screen.getByText(en.Suggest.hints.ownProblems)).toBeInTheDocument();
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: en.Suggest.sendRequest })); });
        expect(post).toHaveBeenLastCalledWith('/suggestions', expect.objectContaining({ content: { organization: expect.objectContaining({ problems: true }) } }));
        expect(onSent).toHaveBeenLastCalledWith(6, undefined);
    });
    it.each([
        ['organization', { organization: { name: 'Lớp', slug: 'lop', problems: true } }, en.Suggest.review.acceptOrganization, { version: 2, slug: 'lop', allow_problems: false }],
        ['org_problems', { right: { organization_id: 4, name: 'Lớp', reason: 'x' } }, en.Suggest.review.acceptRight, { version: 2 }],
    ])('a reviewer decides on it: %s', async (kind, content, button, input) => {
        mockUser = { username: 'admin', permissions: [] };
        post.mockResolvedValueOnce({ data: { result_id: 4, result_code: 'lop', notes: [] } });
        show(<AcceptForm onDone={jest.fn()} detail={{ version: 2, suggestion: { id: 9, kind }, content } as unknown as SuggestionDetail} />);
        if (kind === 'organization') {
            const box = screen.getByRole('checkbox');
            expect(box).toBeChecked();
            fireEvent.click(box);
        }
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: button })); });
        expect(post).toHaveBeenLastCalledWith('/admin/suggestion/9/accept', input);
    });
});

describe('ReviewPage', () => {
    const detail = (version: number) => ({
        version, mine: false, reviewer: true, files: {}, files_deleted: false, events: [], contacts: [{ type: 'zalo', value: '0900' }],
        suggestion: { id: 9, kind: 'problem', state: 'waiting', title: 'Chia kẹo', author: 'lan', sent_at: '2026-12-01T00:00:00Z', comment: '', editable: false, public: false, spam: false },
        content: { problem: { name: 'Chia kẹo', statement: 'Task', statement_file: {}, archive: {} } },
    });
    it('words what the package said in the accepted problem', async () => {
        mockUser = { username: 'setter', permissions: [] };
        const waiting = detail(1);
        answers['/suggestion/9'] = { ...waiting, drafts: [], suggestion: { ...waiting.suggestion, state: 'accepted', result_id: 4, result_code: 'keo' }, notes: [
            { code: 'package_note', problem: 'keo', message: { code: 'pictures_left_out', args: { files: 'old.eps' }, text: 'raw' } },
            { code: 'package_note', problem: 'keo', message: { code: 'of_a_newer_server', args: {}, text: 'The text of the server' } },
        ] };
        show(<ReviewPage />);
        expect(await screen.findByText(/old\.eps/)).toBeInTheDocument();
        expect(screen.queryByText('raw')).not.toBeInTheDocument();
        expect(screen.getByText('The text of the server')).toBeInTheDocument();
    });
    it('sends the decision with the message and the version, and keeps the message when the suggestion changed', async () => {
        mockUser = { username: 'setter', permissions: [] };
        answers['/suggestion/9'] = detail(1);
        post.mockRejectedValueOnce({ response: { status: 409, data: { error: 'x', code: 'changed' } } }).mockResolvedValueOnce({ data: {} });
        show(<ReviewPage />);
        fireEvent.change(await screen.findByLabelText(en.Suggest.review.comment), { target: { value: 'No tests' } });
        answers['/suggestion/9'] = detail(2);
        const decline = () => act(async () => { fireEvent.click(screen.getByRole('button', { name: en.Suggest.review.decline })); });
        await decline();
        expect(post).toHaveBeenLastCalledWith('/admin/suggestion/9/decision', expect.objectContaining({ action: 'decline', comment: 'No tests', version: 1 }));
        await waitFor(() => expect(get.mock.calls.filter(([url]) => url === '/suggestion/9').length).toBeGreaterThan(1));
        expect(screen.getByLabelText(en.Suggest.review.comment)).toHaveValue('No tests');
        await decline();
        expect(post).toHaveBeenLastCalledWith('/admin/suggestion/9/decision', expect.objectContaining({ version: 2 }));
    });
});
