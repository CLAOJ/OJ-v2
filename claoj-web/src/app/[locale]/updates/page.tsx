import type { Metadata } from 'next';
import { UpdateList } from '@/components/updates/UpdateList';
import { pageMetadata } from '@/lib/seo';
import { fetchPublic } from '@/lib/serverFetch';
import type { SiteUpdate } from '@/lib/updates';
import type { PaginatedList } from '@/types';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
    return pageMetadata((await params).locale, 'updates', '/updates');
}

export default async function UpdatesPage() {
    // As many as UpdateList shows on a page.
    const { data } = await fetchPublic<PaginatedList<SiteUpdate>>('/updates?page=1&page_size=10');
    return <UpdateList initial={data ?? undefined} />;
}
