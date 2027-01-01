import { act, fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { toast } from 'sonner';
import { adminProblemDataApi } from '@/lib/adminApi';
import { FilesTab } from '@/components/admin/problem-data/FilesTab';
import { ConfigTab } from '@/components/admin/problem-data/ConfigTab';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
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
    expect(screen.getByRole('option', { name: 'interactive' })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: 'custom_judge' })).toBeNull();
    expect(file()).not.toContain('.py');
});

it('still shows a custom judge that staff set', () => {
    show(true, 'custom_judge');
    expect(screen.getByLabelText('graderTypeLabel')).toHaveValue('custom_judge');
});

it('offers staff everything', () => {
    show();
    expect(screen.queryByText('sandboxOnly')).toBeNull();
    expect(screen.getByRole('option', { name: 'custom_judge' })).toBeInTheDocument();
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

it('claims no success when the judges did not get the change', async () => {
    const onSynced = jest.fn(() => false);
    const success = jest.spyOn(toast, 'success');
    (adminProblemDataApi.upload as jest.Mock).mockResolvedValueOnce({ data: { judge_synced: false, judge_sync_error: 'disk full' } });
    render(<QueryClientProvider client={new QueryClient()}><ConfigTab code="a" data={{}} onSynced={onSynced} /></QueryClientProvider>);
    await act(async () => { fireEvent.click(screen.getAllByRole('button').at(-1)!); });
    expect(onSynced).toHaveBeenCalledWith({ data: { judge_synced: false, judge_sync_error: 'disk full' } });
    expect(success).not.toHaveBeenCalled();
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
