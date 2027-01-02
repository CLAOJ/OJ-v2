import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { adminProblemApi } from '@/lib/adminApi';
import { examplesOf, problemCheckApi, type ProblemCheck } from '@/lib/problemCheck';
import { emptyStatement, joinStatement } from '@/lib/statement';
import { PublishPart } from '@/components/admin/problem-steps/PublishPart';
import type { AdminProblemDetail } from '@/types';

jest.mock('next-intl', () => ({ useTranslations: (ns: string) => (key: string, values?: object) => `${ns}.${key}`.replace('Admin.', '') + (values ? ' ' + JSON.stringify(values) : '') }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: {} }));
jest.mock('@/lib/adminApi', () => ({ adminProblemApi: { update: jest.fn(async () => ({})) } }));
const mockConfirm = jest.fn(async () => true);
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const description = joinStatement({ ...emptyStatement(), story: 'Add.', examples: [{ input: '1 2', output: '3', note: '' }] });
const problem = { code: 'a', description, points: 2, time_limit: 1, is_public: false, can_publish: true, can_hide: true, missing: [], sample: 'ok', organization_ids: [] } as unknown as AdminProblemDetail;
const nothing: ProblemCheck = { missing: [], remarks: [], checked: ['sample', 'points'], skipped: [] };
let client: QueryClient;
// Until nothing is on its way, however busy the computer is.
const settle = () => act(async () => {
    do await new Promise(done => setTimeout(done, 5)); while (client.isFetching() || client.isMutating());
    await new Promise(done => setTimeout(done, 5)); // the last answer reaches the page in a tick of its own
});

async function show(check: Partial<ProblemCheck> = {}, more: Partial<AdminProblemDetail> = {}, dirty = false) {
    problemCheckApi.check = jest.fn(async () => ({ ...nothing, ...check }));
    const props = { onPart: jest.fn(), onSave: jest.fn(async () => true), onTimeLimit: jest.fn() };
    render(<QueryClientProvider client={client = new QueryClient({ defaultOptions: { queries: { retry: false } } })}><PublishPart problem={{ ...problem, ...more }} dirty={dirty} {...props} /></QueryClientProvider>);
    await settle();
    return props;
}
const press = async (name: RegExp) => { fireEvent.click(screen.getByRole('button', { name })); await settle(); };
beforeEach(() => jest.clearAllMocks());

it('reads the examples of the statement, and says when there are none to read', () => {
    expect(examplesOf(problem)).toEqual([{ input: '1 2', output: '3' }]);
    expect(examplesOf({ ...problem, description: '' })).toBeNull();
    expect(examplesOf({ ...problem, is_full_markup: true })).toBeNull();
});

it('goes by what the server finds now, and leads to it', async () => {
    const { onPart } = await show({ missing: ['tests'] });
    expect(problemCheckApi.check).toHaveBeenCalledWith('a', [{ input: '1 2', output: '3' }]);
    expect(screen.getByRole('button', { name: 'problemSteps.publish' })).toBeDisabled();
    await press(/nextDo.tests/);
    expect(onPart).toHaveBeenCalledWith('tests');
});

it('publishes with remarks, each with what to do about it', async () => {
    const { onPart, onTimeLimit } = await show({ remarks: [
        { code: 'time_limit', slowest: 0.5, limit: 0.8, propose: 1.5, language: 4 },
        { code: 'points', points: 100 },
    ], checked: [], skipped: ['examples'] });
    await press(/setLimit/);
    expect(onTimeLimit).toHaveBeenCalledWith(1.5, 4);
    await press(/open.settings/);
    expect(onPart).toHaveBeenCalledWith('settings');
    expect(screen.getByText(/problemCheck.skipped/)).toBeInTheDocument();
    await press(/problemSteps.publish$/);
    expect(mockConfirm).not.toHaveBeenCalled();
    expect(adminProblemApi.update).toHaveBeenCalledWith('a', { is_public: true });
});

it('asks once without a confirmed sample', async () => {
    await show({ remarks: [{ code: 'sample', state: 'none' }] }, { sample: 'none' });
    mockConfirm.mockResolvedValueOnce(false);
    await press(/problemSteps.publish$/);
    expect(adminProblemApi.update).not.toHaveBeenCalled();
    await press(/problemSteps.publish$/);
    expect(adminProblemApi.update).toHaveBeenCalledTimes(1);
});

it('saves first, and publishes nothing when that fails', async () => {
    const { onSave } = await show({}, {}, true);
    onSave.mockResolvedValueOnce(false);
    await press(/savePublish/);
    expect(adminProblemApi.update).not.toHaveBeenCalled();
    await press(/savePublish/);
    expect(adminProblemApi.update).toHaveBeenCalledWith('a', { is_public: true });
});

it('hides without saving', async () => {
    const { onSave } = await show({}, { is_public: true }, true);
    await press(/problemSteps.hide/);
    expect(onSave).not.toHaveBeenCalled();
    expect(adminProblemApi.update).toHaveBeenCalledWith('a', { is_public: false });
});

it('warns who could not publish it again, and offers nothing to who may not hide it', async () => {
    await show({}, { is_public: true, can_publish: false });
    await press(/problemSteps.hide/);
    expect(mockConfirm).toHaveBeenCalledWith('problemSteps.hideConfirmFinal');
    cleanup();
    await show({}, { is_public: true, can_publish: false, can_hide: false });
    expect(screen.queryByRole('button', { name: /problemSteps.hide/ })).toBeNull();
    expect(screen.getByText('problemSteps.noRightToHide')).toBeInTheDocument();
});

it('asks for the subtask only when every test is in one', async () => {
    await show({ remarks: [{ code: 'examples', examples: [1] }] });
    const add = problemCheckApi.addExamples = jest.fn()
        .mockRejectedValueOnce({ response: { data: { code: 'subtask_needed', subtasks: 3 } } })
        .mockResolvedValueOnce({ added: 1, judge_synced: true });
    await press(/addExamples/);
    fireEvent.change(screen.getByRole('combobox'), { target: { value: '2' } });
    await press(/addExamples/);
    expect(add).toHaveBeenLastCalledWith('a', [{ input: '1 2', output: '3' }], 2);
    expect(problemCheckApi.check).toHaveBeenCalledTimes(2);
});

it('asks too when a check code passes that should fail, and lets old codes be judged', async () => {
    await show({ remarks: [{ code: 'check_code', name: 'slow', state: 'outdated' }] }, { failed_checks: ['greedy'] });
    expect(screen.getByRole('button', { name: /runAgain/ })).toBeInTheDocument();
    mockConfirm.mockResolvedValueOnce(false);
    await press(/problemSteps.publish$/);
    expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining('greedy'));
    expect(adminProblemApi.update).not.toHaveBeenCalled();
});
