/** Which greeting a reader gets, from the cookies and the API to the page of a submission. */
const mockGet = jest.fn();
let mockCookies: Record<string, string> = {};
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: (...args: unknown[]) => mockGet(...args) } }));
jest.mock('next-intl/server', () => ({ getTranslations: jest.fn() }));
jest.mock('next/headers', () => ({
    cookies: async () => ({ has: (n: string) => n in mockCookies, get: (n: string) => (n in mockCookies ? { value: mockCookies[n] } : undefined) }),
}));
jest.mock('@/app/[locale]/submission/[id]/SubmissionPageContent', () => ({ __esModule: true, default: () => null }));

const greetings = { tet: { vi: 'Chúc', en: 'Happy' }, noel: { vi: 'An lành', en: 'Merry' } };
const themes = { theme: 'tet', english_theme: 'noel', greetings };
const session = { access_token: 'x' };

// A fresh module for each test: it keeps the themes for a minute.
const load = async () => {
    jest.resetModules();
    return (await import('@/lib/visitorTheme')).getVisitor;
};

beforeEach(() => {
    mockCookies = {};
    mockGet.mockReset().mockResolvedValue({ data: themes });
});

it.each([
    ['in Vietnamese', 'vi', {}, { season: 'tet', text: 'Chúc' }],
    ['in English: the theme for English', 'en', {}, { season: 'noel', text: 'Merry' }],
    ['in English with all occasions', 'en', { ...session, vn_occasions: '1' }, { season: 'tet', text: 'Happy' }],
    ['in English, all occasions but logged out', 'en', { vn_occasions: '1' }, { season: 'noel', text: 'Merry' }],
])('greets with the theme that the reader sees: %s', async (_, locale, cookies, greeting) => {
    mockCookies = cookies;
    expect((await (await load())(locale)).greeting).toEqual(greeting);
});

it('does not greet in English when only Vietnamese readers have a theme', async () => {
    mockGet.mockResolvedValue({ data: { ...themes, english_theme: 'default' } });
    const getVisitor = await load();
    expect((await getVisitor('en')).greeting).toBeNull();
    expect((await getVisitor('vi')).greeting).not.toBeNull();
});

it('asks once for the layout and the page together, and again after a failure', async () => {
    mockGet.mockRejectedValueOnce(new Error('down'));
    const getVisitor = await load();
    const both = await Promise.all([getVisitor('vi'), getVisitor('vi')]);
    expect(both.map(v => v.greeting)).toEqual([null, null]);
    expect(mockGet).toHaveBeenCalledTimes(1);
    expect((await getVisitor('vi')).greeting).toEqual({ season: 'tet', text: 'Chúc' });
    await getVisitor('vi');
    expect(mockGet).toHaveBeenCalledTimes(2);
});

it('gives the page of a submission the greeting of its reader', async () => {
    mockGet.mockImplementation(async (url: string) => ({ data: url === '/site-theme' ? themes : { id: 7 } }));
    jest.resetModules();
    const { default: Page } = await import('@/app/[locale]/submission/[id]/page');
    const page = await Page({ params: Promise.resolve({ locale: 'en', id: '7' }) });
    expect(page.props.greeting).toEqual({ season: 'noel', text: 'Merry' });
});
