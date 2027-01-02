import { act, fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { toast } from 'sonner';
import api from '@/lib/api';
import CreateContestPage from '@/app/[locale]/admin/contests/create/page';
import CreateProblemPage from '@/app/[locale]/admin/problems/create/page';
import OrganizationProblemCreatePage from '@/app/[locale]/organization/[id]/problem/new/page';

const mockPush = jest.fn();
const mockCreate = jest.fn();
const mockUploadPdf = jest.fn();
jest.mock('next/navigation', () => ({ useRouter: () => ({ push: mockPush }), useParams: () => ({ id: '4-lop' }), useSearchParams: () => new URLSearchParams('start=blank') }));
jest.mock('@/navigation', () => ({ useRouter: () => ({ push: mockPush }), Link: ({ children }: { children: React.ReactNode }) => <a>{children}</a> }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn() }, apiErrorMessage: jest.fn() }));
jest.mock('@/lib/adminApi', () => ({
    adminContestApi: { create: async () => ({ data: { contest: { key: 'c1' } } }) },
    adminProblemApi: { create: (data: object) => mockCreate(data) },
    adminProblemDataApi: { uploadPdf: (code: string, file: File) => mockUploadPdf(code, file) },
}));
jest.mock('@/lib/adminForms', () => ({ contestFormToCreate: (d: object) => d, problemFormToCreate: (d: object) => d }));
let mockPerms: string[] = [];
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { username: 'thay', permissions: mockPerms } }) }));
// Each form is a button that sends what the test chose.
let mockSent: object = {};
const mockProblemForm = jest.fn();
const mockForm = ({ onSubmit }: { onSubmit: (data: object) => unknown }) => <button onClick={() => { Promise.resolve(onSubmit(mockSent)).catch(() => {}); }}>send</button>;
jest.mock('@/components/admin/ContestForm', () => ({ __esModule: true, default: (props: Parameters<typeof mockForm>[0]) => mockForm(props) }));
jest.mock('@/components/admin/ProblemForm', () => ({ __esModule: true, default: (props: Parameters<typeof mockForm>[0]) => { mockProblemForm(props); return mockForm(props); } }));

const send = async (page: React.ReactElement, data: object = {}) => {
    mockSent = data;
    render(<QueryClientProvider client={new QueryClient()}>{page}</QueryClientProvider>);
    const button = await screen.findByRole('button', { name: 'send' });
    await act(async () => { fireEvent.click(button); });
};
beforeEach(() => {
    jest.resetAllMocks();
    mockCreate.mockResolvedValue({ data: { problem: { code: 'p1' } } });
    mockUploadPdf.mockResolvedValue({});
});

it.each([[['judge.edit_own_problem'], '/admin/problems/p1/edit?part=settings', 'statement'], [[], '/problem/p1', undefined]])('leads a new problem on, with %j', async (perms, address, part) => {
    mockPerms = perms;
    await send(<CreateProblemPage />);
    expect(mockPush).toHaveBeenCalledWith(address);
    expect(toast.success).toHaveBeenCalledWith('problems.createdNext');
    // Who cannot come back fills everything in at once.
    expect(mockProblemForm.mock.lastCall[0].part).toBe(part);
});

it.each([[false, 'contests.createdNext'], [true, 'contests.createdVisible']])('leads a new contest (visible: %s) to its page', async (is_visible, message) => {
    await send(<CreateContestPage />, { is_visible });
    expect(mockPush).toHaveBeenCalledWith('/contest/c1');
    expect(toast.success).toHaveBeenCalledWith(message);
});

it.each([
    [['judge.create_organization_problem', 'judge.edit_own_problem'], '/admin/problems/p1/edit?part=settings'],
    [['judge.create_organization_problem'], '/problem/p1'],
    // The organization has the right.
    [[], '/admin/problems/p1/edit?part=settings'],
])('leads a problem of an organization on, with %j', async (perms, address) => {
    mockPerms = perms;
    (api.get as jest.Mock).mockResolvedValue({ data: { id: 4, slug: 'lop', name: 'Lớp', user_id: 1, viewer_is_admin: true, viewer_rights: { problems: true, contests: true } } });
    (api.post as jest.Mock).mockResolvedValue({ data: { problem: { code: 'p1' } } });
    await send(<OrganizationProblemCreatePage />);
    expect(mockPush).toHaveBeenCalledWith(address);
    // The form takes KB.
    expect(mockProblemForm).toHaveBeenCalledWith(expect.objectContaining({ initialData: expect.objectContaining({ memory_limit: 262144 }) }));
});

it('leaves it to the form to say why a problem was not saved', async () => {
    mockPerms = [];
    (api.get as jest.Mock).mockResolvedValue({ data: { id: 4, slug: 'lop', name: 'Lớp', user_id: 1, viewer_is_admin: true, viewer_rights: { problems: true, contests: true, prefix: 'lop_' } } });
    const refusal = { response: { data: { code: 'code_prefix', field: 'code', prefix: 'lop_', error: 'x' } } };
    (api.post as jest.Mock).mockRejectedValue(refusal);
    await send(<OrganizationProblemCreatePage />);
    await expect(mockProblemForm.mock.lastCall[0].onSubmit({}, {})).rejects.toBe(refusal);
    expect(toast.error).not.toHaveBeenCalled();
    expect(mockPush).not.toHaveBeenCalled();
});

describe('a problem whose statement is a PDF', () => {
    const file = new File(['%PDF-'], 'de.pdf');
    const open = async (page: React.ReactElement) => {
        render(<QueryClientProvider client={new QueryClient()}>{page}</QueryClientProvider>);
        await screen.findByRole('button', { name: 'send' });
        await act(async () => { await mockProblemForm.mock.lastCall[0].onSubmit({ pdf_later: true }, {}, file); });
    };
    beforeEach(() => { mockPerms = ['judge.edit_own_problem', 'judge.create_organization_problem']; });

    it('gets it in the same go', async () => {
        await open(<CreateProblemPage />);
        expect(mockUploadPdf).toHaveBeenCalledWith('p1', file);
        expect(mockPush).toHaveBeenCalledWith('/admin/problems/p1/edit?part=settings');
    });

    it.each([['of staff', <CreateProblemPage key="1" />], ['of an organization', <OrganizationProblemCreatePage key="2" />]])('is made once, however often the PDF fails, on the page %s', async (_, page) => {
        (api.get as jest.Mock).mockResolvedValue({ data: { id: 4, slug: 'lop', name: 'Lớp', user_id: 1, viewer_rights: { problems: true } } });
        (api.post as jest.Mock).mockResolvedValue({ data: { problem: { code: 'p1' } } });
        mockUploadPdf.mockRejectedValue(new Error('offline'));
        await open(page);
        const made = mockCreate.mock.calls.length + (api.post as jest.Mock).mock.calls.length;
        expect(made).toBe(1);
        expect(mockPush).not.toHaveBeenCalled();
        expect(screen.queryByRole('button', { name: 'send' })).toBeNull();
        expect(screen.getByRole('alert')).toHaveTextContent('pdf.notSent');
        const leave = () => { const e = new Event('beforeunload', { cancelable: true }); window.dispatchEvent(e); return e.defaultPrevented; };
        expect(leave()).toBe(true);
        const press = (name: string) => act(async () => { fireEvent.click(screen.getByRole('button', { name })); });
        await press('again');
        expect(screen.getByRole('alert')).toBeInTheDocument();
        await press('openProblem');
        expect(mockPush).toHaveBeenLastCalledWith('/admin/problems/p1/edit?part=statement');
        mockUploadPdf.mockResolvedValue({});
        await press('again');
        expect(mockPush).toHaveBeenLastCalledWith('/admin/problems/p1/edit?part=settings');
        expect(mockCreate.mock.calls.length + (api.post as jest.Mock).mock.calls.length).toBe(made);
        expect(leave()).toBe(false);
    });
});
