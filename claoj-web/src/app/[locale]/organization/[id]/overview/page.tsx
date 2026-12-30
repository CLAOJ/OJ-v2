import { redirect } from '@/navigation';

/** The overview became a part of the management page. */
export default async function OrganizationOverviewPage({ params }: { params: Promise<{ locale: string; id: string }> }) {
    const { locale, id } = await params;
    redirect({ href: `/organization/${id}/manage`, locale });
}
