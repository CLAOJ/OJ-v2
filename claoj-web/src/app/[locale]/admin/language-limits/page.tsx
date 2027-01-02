import { redirect } from '@/navigation';

/** Own limits of a language belong to their problem now; links to the old page still work. */
export default async function LanguageLimitsPage({ params, searchParams }: {
    params: Promise<{ locale: string }>;
    searchParams: Promise<{ problem?: string }>;
}) {
    const { locale } = await params;
    const { problem } = await searchParams;
    redirect({ href: problem ? `/admin/problems/${encodeURIComponent(problem)}/edit?part=settings` : '/admin/problems', locale });
}
