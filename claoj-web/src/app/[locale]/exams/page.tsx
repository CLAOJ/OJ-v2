import { NextIntlClientProvider } from 'next-intl';
import type { Metadata } from 'next';
import { buildListQuery, readListParams } from '@/lib/listQuery';
import { messagesFor } from '@/i18n/scope';
import { EXAM_FILTERS, type ExamList } from '@/lib/exams';
import { fetchPublic } from '@/lib/serverFetch';
import { pageMetadata } from '@/lib/seo';
import ExamsPageContent from './ExamsPageContent';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
    return pageMetadata((await params).locale, 'exams', '/exams');
}

// Rendered as a guest sees it, so nginx can share the page (v2.conf). The client
// reads the list again for a signed-in visitor.
export default async function ExamsPage({ params, searchParams }: {
    params: Promise<{ locale: string }>;
    searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
    const { locale } = await params;
    const address = new URLSearchParams();
    for (const [k, v] of Object.entries(await searchParams)) if (typeof v === 'string') address.set(k, v);
    const { page, filters } = readListParams(address, EXAM_FILTERS);
    const query = buildListQuery(page, filters);
    const [messages, { data }] = await Promise.all([messagesFor(locale), fetchPublic<ExamList>(`/exams${query}`)]);

    return (
        <NextIntlClientProvider locale={locale} messages={messages}>
            <ExamsPageContent initial={data} initialQuery={query} />
        </NextIntlClientProvider>
    );
}
