import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ProblemForm, { type ProblemFormData } from '@/components/admin/ProblemForm';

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
