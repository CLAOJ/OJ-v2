import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';
import OrganizationRequestContent from './OrganizationRequestContent';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
    return { ...(await pageMetadata((await params).locale, 'suggestOrganization', '/suggest/organization')), robots: { index: false, follow: true } };
}

export default function OrganizationRequestPage() {
    return <OrganizationRequestContent />;
}
