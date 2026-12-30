import type { Metadata } from 'next';
import { sectionLayout } from '@/components/providers/ScopedIntl';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({ params }: { params: Promise<{ locale: string; id: string }> }): Promise<Metadata> {
    return pageMetadata((await params).locale, 'orgManage');
}

// Suggest: the form for the right to create problems. Overview: what waits.
export default sectionLayout(['Suggest', 'Overview']);
