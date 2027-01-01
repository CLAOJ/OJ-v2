import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ProblemForm, { type ProblemFormData } from '@/components/admin/ProblemForm';

jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { has: () => true }), useLocale: () => 'vi' }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(async (url: string) => ({
    data: { data: url === '/languages' ? [{ id: 1, name: 'C++17', key: 'CPP17' }, { id: 2, name: 'Python 3', key: 'PY3' }] : [] },
})) } }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/common/MarkdownEditor', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/ui/MathRenderer', () => ({ __esModule: true, default: () => null }));
jest.mock('@/navigation', () => ({ Link: ({ children }: { children: React.ReactNode }) => <a>{children}</a> }));

const data = { code: 'lop_', name: '', description: '' } as ProblemFormData;
const show = async (props: object) => {
    render(<QueryClientProvider client={new QueryClient()}><ProblemForm onSubmit={jest.fn()} {...props} /></QueryClientProvider>);
    return [await screen.findByLabelText('C++17'), screen.getByLabelText('Python 3')];
};

it.each([['empty', {}], ['with some fields filled in', { initialData: data, editing: false }]])('ticks every language of a new problem, %s', async (_, props) => {
    const boxes = await show(props);
    await waitFor(() => boxes.forEach(box => expect(box).toBeChecked()));
});

it('leaves the languages of an existing problem alone', async () => {
    const [cpp, python] = await show({ initialData: { ...data, code: 'a', allowed_lang_ids: [2] } });
    expect(cpp).not.toBeChecked();
    expect(python).toBeChecked();
});

it('ticks none for an existing problem without any', async () => {
    (await show({ initialData: { ...data, code: 'a', allowed_lang_ids: [] } })).forEach(box => expect(box).not.toBeChecked());
});

describe('the numbers of a problem', () => {
    const stored = { ...data, code: 'a', name: 'A', description: 'd', points: 0, time_limit: 0.25, memory_limit: 64000 };
    const open = async (initialData: object) => {
        const onSubmit = jest.fn(async () => {});
        await show({ initialData, onSubmit });
        const field = (id: string) => document.getElementById(id) as HTMLInputElement;
        return { onSubmit, field, save: () => fireEvent.submit(document.querySelector('form')!) };
    };

    it('keeps 0 points, 0.25 s and 62.5 MB when only the name changes', async () => {
        const { onSubmit, field, save } = await open(stored);
        expect([field('problem-points').value, field('problem-time-limit').value, field('problem-memory-limit').value]).toEqual(['0', '0.25', '62.5']);
        expect(document.querySelector('form')!.checkValidity()).toBe(true);
        fireEvent.change(field('problem-name'), { target: { value: 'B' } });
        save();
        await waitFor(() => expect(onSubmit).toHaveBeenCalledWith(
            expect.objectContaining({ name: 'B', points: 0, time_limit: 0.25, memory_limit: 64000 }),
            expect.objectContaining({ name: 'A', points: 0, memory_limit: 64000 })));

        // After a save, going back to the first name is a change again.
        fireEvent.change(field('problem-name'), { target: { value: 'A' } });
        save();
        await waitFor(() => expect(onSubmit).toHaveBeenLastCalledWith(expect.objectContaining({ name: 'A' }), expect.objectContaining({ name: 'B' })));
    });

    it('sends everything again after a failed save', async () => {
        const { onSubmit, field, save } = await open(stored);
        onSubmit.mockRejectedValueOnce(new Error('offline'));
        fireEvent.change(field('problem-name'), { target: { value: 'B' } });
        await act(async () => { save(); });
        expect(field('problem-name').value).toBe('B');
        save();
        await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(2));
        expect(onSubmit).toHaveBeenLastCalledWith(expect.objectContaining({ name: 'B' }), expect.objectContaining({ name: 'A' }));
    });

    it('says what is wrong next to the field and sends nothing', async () => {
        const { onSubmit, field, save } = await open(stored);
        fireEvent.change(field('problem-points'), { target: { value: '-5' } });
        fireEvent.change(field('problem-time-limit'), { target: { value: '0.0005' } });
        fireEvent.change(field('problem-memory-limit'), { target: { value: '0.5' } });
        save();
        await waitFor(() => expect(screen.getAllByRole('alert')).toHaveLength(3));
        expect(onSubmit).not.toHaveBeenCalled();
    });

    it('lets a limit from before the rules stay', async () => {
        const { onSubmit, save } = await open({ ...stored, time_limit: 99, memory_limit: 512 });
        save();
        await waitFor(() => expect(onSubmit).toHaveBeenCalled());
    });

    it('sets a common time limit with one click', async () => {
        const { onSubmit, field, save } = await open(stored);
        fireEvent.click(document.querySelectorAll('[role=group] button[aria-pressed]')[1]);
        expect(field('problem-time-limit').value).toBe('0.5');
        save();
        await waitFor(() => expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ time_limit: 0.5 }), expect.anything()));
    });
});

describe('a form that was not saved', () => {
    const open = async (props: object = {}) => {
        const onSubmit = jest.fn(async () => {});
        await show({ onSubmit, ...props });
        return {
            onSubmit,
            field: (id: string) => document.getElementById(id) as HTMLInputElement,
            type: (id: string, value: string) => fireEvent.change(document.getElementById(id)!, { target: { value } }),
            save: () => act(async () => { fireEvent.submit(document.querySelector('form')!); }),
        };
    };

    it('lists every error in the order of the form, and an entry leads to its field', async () => {
        const { onSubmit, field, type, save } = await open();
        type('problem-time-limit', '0');
        await save();
        expect(onSubmit).not.toHaveBeenCalled();
        const list = screen.getByRole('group', { name: /title/ });
        expect(list).toHaveFocus();
        const entries = Array.from(list.querySelectorAll('button'));
        expect(entries.map(b => b.textContent)).toEqual([
            expect.stringContaining('problemCodeLabel'), expect.stringContaining('problemNameLabel'),
            expect.stringContaining('descriptionLabel'), expect.stringContaining('timeLimitLabel'),
        ]);
        fireEvent.click(entries[3]);
        expect(field('problem-time-limit')).toHaveFocus();
        expect(field('problem-time-limit')).toHaveAccessibleDescription('timeLimitInvalid');
        fireEvent.click(entries[2]);
        expect(field('problem-story')).toHaveFocus();
    });

    it.each([
        ['code_taken', 'code', 'problem-code', 'refusals.code_taken'],
        ['limits_capped', 'memory_limit', 'problem-memory-limit', 'refusals.limits_capped'],
    ])('shows the refusal %s at its field', async (code, name, id, text) => {
        const onSubmit = jest.fn().mockRejectedValue({ response: { data: { code, field: name, error: 'x' } } });
        const { field, type, save } = await open({ onSubmit });
        type('problem-name', 'Tổng hai số');
        type('problem-story', 'Cho a và b.');
        await save();
        expect(onSubmit).toHaveBeenCalled();
        expect(field(id)).toHaveAccessibleDescription(text);
        expect(field('problem-story').value).toBe('Cho a và b.');
        onSubmit.mockResolvedValue(undefined);
        await save();
        expect(onSubmit).toHaveBeenCalledTimes(2);
        expect(field(id)).toBeValid();
        expect(screen.queryByRole('group', { name: /title/ })).toBeNull();
    });

    it('says so when the server could not be reached', async () => {
        const { type, save } = await open({ onSubmit: jest.fn().mockRejectedValue(new Error('')) });
        type('problem-name', 'A');
        type('problem-story', 'B');
        await save();
        expect(screen.getByRole('group', { name: /title/ })).toHaveTextContent('notSaved');
    });
});

describe('the code of a new problem', () => {
    const type = (id: string, value: string) => fireEvent.change(document.getElementById(id)!, { target: { value } });
    const code = () => (document.getElementById('problem-code') as HTMLInputElement).value;

    it('follows the name until one is typed, and again once that is cleared', async () => {
        await show({});
        type('problem-name', 'Đường đi');
        expect(code()).toBe('duong_di');
        type('problem-code', 'own');
        type('problem-name', 'Đường đi ngắn nhất');
        expect(code()).toBe('own');
        type('problem-code', '');
        type('problem-name', 'Cây');
        expect(code()).toBe('cay');
    });

    it('keeps the prefix of an organization', async () => {
        await show({ initialData: data, editing: false });
        type('problem-name', 'Cây');
        expect(code()).toBe('lop_cay');
    });

    it('stays when an existing problem gets another name', async () => {
        await show({ initialData: { ...data, code: 'a', name: 'A' } });
        type('problem-name', 'Cây');
        expect(code()).toBe('a');
    });
});

it('takes a new problem without text when its PDF follows, but not a public one', async () => {
    const onSubmit = jest.fn(async () => {});
    await show({ onSubmit });
    fireEvent.change(document.getElementById('problem-name')!, { target: { value: 'A' } });
    fireEvent.click(document.querySelector('[name=pdf_later]')!);
    const save = () => act(async () => { fireEvent.submit(document.querySelector('form')!); });
    fireEvent.click(document.querySelector('[name=is_public]')!);
    await save();
    expect(onSubmit).not.toHaveBeenCalled();
    expect(document.getElementById('problem-story')).toHaveAccessibleDescription('refusals.statement_public');
    fireEvent.click(document.querySelector('[name=is_public]')!);
    await save();
    expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ description: '', pdf_later: true }), expect.anything());
});

it('offers no PDF for later to who could not upload it', async () => {
    await show({ canUploadPdf: false });
    expect(document.querySelector('[name=pdf_later]')).toBeNull();
    await act(async () => { fireEvent.submit(document.querySelector('form')!); });
    expect(document.getElementById('problem-story')).toHaveAccessibleDescription('statementRequiredNow');
});
