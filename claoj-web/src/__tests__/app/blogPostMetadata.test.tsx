import { generateMetadata } from '../../app/[locale]/post/[slug]/page';
import { fetchPublic } from '@/lib/serverFetch';

jest.mock('next-intl/server', () => ({ getLocale: jest.fn(), getTranslations: jest.fn() }));
jest.mock('@/i18n/scope', () => ({ messagesFor: jest.fn() }));
jest.mock('@/lib/serverFetch', () => ({ fetchPublic: jest.fn(), notFoundForGuest: jest.fn() }));
jest.mock('../../app/[locale]/post/[slug]/BlogPageContent', () => ({ __esModule: true, default: () => null }));

const post = { id: 5, slug: 'hello', title: 'Hello', summary: 'Hi', content: 'Hi', authors: [], publish_on: '2026-12-25T00:00:00Z' };

async function openGraph(ogImage: string | undefined) {
    (fetchPublic as jest.Mock).mockResolvedValue({ data: { ...post, og_image: ogImage }, missing: false });
    const metadata = await generateMetadata({ params: Promise.resolve({ locale: 'vi', slug: '5-hello' }) });
    return metadata.openGraph;
}

it('emits og:image when the post has one', async () => {
    expect(await openGraph('https://example.com/og.png')).toMatchObject({ title: 'Hello', images: ['https://example.com/og.png'] });
});

it.each(['', undefined])('emits no og:image for %p', async (ogImage) => {
    expect(await openGraph(ogImage)).not.toHaveProperty('images');
});
