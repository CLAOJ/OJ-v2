import { act, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import LicensesPage from '@/app/[locale]/admin/licenses/page';
import TaxonomyPage from '@/app/[locale]/admin/taxonomy/page';
import TagsPage from '@/app/[locale]/admin/contests/tags/page';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
let mockPerms: string[] = [];
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { permissions: mockPerms } }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/hooks/useDebounce', () => ({ useDebounce: (v: unknown) => v }));
jest.mock('@/navigation', () => ({ Link: ({ children }: any) => <a>{children}</a> }));
const mockList = async () => ({ data: { data: [{ id: 1, key: 'mit', name: 'one', full_name: 'One', description: '', color: '#123456', link: 'https://example.com' }], total: 1 } });
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: () => mockList() }, apiErrorMessage: (_e: unknown, f: string) => f }));
jest.mock('@/lib/adminApi', () => ({
    adminLicenseApi: { list: () => mockList() }, adminProblemGroupApi: { list: () => mockList() }, adminProblemTypeApi: { list: () => mockList() },
}));

const pages = [
    ['license', <LicensesPage key="l" />, 'licenses.addButton', 'common.edit', 'common.delete'],
    ['problemgroup', <TaxonomyPage key="t" />, 'taxonomy.addGroupButton', 'common.edit', 'common.delete'],
    ['contesttag', <TagsPage key="c" />, 'contestTags.createButton', 'contestTags.editTitle', 'contestTags.deleteTitle'],
] as const;

it.each(pages.flatMap(p => (['view', 'add', 'change', 'delete'] as const).map(can => [p[0], can, p] as const)))(
    '%s: somebody who may only %s is offered only that', async (object, can, [, page, add, edit, remove]) => {
        mockPerms = [`judge.${can}_${object}`];
        await act(async () => { render(<QueryClientProvider client={new QueryClient()}>{page}</QueryClientProvider>); });
        expect((await screen.findAllByText(/one/)).length).toBeGreaterThan(0);
        expect(screen.queryAllByRole('button', { name: add })).toHaveLength(can === 'add' ? 1 : 0);
        expect(screen.queryAllByRole('button', { name: edit })).toHaveLength(can === 'change' ? 1 : 0);
        expect(screen.queryAllByRole('button', { name: remove })).toHaveLength(can === 'delete' ? 1 : 0);
    });
