import { act, fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { adminProblemApi } from '@/lib/adminApi';
import { problemToFormData } from '@/lib/adminForms';
import { ProblemFrame } from '@/components/admin/problem-steps/ProblemFrame';
import ProblemDataPage from '@/app/[locale]/admin/problems/[code]/data/page';
import type { AdminProblemDetail } from '@/types';

let mockQuery = '';
const mockRedirect = jest.fn();
jest.mock('next-intl', () => ({ useTranslations: (ns: string) => Object.assign((key: string) => `${ns}.${key}`.replace('Admin.', ''), { has: () => true }), useLocale: () => 'vi' }));
jest.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams(mockQuery) }));
jest.mock('@/navigation', () => ({
    Link: ({ href, children }: { href: string; children: React.ReactNode }) => <a href={href}>{children}</a>,
    useRouter: () => ({}), redirect: (to: object) => mockRedirect(to),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(async () => ({ data: { data: [] } })) } }));
jest.mock('@/lib/adminApi', () => ({ adminProblemApi: { update: jest.fn(async () => ({})) } }));
jest.mock('@/lib/publicSearch', () => ({ fetchPublicLicenses: jest.fn(async () => ({ data: [] })) }));
jest.mock('@/components/ui/MathRenderer', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/admin/CloneProblemModal', () => ({ CloneProblemModal: () => null }));
jest.mock('@/components/admin/problem-data', () => ({ PdfTab: () => null }));
jest.mock('@/components/admin/problem-steps/TestsPart', () => ({ TestsPart: () => <input aria-label="a test being typed" /> }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { permissions: [] } }) }));
const mockConfirm = jest.fn(async () => true);
const mockInfo = jest.fn();
jest.mock('sonner', () => ({ toast: { info: (m: string) => mockInfo(m), success: jest.fn(), error: jest.fn() } }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const problem = {
    id: 1, code: 'a', name: 'A', description: 'd', points: 2, time_limit: 1, memory_limit: 262144, partial: true, is_public: false, can_publish: true, can_hide: true,
    missing: [], author_ids: [], curator_ids: [], tester_ids: [], type_ids: [], allowed_lang_ids: [1], organization_ids: [], banned_user_ids: [],
    authors: [], curators: [], testers: [], banned_users: [], pdf_url: '',
} as unknown as AdminProblemDetail;
const mockSave = jest.fn(async () => {});
const client = new QueryClient();
const frame = (more: Partial<AdminProblemDetail> = {}) => {
    const shown = { ...problem, ...more };
    return <QueryClientProvider client={client}><ProblemFrame problem={shown} initialData={problemToFormData(shown)} onSubmit={mockSave} /></QueryClientProvider>;
};
const show = async (more?: Partial<AdminProblemDetail>) => { const view = render(frame(more)); await act(async () => {}); return view; };

beforeEach(() => { mockQuery = ''; jest.clearAllMocks(); window.scrollTo = jest.fn(); });

it.each([
    [{ missing: [] }, 'parts.statement'],
    [{ missing: ['tests'] }, 'parts.tests'],
    [{ missing: ['languages', 'tests'] }, 'parts.settings'],
])('opens %j where something is missing', async (more, part) => {
    await show(more as Partial<AdminProblemDetail>);
    expect(document.querySelector('[aria-current=step]')).toHaveTextContent(part);
});

it('stays in the part when what was missing is there', async () => {
    const view = await show({ missing: ['tests'] });
    view.rerender(frame());
    expect(document.querySelector('[aria-current=step]')).toHaveTextContent('parts.tests');
});

it('keeps what is typed in a part that was left, and its address', async () => {
    const view = await show({ missing: ['tests'] });
    fireEvent.change(screen.getByLabelText('a test being typed'), { target: { value: '1 2' } });
    fireEvent.click(screen.getByRole('button', { name: /parts.settings/ }));
    expect(window.location.search).toBe('?part=settings');
    mockQuery = 'part=settings';
    view.rerender(frame({ missing: ['tests'] }));
    expect(screen.getByLabelText('a test being typed')).not.toBeVisible();
    expect(screen.getByLabelText('a test being typed')).toHaveValue('1 2');
});

it('saves, then publishes only what is ready, and asks before hiding', async () => {
    mockQuery = 'part=publish';
    const publish = () => screen.getByRole('button', { name: 'problemSteps.publish' });
    const view = await show({ missing: ['tests'] });
    expect(publish()).toBeDisabled();
    view.rerender(frame());
    expect(publish()).toBeEnabled();
    const name = document.getElementById('problem-name')!;
    const saveAndPublish = () => act(async () => { fireEvent.click(screen.getByRole('button', { name: 'problemSteps.savePublish' })); });
    fireEvent.change(name, { target: { value: '' } });
    await saveAndPublish();
    expect(mockSave).not.toHaveBeenCalled();
    fireEvent.change(name, { target: { value: 'B' } });
    mockSave.mockRejectedValueOnce(new Error());
    await saveAndPublish();
    expect(adminProblemApi.update).not.toHaveBeenCalled();
    await saveAndPublish();
    expect(mockSave).toHaveBeenLastCalledWith(expect.objectContaining({ name: 'B' }), expect.anything());
    expect(adminProblemApi.update).toHaveBeenLastCalledWith('a', { is_public: true });
    view.rerender(frame({ is_public: true }));
    mockConfirm.mockResolvedValueOnce(false);
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'problemSteps.hide' })); });
    expect(adminProblemApi.update).toHaveBeenCalledTimes(1);
});

it('says that it did not publish when the save moves the problem to a new code', async () => {
    mockQuery = 'part=publish';
    await show();
    fireEvent.change(document.getElementById('problem-code')!, { target: { value: 'b' } });
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'problemSteps.savePublish' })); });
    expect(mockSave).toHaveBeenCalledWith(expect.objectContaining({ code: 'b' }), expect.anything());
    expect(adminProblemApi.update).not.toHaveBeenCalled();
    expect(mockInfo).toHaveBeenCalledWith('problemSteps.movedNotPublished');
});

it.each([[{ can_publish: false }, 'problemSteps.noRight'], [{ can_publish: false, draft_only: true }, 'problemSteps.staffDecides']])('says who decides with %j', async (more, words) => {
    mockQuery = 'part=publish';
    await show(more);
    expect(screen.getByText(words)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'problemSteps.publish' })).toBeNull();
});

it.each([[undefined, 'tests'], ['pdf', 'statement']])('leads the old address with tab=%s to its part', async (tab, part) => {
    await ProblemDataPage({ params: Promise.resolve({ locale: 'vi', code: 'a' }), searchParams: Promise.resolve({ tab }) });
    expect(mockRedirect).toHaveBeenCalledWith({ href: `/admin/problems/a/edit?part=${part}`, locale: 'vi' });
});

it('shows the notes of an import until they are dismissed', async () => {
    sessionStorage.setItem('package-notes:a', JSON.stringify(['a note']));
    const view = await show();
    fireEvent.click(screen.getByRole('button', { name: 'problemSteps.dismissNotes' }));
    expect(screen.queryByText('a note')).toBeNull();
    view.unmount();
    await show();
    expect(screen.queryByText('a note')).toBeNull();
});
