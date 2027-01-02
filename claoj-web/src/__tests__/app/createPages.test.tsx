import { act, fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { toast } from 'sonner';
import api from '@/lib/api';
import CreateContestPage from '@/app/[locale]/admin/contests/create/page';
import CreateProblemPage from '@/app/[locale]/admin/problems/create/page';
import OrganizationProblemCreatePage from '@/app/[locale]/organization/[id]/problem/new/page';

const mockPush = jest.fn();
jest.mock('next/navigation', () => ({ useRouter: () => ({ push: mockPush }), useParams: () => ({ id: '4-lop' }), useSearchParams: () => new URLSearchParams('start=blank') }));
jest.mock('@/navigation', () => ({ Link: ({ children }: { children: React.ReactNode }) => <a>{children}</a> }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn() }, apiErrorMessage: jest.fn() }));
jest.mock('@/lib/adminApi', () => ({
    adminContestApi: { create: async () => ({ data: { contest: { key: 'c1' } } }) },
    adminProblemApi: { create: async () => ({ data: { problem: { code: 'p1' } } }) },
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
beforeEach(() => jest.clearAllMocks());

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
    await expect(mockProblemForm.mock.lastCall[0].onSubmit({})).rejects.toBe(refusal);
    expect(toast.error).not.toHaveBeenCalled();
    expect(mockPush).not.toHaveBeenCalled();
});

it('leads a problem whose statement is a PDF to the upload of it', async () => {
    mockPerms = ['judge.edit_own_problem'];
    await send(<CreateProblemPage />, { pdf_later: true });
    expect(mockPush).toHaveBeenCalledWith('/admin/problems/p1/edit?part=statement');
    expect(toast.success).toHaveBeenCalledWith('problems.createdPdf');
});
