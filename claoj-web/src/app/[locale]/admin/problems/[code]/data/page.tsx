import { redirect } from '@/navigation';

/** The test data became a part of the problem; links to the old page still work. */
export default async function ProblemDataPage({ params, searchParams }: {
    params: Promise<{ locale: string; code: string }>;
    searchParams: Promise<{ tab?: string }>;
}) {
    const { locale, code } = await params;
    const { tab } = await searchParams;
    redirect({ href: `/admin/problems/${code}/edit?part=${tab === 'pdf' ? 'statement' : 'tests'}`, locale });
}
