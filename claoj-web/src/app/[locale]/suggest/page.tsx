import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';
import SuggestPageContent from './SuggestPageContent';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
    return { ...(await pageMetadata((await params).locale, 'suggest', '/suggest')), robots: { index: false, follow: true } };
}

export default function SuggestPage() {
    return <SuggestPageContent />;
}
