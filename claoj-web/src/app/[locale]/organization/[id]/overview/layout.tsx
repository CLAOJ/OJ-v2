import type { Metadata } from 'next';
import { sectionLayout } from '@/components/providers/ScopedIntl';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
    return pageMetadata((await params).locale, 'orgOverview');
}

export default sectionLayout(['Overview']);
