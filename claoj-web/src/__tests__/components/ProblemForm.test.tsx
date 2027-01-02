import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ProblemForm, { type ProblemFormData } from '@/components/admin/ProblemForm';

jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { has: () => true }), useLocale: () => 'vi' }));
jest.mock('@/lib/api', () => ({ __esModule: true, problemPdfApi: { getPdfUrl: () => '/pdf' }, default: { get: jest.fn(async (url: string) => ({
    data: { data: url === '/languages' ? [{ id: 1, name: 'C++17', key: 'CPP17' }, { id: 2, name: 'Python 3', key: 'PY3' }] : [] },
})) } }));
jest.mock('next/dynamic', () => () => () => null);
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/common/MarkdownEditor', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/ui/MathRenderer', () => ({ __esModule: true, default: () => null }));
const mockConfirm = jest.fn(async () => true);
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
jest.mock('@/navigation', () => ({ Link: ({ children }: { children: React.ReactNode }) => <a>{children}</a> }));

// jsdom has none.
Blob.prototype.text ??= function (this: Blob) {
    return new Promise(resolve => { const r = new FileReader(); r.onload = () => resolve(r.result as string); r.readAsText(this); });
};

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

    it('lets limits from before the rules stay', async () => {
        const { onSubmit, field, save } = await open({ ...stored, time_limit: 99, memory_limit: 512, language_limits: { 2: { time: '99', memory: '0.5' } } });
        fireEvent.change(field('problem-name'), { target: { value: 'B' } });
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
            expect.stringContaining('problemNameLabel'), expect.stringContaining('problemCodeLabel'),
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

const pdf = (name = 'de.pdf', text = '%PDF-1.7') => new File([text], name);
const input = () => document.querySelector<HTMLInputElement>('input[type=file]')!;
const choose = (file: File) => act(async () => {
    fireEvent.change(input(), { target: { files: [file] } });
    await new Promise(done => setTimeout(done, 20)); // it is read
});
const kind = (name: 'text' | 'pdf') => fireEvent.click(screen.getByRole('radio', { name: `pdf.${name}` }));
const submit = () => act(async () => { fireEvent.submit(document.querySelector('form')!); });

it('takes a new problem without text when it has a PDF', async () => {
    const onSubmit = jest.fn(async () => {});
    await show({ onSubmit });
    fireEvent.change(document.getElementById('problem-name')!, { target: { value: 'A' } });
    kind('pdf');
    await submit();
    expect(onSubmit).not.toHaveBeenCalled();
    expect(document.getElementById('problem-pdf')).toHaveAccessibleDescription('pdf.needed');
    await choose(pdf('picture.pdf', 'PNG'));
    expect(screen.getByText('notPdf')).toBeInTheDocument();
    const large = pdf();
    Object.defineProperty(large, 'size', { value: (20 << 20) + 1 });
    await choose(large);
    expect(screen.getByText('tooLarge')).toBeInTheDocument();
    await choose(pdf());
    expect(screen.getByText('de.pdf')).toBeInTheDocument();
    await submit();
    expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ description: '', pdf_later: true }), expect.anything(), expect.objectContaining({ name: 'de.pdf', type: 'application/pdf' }));
});

it('offers no PDF to who could not upload it', async () => {
    await show({ canUploadPdf: false });
    expect(screen.queryByRole('radio')).toBeNull();
    await submit();
    expect(document.getElementById('problem-story')).toHaveAccessibleDescription('statementRequiredNow');
});

describe('the PDF of a stored problem', () => {
    const withPdf = { ...data, code: 'a', name: 'A', description: '', pdf_url: 'old.pdf', points: 2, time_limit: 1, memory_limit: 262144 };
    const name = () => document.getElementById('problem-name') as HTMLInputElement;
    const open = async (more: object = {}) => {
        const steps: string[] = [];
        const onPdf = jest.fn(async () => { steps.push('file'); return 'new.pdf'; });
        const onSubmit = jest.fn(async () => { steps.push('fields'); });
        await show({ initialData: { ...withPdf, ...more }, onPdf, onSubmit });
        return { steps, onPdf, onSubmit };
    };

    it('goes with the rest, and first', async () => {
        const { steps, onSubmit } = await open();
        await choose(pdf());
        fireEvent.change(name(), { target: { value: 'B' } });
        await submit();
        expect(steps).toEqual(['file', 'fields']);
        // The address is stored already; sent again it would only do harm.
        expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ pdf_url: 'new.pdf' }), expect.objectContaining({ pdf_url: 'new.pdf', name: 'A' }));
        expect(screen.getByRole('button', { name: 'save' })).toBeDisabled();
        await choose(pdf());
        await submit();
        expect(steps).toEqual(['file', 'fields', 'file']);
    });

    it('keeps what failed as unsaved', async () => {
        const { steps, onPdf, onSubmit } = await open();
        onPdf.mockRejectedValueOnce(new Error('offline'));
        await choose(pdf());
        fireEvent.change(name(), { target: { value: 'B' } });
        await submit();
        expect(onSubmit).not.toHaveBeenCalled();
        expect(screen.getAllByText('pdf.notSent').length).toBeGreaterThan(0);
        expect(screen.getByText('de.pdf')).toBeInTheDocument();

        onSubmit.mockRejectedValueOnce(new Error('offline'));
        await submit();
        expect(screen.getByText('pdf.restNotSaved notSaved')).toBeInTheDocument();
        expect(screen.queryByText('de.pdf')).toBeNull();
        await submit();
        expect(onPdf).toHaveBeenCalledTimes(2);
        expect(steps).toEqual(['file', 'fields']);
    });

    it('goes only when text takes its place', async () => {
        const { onSubmit } = await open();
        kind('text');
        expect(screen.getByText('pdf.goes')).toBeInTheDocument();
        await submit();
        expect(onSubmit).not.toHaveBeenCalled();
        expect(document.getElementById('problem-story')).toHaveAccessibleDescription('pdf.textNeeded');
        fireEvent.change(document.getElementById('problem-story')!, { target: { value: 'typed' } });
        kind('pdf');
        kind('text');
        expect(document.getElementById('problem-story')).toHaveValue('typed');
        await submit();
        expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ description: 'typed', pdf_url: '' }), expect.objectContaining({ pdf_url: 'old.pdf' }));
    });

    it('that somebody else stored is not taken away', async () => {
        const client = new QueryClient();
        const onSubmit = jest.fn(async () => {});
        const form = (pdfUrl: string) => <QueryClientProvider client={client}><ProblemForm initialData={{ ...withPdf, pdf_url: '', description: 'd' }} pdfUrl={pdfUrl} onSubmit={onSubmit} /></QueryClientProvider>;
        const view = render(form(''));
        await screen.findByLabelText('C++17');
        view.rerender(form('theirs.pdf'));
        expect(screen.getByRole('button', { name: 'save' })).toBeDisabled();
        expect(screen.getByRole('radio', { name: 'pdf.pdf' })).toBeChecked();
        fireEvent.change(name(), { target: { value: 'B' } });
        await submit();
        expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ pdf_url: 'theirs.pdf' }), expect.objectContaining({ pdf_url: 'theirs.pdf' }));
    });

    it('that was chosen stays when somebody else takes the stored one away', async () => {
        const client = new QueryClient();
        const form = (pdfUrl: string) => <QueryClientProvider client={client}><ProblemForm initialData={withPdf} pdfUrl={pdfUrl} onSubmit={jest.fn()} /></QueryClientProvider>;
        const view = render(form('old.pdf'));
        await screen.findByLabelText('C++17');
        await choose(pdf());
        view.rerender(form(''));
        expect(screen.getByText('de.pdf')).toBeInTheDocument();
    });

    it('comes back with undo', async () => {
        await open();
        await choose(pdf());
        kind('text');
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'undo' })); });
        expect(screen.getByRole('radio', { name: 'pdf.pdf' })).toBeChecked();
        expect(screen.getByText('current')).toBeInTheDocument();
        expect(screen.queryByText('de.pdf')).toBeNull();
    });
});

describe('the parts of a stored problem', () => {
    const stored = { ...data, code: 'a', name: 'A', description: 'd', points: 2, time_limit: 1, memory_limit: 262144, allowed_lang_ids: [1, 2] };
    const box = (id: string) => document.getElementById(id) as HTMLInputElement;
    const press = (name: string) => act(async () => { fireEvent.click(screen.getByRole('button', { name })); });
    const form = (props: object) => <QueryClientProvider client={client}><ProblemForm initialData={stored} onSubmit={jest.fn()} {...props} /></QueryClientProvider>;
    let client: QueryClient;
    beforeEach(() => { client = new QueryClient(); mockConfirm.mockClear(); });

    it('saves what was changed in every part, and goes on', async () => {
        const onSubmit = jest.fn(async () => {});
        const onContinue = jest.fn();
        const view = render(form({ part: 'statement', onSubmit, onContinue }));
        await screen.findByLabelText('C++17');
        expect(screen.getByRole('button', { name: 'save' })).toBeDisabled();
        fireEvent.change(box('problem-name'), { target: { value: 'B' } });
        view.rerender(form({ part: 'settings', onSubmit, onContinue }));
        expect(box('problem-name')).not.toBeVisible();
        fireEvent.change(box('problem-points'), { target: { value: '3' } });
        await press('saveNext');
        expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ name: 'B', points: 3 }), expect.anything());
        expect(onContinue).toHaveBeenCalledTimes(1);
        await press('goOn');
        expect([onSubmit, onContinue].map(f => f.mock.calls.length)).toEqual([1, 2]);
    });

    it('stays when the save is refused, and undoes', async () => {
        const onContinue = jest.fn();
        render(form({ part: 'statement', onSubmit: jest.fn().mockRejectedValue(new Error('')), onContinue }));
        await screen.findByLabelText('C++17');
        fireEvent.change(box('problem-name'), { target: { value: 'B' } });
        fireEvent.change(box('problem-story'), { target: { value: 'other' } });
        await press('saveNext');
        expect(onContinue).not.toHaveBeenCalled();
        await press('undo');
        expect([box('problem-name').value, box('problem-story').value]).toEqual(['A', 'd']);
        expect(screen.getByRole('button', { name: 'save' })).toBeDisabled();
    });

    it('leads an error to its part and opens the fold around it', async () => {
        const onPart = jest.fn();
        render(form({ part: 'publish', onPart, editing: true }));
        await screen.findByLabelText('C++17');
        fireEvent.change(box('own-time-2'), { target: { value: '0' } });
        await press('save');
        fireEvent.click(screen.getByRole('button', { name: /languageLimitsLabel/ }));
        expect(onPart).toHaveBeenCalledWith('settings');
        expect(box('own-time-2').closest('details')).toHaveAttribute('open');
        expect(box('own-time-2')).toBeInvalid();
        expect(box('own-time-1')).toBeValid();
    });

    it('sends own limits with the rest, and asks before the last language of a public problem goes', async () => {
        const onSubmit = jest.fn(async () => {});
        render(form({ part: 'settings', onSubmit, isPublic: true }));
        fireEvent.click(await screen.findByLabelText('C++17'));
        expect(box('own-time-1')).toBeDisabled();
        fireEvent.change(box('own-time-2'), { target: { value: '2,5' } });
        await press('save');
        expect(mockConfirm).not.toHaveBeenCalled();
        expect(onSubmit).toHaveBeenLastCalledWith(expect.objectContaining({ allowed_lang_ids: [2], language_limits: { 2: { time: '2.5', memory: '' } } }), expect.anything());
        fireEvent.click(screen.getByLabelText('Python 3'));
        mockConfirm.mockResolvedValueOnce(false);
        await press('save');
        expect(mockConfirm).toHaveBeenCalledTimes(1);
        expect(onSubmit).toHaveBeenCalledTimes(1);
    });
});
