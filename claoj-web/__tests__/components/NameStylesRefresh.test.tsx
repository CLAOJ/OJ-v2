import { act, render, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { NameStyles } from '@/components/providers/NameStyles';
import api from '@/lib/api';

let mockPath = '/a';
jest.mock('@/navigation', () => ({ usePathname: () => mockPath }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));

const get = api.get as jest.Mock;
const look = (color: string) => ({ styles: { staff: { color, bold: false, strike: false, prefix: '' } }, users: { ann: 'staff' } });

it('looks again when somebody moves to another page, at most every half minute', async () => {
    jest.useFakeTimers({ now: 0, doNotFake: ['setTimeout', 'queueMicrotask', 'setImmediate'] });
    get.mockResolvedValue({ data: look('#111111') });
    const client = new QueryClient();
    const tree = () => <QueryClientProvider client={client}><NameStyles /></QueryClientProvider>;
    const { container, rerender } = render(tree());
    const go = async (path: string) => { mockPath = path; await act(async () => rerender(tree())); };
    await waitFor(() => expect(container.innerHTML).toContain('#111111'));

    get.mockResolvedValue({ data: look('#222222') });
    await go('/b');
    expect(get).toHaveBeenCalledTimes(1);
    jest.setSystemTime(31_000);
    await go('/c');
    await waitFor(() => expect(container.innerHTML).toContain('#222222'));
    expect(get).toHaveBeenCalledTimes(2);
    jest.useRealTimers();
});
