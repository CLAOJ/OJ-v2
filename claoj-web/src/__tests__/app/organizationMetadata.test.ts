import { generateMetadata } from '@/app/[locale]/organization/[id]/page';
import { fetchOrganizationContests, fetchOrganizationName } from '@/lib/serverFetch';

jest.mock('@/lib/serverFetch', () => ({
  fetchOrganizationName: jest.fn(),
  fetchOrganizationContests: jest.fn(),
  notFoundForGuest: jest.fn(),
}));
jest.mock('next-intl/server', () => ({ getTranslations: jest.fn() }));
jest.mock('@/navigation', () => ({ Link: 'a' }));
jest.mock('@/app/[locale]/organization/[id]/OrganizationPageContent', () => ({ __esModule: true, default: () => null }));

const robots = async (org: unknown, contests: unknown) => {
  (fetchOrganizationName as unknown as jest.Mock).mockResolvedValue({ data: org, missing: false });
  (fetchOrganizationContests as unknown as jest.Mock).mockResolvedValue({ data: contests, missing: false });
  return (await generateMetadata({ params: Promise.resolve({ id: '1' }) })).robots;
};

describe('organization page robots', () => {
  it('hides a page with nothing public from search engines', async () => {
    expect(await robots({ about: '  ' }, { data: [] })).toEqual({ index: false, follow: true });
  });

  it('keeps pages with an about text or a public contest', async () => {
    expect(await robots({ about: 'x' }, { data: [] })).toBeUndefined();
    expect(await robots({ about: '' }, { data: [{ key: 'c' }] })).toBeUndefined();
  });

  it('keeps the page when a fetch failed', async () => {
    expect(await robots(null, { data: [] })).toBeUndefined();
    expect(await robots({ about: '' }, null)).toBeUndefined();
  });
});
