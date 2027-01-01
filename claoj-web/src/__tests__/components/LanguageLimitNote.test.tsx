import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import { LanguageLimitNote } from '@/components/problems/LanguageLimitNote';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
const get = api.get as jest.Mock;
const limit = (Key: string) => ({ TimeLimit: 2.5, MemoryLimit: 64000, Language: { Key } });
const show = async (key: string) => {
    render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><LanguageLimitNote code="a" language={{ key, name: key }} /></QueryClientProvider>);
    await waitFor(() => expect(get).toHaveBeenCalledWith('/problem/a/language-limits'));
    return screen.getByRole('status', { hidden: true });
};

it('shows the limits of the chosen language and that they are its own', async () => {
    get.mockResolvedValue({ data: { data: [limit('PY3'), limit('CPP17')] } });
    const note = await show('PY3');
    await waitFor(() => expect(note).toHaveTextContent('values'));
    expect(note).toHaveTextContent('only');
});

it('leaves that remark out for C++', async () => {
    get.mockResolvedValue({ data: { data: [limit('CPP17')] } });
    const note = await show('CPP17');
    await waitFor(() => expect(note).toHaveTextContent('values'));
    expect(note).not.toHaveTextContent('only');
});

it.each([
    ['a language without limits of its own', () => get.mockResolvedValue({ data: { data: [limit('PY3')] } })],
    ['a problem without any', () => get.mockResolvedValue({ data: { data: null } })],
    ['limits that do not load', () => get.mockRejectedValue(new Error('offline'))],
])('shows nothing for %s', async (_, answer) => {
    answer();
    const note = await show('JAVA');
    await new Promise(done => setTimeout(done, 20));
    expect(note).toBeEmptyDOMElement();
});
