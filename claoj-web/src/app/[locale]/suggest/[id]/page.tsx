import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';
import SuggestionPageContent from './SuggestionPageContent';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
    return { ...(await pageMetadata((await params).locale, 'suggestion')), robots: { index: false, follow: false } };
}

export default async function SuggestionPage({ params }: { params: Promise<{ id: string }> }) {
    return <SuggestionPageContent id={(await params).id} />;
}
