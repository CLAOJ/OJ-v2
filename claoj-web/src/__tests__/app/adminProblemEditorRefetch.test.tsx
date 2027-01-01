import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import { adminProblemApi } from '@/lib/adminApi';
import ProblemForm from '@/components/admin/ProblemForm';
import EditProblemPage from '../../app/[locale]/admin/problems/[code]/edit/page';

jest.mock('next-intl', () => ({
    useTranslations: () => {
        const translate = (key: string) => key;
        return Object.assign(translate, { rich: (key: string) => key });
    },
    useLocale: () => 'en',
}));
jest.mock('next/navigation', () => ({
    useParams: () => ({ code: 'aplusb' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn(), prefetch: jest.fn(), back: jest.fn() }),
    usePathname: () => '/admin/problems/aplusb/edit',
    useSearchParams: () => new URLSearchParams(),
}));
// The global setup stubs Link as a bare jest.fn(), which renders nothing; the
// editor page's back links need a real element.
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: { href: string; children?: React.ReactNode }) => (
        <a href={typeof href === 'string' ? href : '#'} {...rest}>{children}</a>
    ),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn(), prefetch: jest.fn(), back: jest.fn() }),
}));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), put: jest.fn(), post: jest.fn(), delete: jest.fn() },
}));
jest.mock('@/lib/adminApi', () => ({
    adminProblemApi: { detail: jest.fn(), update: jest.fn() },
    adminUserApi: { detail: jest.fn() },
    adminOrganizationApi: { list: jest.fn() },
}));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: { id: 1, is_staff: true, is_superuser: true, permissions: [] } }),
}));
// react-markdown ships ESM only and is not transformed here; the preview pane
// is not what this test is about.
jest.mock('@/components/ui/MathRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => <div data-testid="markdown-preview">{content}</div>,
}));

const apiGet = api.get as jest.Mock;
const problemApi = adminProblemApi as unknown as Record<'detail', jest.Mock>;

const problem = {
    id: 1,
    code: 'aplusb',
    name: 'A plus B',
    description: 'Add two numbers.',
    points: 10,
    partial: false,
    is_public: true,
    time_limit: 1,
    memory_limit: 256,
    group_id: null,
    type_ids: [],
    author_ids: [],
    allowed_lang_ids: [],
    is_manually_managed: false,
    pdf_url: '',
    source: '',
    date: null,
    license_id: null,
    og_image: '',
    summary: '',
    is_full_markup: false,
    submission_source_visibility_mode: 'all',
    testcase_visibility_mode: 'all',
    is_organization_private: false,
    organization_ids: [],
    banned_user_ids: [],
    suggester_id: null,
    curator_ids: [],
    tester_ids: [],
    authors: [],
    curators: [],
    testers: [],
    banned_users: [],
};

const renderWithQuery = (ui: React.ReactElement) => {
    const client = new QueryClient({
        defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    return { client, ...render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>) };
};

beforeEach(() => {
    jest.clearAllMocks();
    // Taxonomy/licence reads inside ProblemForm.
    apiGet.mockResolvedValue({ data: { data: [] } });
});

describe('the problem editor and a failing refetch', () => {
    it('keeps the form mounted with the unsaved edit', async () => {
        problemApi.detail
            .mockResolvedValueOnce({ data: problem })
            .mockRejectedValueOnce(new Error('502 from a restart'));

        const { client } = renderWithQuery(<EditProblemPage />);

        const name = await screen.findByLabelText('problemNameLabel');
        expect(name).toHaveValue('A plus B');

        // The admin's unsaved edit.
        fireEvent.change(name, { target: { value: 'A plus B (edited)' } });
        expect(name).toHaveValue('A plus B (edited)');

        // A refocus/deploy refetches the detail; it fails while data is cached.
        await client.invalidateQueries({ queryKey: ['admin-problem-detail', 'aplusb'] });
        await waitFor(() => expect(problemApi.detail).toHaveBeenCalledTimes(2));

        // The form keeps the edit instead of being replaced by the error panel.
        expect(screen.getByLabelText('problemNameLabel')).toHaveValue('A plus B (edited)');
        expect(screen.queryByText('problems.loadFailed')).not.toBeInTheDocument();
    });

    it('still reports a read that never produced a problem', async () => {
        problemApi.detail.mockRejectedValueOnce({ response: { status: 500, data: {} } });

        renderWithQuery(<EditProblemPage />);

        expect(await screen.findByText('problems.loadFailed')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: /retry/ })).toBeInTheDocument();
    });
});

describe('the statement in the problem editor', () => {
    it.each([
        ['statement.pdf', false],
        ['', true],
    ])('with the PDF "%s" the text is required: %s', async (pdf_url, required) => {
        problemApi.detail.mockResolvedValueOnce({ data: { ...problem, description: '', pdf_url } });

        renderWithQuery(<EditProblemPage />);

        const statement = await screen.findByRole('textbox', { name: /^storyLabel/ });
        expect((statement as HTMLTextAreaElement).required).toBe(required);
        // The API stores a file name here, which a type="url" field would refuse to send.
        expect(screen.getByLabelText('pdfUrlLabel')).toBeValid();
    });

    it('asks for no text once a new problem has a PDF, as the API does', () => {
        renderWithQuery(<ProblemForm onSubmit={jest.fn()} />);
        expect(screen.getByRole('textbox', { name: /^storyLabel/ })).toBeRequired();
        fireEvent.change(screen.getByLabelText('pdfUrlLabel'), { target: { value: 'statement.pdf' } });
        expect(screen.getByRole('textbox', { name: /^storyLabel/ })).not.toBeRequired();
    });
});

it('shows the suggester of a draft only what they may change', async () => {
    apiGet.mockResolvedValue({ data: { data: [] } });
    problemApi.detail.mockResolvedValue({ data: { ...problem, is_public: false, suggester_id: 7, draft_only: true } });
    const { container } = renderWithQuery(<EditProblemPage />);
    await screen.findByDisplayValue('A plus B');
    expect(container.querySelector('#problem-code')).toHaveAttribute('readonly');
    for (const id of ['#problem-group', '#problem-authors', '#allowed-languages', 'input[name=source]']) {
        expect(container.querySelector(id)).toBeNull();
    }
    const links = screen.getAllByRole('link').map(a => a.getAttribute('href'));
    expect(links).toEqual(['/suggest/mine', '/problem/aplusb']);
});
