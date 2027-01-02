import { act, fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { adminProblemDataApi } from '@/lib/adminApi';
import { FilesTab } from '@/components/admin/problem-data/FilesTab';
import { ConfigTab } from '@/components/admin/problem-data/ConfigTab';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string, values?: object) => values ? `${key} ${Object.values(values).join()}` : key }));
jest.mock('@/lib/adminApi', () => ({ adminProblemDataApi: { upload: jest.fn(() => Promise.resolve({ data: {} })), files: jest.fn() }, adminErrorMessage: jest.fn() }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => () => Promise.resolve(true) }));

const show = (organizationOnly?: boolean, grader = 'standard') => render(
    <QueryClientProvider client={new QueryClient()}>
        <ConfigTab code="a" data={{ checker: 'bridged', grader }} organizationOnly={organizationOnly} />
    </QueryClientProvider>);
const file = () => document.querySelector('#config-file-custom_checker')!.getAttribute('accept');

it('offers an organization only what runs in the sandbox', () => {
    show(true);
    expect(screen.getByText('sandboxOnly')).toBeInTheDocument();
    expect(screen.getByRole('option', { name: 'graderNames.interactive (interactive)' })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: 'graderNames.custom_judge (custom_judge)' })).toBeNull();
    expect(file()).not.toContain('.py');
});

it('still shows a custom judge that staff set', () => {
    show(true, 'custom_judge');
    expect(screen.getByLabelText('graderTypeLabel')).toHaveValue('custom_judge');
});

it('offers staff everything', () => {
    show();
    expect(screen.queryByText('sandboxOnly')).toBeNull();
    expect(screen.getByRole('option', { name: 'graderNames.custom_judge (custom_judge)' })).toBeInTheDocument();
    expect(file()).toContain('.py');
});

it('deletes an uploaded checker and goes back to the standard one', async () => {
    render(<QueryClientProvider client={new QueryClient()}>
        <ConfigTab code="a" organizationOnly data={{ checker: 'bridged', checker_args: '{"lang":"CPP17"}', custom_checker: 'a/check.cpp', grader: 'output_only' }} />
    </QueryClientProvider>);
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'removeFile check.cpp' })); });
    const sent = (adminProblemDataApi.upload as jest.Mock).mock.calls[0][1] as FormData;
    expect(Object.fromEntries(sent.entries())).toEqual({ type: 'config', checker: 'standard', checker_args: '', grader: 'output_only', grader_args: '', remove: 'custom_checker' });
});

it('lets files be deleted, but no folder', async () => {
    (adminProblemDataApi.files as jest.Mock).mockResolvedValue({ data: { files: [{ name: 'testcase', path: 'testcase', is_dir: true }, { name: 'init.yml', path: 'init.yml', is_dir: false }] } });
    render(<QueryClientProvider client={new QueryClient()}><FilesTab code="a" /></QueryClientProvider>);
    expect(await screen.findByRole('button', { name: 'common.delete init.yml' })).toBeInTheDocument();
    expect(screen.getAllByRole('button')).toHaveLength(1);
});

it('leaves a Python checker of staff alone', () => {
    render(<QueryClientProvider client={new QueryClient()}>
        <ConfigTab code="a" organizationOnly data={{ checker: 'bridged', custom_checker: 'a/staff.py', custom_grader: 'a/own.cpp' }} />
    </QueryClientProvider>);
    expect(document.querySelector('#config-file-custom_checker')).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'removeFile staff.py' })).toBeNull();
    expect(screen.getByRole('button', { name: 'removeFile own.cpp' })).toBeInTheDocument();
});

const grading_options = {
    languages: [{ key: 'CPP17', name: 'C++17', extensions: ['.cpp'] }, { key: 'CPP20', name: 'C++20', extensions: ['.cpp'] }, { key: 'PAS', name: 'Pascal', extensions: ['.pas'] }, { key: 'PY3', name: 'Python 3', extensions: ['.py'], interactor_only: true }],
    kinds: ['testlib', 'default'],
    interactor_kinds: ['testlib'],
};
const open = (data: object) => {
    (adminProblemDataApi.upload as jest.Mock).mockClear();
    render(<QueryClientProvider client={new QueryClient()}><ConfigTab code="a" data={{ grading_options, ...data }} /></QueryClientProvider>);
};
const save = () => screen.getByRole('button', { name: 'saveGrading' });
const json = () => screen.getByLabelText('checkerArgsLabel');
const pick = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });
const choose = (name: string) => fireEvent.change(document.querySelector('#config-file-custom_checker')!, { target: { files: [new File(['x'], name)] } });
const sent = async () => {
    await act(async () => { fireEvent.click(save()); });
    return Object.fromEntries(((adminProblemDataApi.upload as jest.Mock).mock.calls[0][1] as FormData).entries());
};

it('saves only a change, and asks before one is lost', () => {
    open({ checker: 'bridged', checker_args: '{ "lang":"CPP17" }', custom_checker: 'a/c.cpp' });
    const leave = () => { const e = new Event('beforeunload', { cancelable: true }); window.dispatchEvent(e); return e.defaultPrevented; };
    expect(save()).toBeDisabled();
    expect(leave()).toBe(false);
    pick('languageLabel', 'CPP20');
    expect(save()).toBeEnabled();
    expect(leave()).toBe(true);
    pick('languageLabel', 'CPP17');
    expect(json()).toHaveValue('{ "lang":"CPP17" }');
    expect(save()).toBeDisabled();
});

it('keeps and names the options without a field', async () => {
    open({ checker: 'bridged', checker_args: '{"lang":"CPP17","flags":["-O3"]}', custom_checker: 'a/c.cpp' });
    expect(screen.getByText('otherOptions flags')).toBeInTheDocument();
    pick('kindLabel', 'testlib');
    expect(JSON.parse((await sent()).checker_args as string)).toEqual({ lang: 'CPP17', flags: ['-O3'], type: 'testlib' });
});

it('shows what is not offered any more, and keeps it', () => {
    open({ checker: 'bridged', checker_args: '{"lang":"VC","type":"old"}', custom_checker: 'a/c.cpp' });
    expect(screen.getByLabelText('languageLabel')).toHaveDisplayValue('notOffered VC');
    expect(screen.getByLabelText('kindLabel')).toHaveDisplayValue('notOffered old');
});

it('lets the language follow the file, and says so', async () => {
    open({ checker: 'bridged', checker_args: '{"lang":"CPP20","type":"testlib"}', custom_checker: 'a/c.cpp' });
    choose('new.cpp');
    expect(screen.getByLabelText('languageLabel')).toHaveValue('CPP20');
    choose('new.pas');
    expect(screen.getByRole('status')).toHaveTextContent('languageChanged Pascal');
    choose('new.py'); // runs inside the judge: no language and no kind
    expect(screen.queryByLabelText('kindLabel')).toBeNull();
    expect((await sent()).checker_args).toBe('');
});

it('goes back to the options of the stored program when the choice of a file is taken back', () => {
    open({ checker: 'bridged', checker_args: '{"lang":"CPP20","type":"testlib"}', custom_checker: 'a/c.cpp' });
    const none = () => fireEvent.change(document.querySelector('#config-file-custom_checker')!, { target: { files: [] } });
    for (const names of [['new.py'], ['new.pas'], ['new.py', 'new.pas', 'new.py']]) {
        names.forEach(choose);
        expect(json()).not.toHaveValue('{"lang":"CPP20","type":"testlib"}');
        none();
        expect(json()).toHaveValue('{"lang":"CPP20","type":"testlib"}');
        expect(save()).toBeDisabled();
    }
});

it('marks options that are not valid and keeps the last fields', () => {
    open({ checker: 'bridged', checker_args: '{"lang":"CPP20"}', custom_checker: 'a/c.cpp' });
    fireEvent.change(json(), { target: { value: '{"lang":' } });
    expect(json()).toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByLabelText('languageLabel')).toHaveValue('CPP20');
    expect(save()).toBeDisabled();
});

it('asks for the program before it saves', async () => {
    open({ checker: 'standard' });
    pick('checkerTypeLabel', 'bridged');
    await act(async () => { fireEvent.click(save()); });
    expect(adminProblemDataApi.upload).not.toHaveBeenCalled();
    expect(screen.getByRole('alert')).toHaveTextContent('fileNeeded');
});

it('takes the precision from 0 to 18 and carries it to the next type', async () => {
    open({ checker: 'floats' });
    pick('precisionLabel', '19');
    expect(screen.getByRole('alert')).toHaveTextContent('precisionWrong 18');
    expect(save()).toBeDisabled();
    fireEvent.change(json(), { target: { value: '{"precision":5}' } });
    expect(screen.getByLabelText('precisionLabel')).toHaveValue('5');
    expect(save()).toBeEnabled();
    pick('precisionLabel', '4');
    pick('checkerTypeLabel', 'floatsabs');
    expect(screen.getByLabelText('precisionLabel')).toHaveValue('4');
    pick('checkerTypeLabel', 'standard');
    pick('checkerTypeLabel', 'floatsabs');
    expect(await sent()).toMatchObject({ checker: 'floatsabs', checker_args: '{"precision":4}' });
});

it('has a field for each other option', async () => {
    open({ checker: 'identical' });
    fireEvent.click(screen.getByRole('checkbox', { name: 'namesSpacing' }));
    expect(json()).toHaveValue('{"pe_allowed":false}');
    pick('checkerTypeLabel', 'sorted');
    pick('splitLabel', 'whitespace');
    expect((await sent()).checker_args).toBe('{"split_on":"whitespace"}');
});
