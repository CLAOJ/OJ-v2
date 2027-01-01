import { redirect } from '@/navigation';

/** Importing became a choice when a problem is created; links to the old page still work. */
export default async function ImportPolygonPage({ params }: { params: Promise<{ locale: string }> }) {
    const { locale } = await params;
    redirect({ href: '/admin/problems/create?start=polygon', locale });
}
