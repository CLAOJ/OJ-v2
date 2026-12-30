import type { Metadata } from 'next';
import { MySuggestions } from '@/components/suggestions/MySuggestions';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
    return { ...(await pageMetadata((await params).locale, 'mySuggestions', '/suggest/mine')), robots: { index: false, follow: false } };
}

export default function MySuggestionsPage() {
    return <MySuggestions />;
}
