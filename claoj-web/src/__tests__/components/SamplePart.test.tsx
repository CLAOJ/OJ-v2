import { act, fireEvent, render, screen, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { problemSolutionsApi, type ProblemSolution } from '@/lib/problemSolutions';
import { SamplePart } from '@/components/admin/problem-steps/SamplePart';
import type { AdminProblemDetail } from '@/types';

jest.mock('next-intl', () => ({
    useTranslations: (ns: string) => Object.assign(
        (key: string, values?: object) => `${ns}.${key}`.replace(/^Admin\.(problemSample\.)?/, '') + (values ? JSON.stringify(values) : ''),
        { has: (key: string) => key !== 'refusals.undefined' }),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: {} }));
jest.mock('@/lib/problemSolutions', () => ({
    ...jest.requireActual('@/lib/problemSolutions'),
    problemSolutionsApi: { list: jest.fn(), add: jest.fn(), change: jest.fn(), remove: jest.fn(), run: jest.fn() },
}));
// Like Monaco, it holds its own text until it is another editor.
jest.mock('@/components/ui/CodeEditor', () => ({
    __esModule: true,
    default: ({ value, onChange }: { value: string; onChange: (v: string) => void }) => <textarea aria-label="code" defaultValue={value} onChange={e => onChange(e.target.value)} />,
}));
const mockError = jest.fn();
const mockConfirm = jest.fn();
jest.mock('sonner', () => ({ toast: { error: (m: string) => mockError(m), success: jest.fn() } }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const api = problemSolutionsApi as jest.Mocked<typeof problemSolutionsApi>;
const languages = [{ id: 1, key: 'CPP17', name: 'C++17' }, { id: 2, key: 'PY3', name: 'Python 3' }];
const stored = (more: Partial<ProblemSolution> = {}): ProblemSolution => ({
    id: 9, is_main: true, name: '', language: languages[0], source: 'old', expected: 'AC', version: 1, state: 'new', time_limit: 1, memory_limit: 65536, run: null, ...more,
});
const finished = (result: string, more = {}) => ({
    status: 'D', result, slowest: 0.31, slowest_case: 2, memory: 2048, first_failed: result === 'AC' ? 0 : 2, passed: result === 'AC' ? 2 : 1, total: 2, error: '', finished_at: 'x',
    cases: [{ case: 1, batch: null, status: 'AC', time: 0.1, memory: 1, feedback: '' }, { case: 2, batch: null, status: result, time: 0.31, memory: 1, feedback: '' }], ...more,
});
const answer = (...data: ProblemSolution[]) => ({ data, languages });

let client: QueryClient;
// Until nothing is on its way, however busy the computer is.
const settle = () => act(async () => {
    do await new Promise(done => setTimeout(done, 5)); while (client.isFetching() || client.isMutating());
    await new Promise(done => setTimeout(done, 5)); // the last answer reaches the page in a tick of its own
});
async function show(problem: Partial<AdminProblemDetail> = {}, ...data: ProblemSolution[]) {
    api.list.mockResolvedValue(answer(...data));
    client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><SamplePart problem={{ code: 'a', missing: [], sample: 'none', ...problem } as AdminProblemDetail} onPart={jest.fn()} /></QueryClientProvider>);
    await settle();
}
const type = (text: string) => fireEvent.change(screen.getAllByLabelText('code')[0], { target: { value: text } });
const press = (name: string) => { fireEvent.click(screen.getByRole('button', { name })); return settle(); };

beforeEach(() => { jest.resetAllMocks(); mockConfirm.mockResolvedValue(true); });

it('stores the sample code and runs it with one press', async () => {
    await show();
    expect(screen.getByRole('button', { name: 'saveRun' })).toBeDisabled();
    type('int main(){}');
    api.add.mockResolvedValue(answer(stored({ source: 'int main(){}' })));
    api.run.mockResolvedValue(answer(stored({ source: 'int main(){}', state: 'running', run: finished('', { status: 'G', finished_at: null, total: 1 }) })));
    await press('saveRun');
    expect(api.add).toHaveBeenCalledWith('a', expect.objectContaining({ is_main: true, language_id: 1, source: 'int main(){}' }));
    expect(api.run).toHaveBeenCalledWith('a', [9]);
    expect(screen.getByText('running{"count":1}')).toBeInTheDocument();
    expect(screen.getByLabelText('code')).toHaveValue('int main(){}');
});

it('starts in C++, whatever comes first, or in the language used last', async () => {
    const many = [{ id: 7, key: 'C11', name: 'C11' }, { id: 1, key: 'CPP17', name: 'C++17' }, { id: 2, key: 'PY3', name: 'Python 3' }];
    for (const [last, id] of [[null, '1'], ['PY3', '2']] as const) {
        if (last) localStorage.setItem('claoj-problem-lang', last);
        api.list.mockResolvedValue({ data: [], languages: many });
        const { unmount } = render(<QueryClientProvider client={client = new QueryClient()}><SamplePart problem={{ code: 'a', missing: [], sample: 'none' } as unknown as AdminProblemDetail} onPart={jest.fn()} /></QueryClientProvider>);
        await settle();
        expect(screen.getByLabelText('language')).toHaveValue(id);
        unmount();
    }
    localStorage.clear();
});

it('runs an unchanged code again without storing it', async () => {
    await show({}, stored({ state: 'outdated', run: finished('AC') }));
    expect(screen.getByText('old', { selector: 'p' })).toBeInTheDocument();
    api.run.mockResolvedValue(answer(stored({ state: 'running' })));
    await press('runAgain');
    expect(api.change).not.toHaveBeenCalled();
    expect(api.run).toHaveBeenCalledTimes(1);
});

it('only stores it while there is no test', async () => {
    await show({ missing: ['tests'] });
    type('x');
    api.add.mockResolvedValue(answer(stored({ source: 'x' })));
    await press('save');
    expect(api.run).not.toHaveBeenCalled();
});

it('keeps what was typed when somebody else saved first, and lets the setter choose', async () => {
    await show({}, stored());
    type('mine');
    api.change.mockRejectedValueOnce({ response: { data: { code: 'solution_changed' } } });
    api.list.mockResolvedValue(answer(stored({ version: 2, source: 'theirs' })));
    await press('saveRun');
    expect(mockError).toHaveBeenCalledWith('refusals.solution_changed');
    expect(screen.getByLabelText('code')).toHaveValue('mine');
    expect(screen.getByRole('button', { name: 'saveRun' })).toBeDisabled();

    api.change.mockResolvedValue(answer(stored({ version: 3, source: 'mine' })));
    api.run.mockResolvedValue(answer(stored({ version: 3, source: 'mine', state: 'running' })));
    await press('keepMine');
    expect(api.change).toHaveBeenLastCalledWith('a', 9, expect.objectContaining({ source: 'mine', version: 2 }));
    expect(screen.queryByText('conflict')).toBeNull();
});

it('shows the newer code to who typed nothing', async () => {
    await show({}, stored());
    api.list.mockResolvedValue(answer(stored({ version: 2, source: 'theirs' })));
    await act(async () => { await client.invalidateQueries({ queryKey: ['admin-problem-detail', 'a'] }); });
    await settle();
    expect(screen.getByLabelText('code')).toHaveValue('theirs');
    expect(screen.queryByText('conflict')).toBeNull();
});

it('takes a file from the disk', async () => {
    await show();
    const file = new File(['a\r\nb'], 'a.cpp');
    file.text = async () => 'a\r\nb';
    await act(async () => { fireEvent.change(screen.getByTestId('solution-file'), { target: { files: [file] } }); });
    expect(screen.getByLabelText('code')).toHaveValue('a\nb');
});

it('says which check code the tests did not stop, and adds one', async () => {
    const slow = stored({ id: 10, is_main: false, name: 'slow', expected: 'TLE', state: 'failed', run: finished('AC') });
    await show({}, stored({ state: 'ok', run: finished('AC') }), slow);
    expect(screen.getByText('advice.TLE')).toBeInTheDocument();
    await press('add');
    const add = screen.getAllByLabelText('name').at(-1)!;
    const form = within(add.closest('.space-y-4') as HTMLElement);
    fireEvent.change(add, { target: { value: 'wrong' } });
    fireEvent.change(form.getByLabelText('expected'), { target: { value: 'WA' } });
    fireEvent.change(form.getByLabelText('code'), { target: { value: 'y' } });
    const all = answer(stored({ state: 'ok' }), slow, stored({ id: 11, is_main: false, name: 'wrong', expected: 'WA', source: 'y' }));
    api.add.mockResolvedValue(all);
    api.run.mockResolvedValue(all);
    await act(async () => { fireEvent.click(form.getByRole('button', { name: 'saveRun' })); });
    await settle();
    expect(api.add).toHaveBeenCalledWith('a', expect.objectContaining({ name: 'wrong', expected: 'WA', source: 'y' }));
    expect(api.run).toHaveBeenCalledWith('a', [11]);
    expect(screen.queryByLabelText('name')).toBeNull();
});

it('asks for the problem again when the state of its sample code is another', async () => {
    const spy = jest.spyOn(QueryClient.prototype, 'invalidateQueries');
    await show({ sample: 'running' }, stored({ state: 'ok', run: finished('AC') }));
    expect(spy).toHaveBeenCalledWith({ queryKey: ['admin-problem-detail', 'a'], exact: true });
    spy.mockRestore();
});

it('asks before a check code that is being typed is lost, however it is left', async () => {
    await show({}, stored(), stored({ id: 10, is_main: false, name: 'slow', expected: 'TLE' }));
    await press('add');
    await press('close');
    expect(mockConfirm).not.toHaveBeenCalled();

    await press('add');
    const typed = () => screen.queryByDisplayValue('typed');
    fireEvent.change(screen.getAllByLabelText('code')[1], { target: { value: 'typed' } });
    mockConfirm.mockResolvedValue(false);
    await press('close');
    await press('edit{"name":"slow"}');
    expect(mockConfirm.mock.calls).toEqual([['closeUnsaved'], ['closeUnsaved']]);
    expect(typed()).toBeInTheDocument();
    mockConfirm.mockResolvedValue(true);
    await press('close');
    expect(typed()).toBeNull();
});
