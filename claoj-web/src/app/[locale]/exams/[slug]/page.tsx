import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import type { Metadata } from 'next';
import { permanentRedirect } from 'next/navigation';
import { messagesFor } from '@/i18n/scope';
import type { ExamDetail } from '@/lib/exams';
import { fetchPublic, notFoundForGuest } from '@/lib/serverFetch';
import { pageMetadata } from '@/lib/seo';
import ExamPageContent from './ExamPageContent';

type Props = { params: Promise<{ locale: string; slug: string }> };

// cache(): generateMetadata and the page share one backend call per request.
const fetchExam = cache(async (slug: string) => {
    const exam = await fetchPublic<ExamDetail>(`/exam/${encodeURIComponent(slug)}`);
    await notFoundForGuest(exam.missing);
    // The API answers a former address with the exam at its present one.
    if (exam.data && exam.data.slug !== slug) permanentRedirect(`/exams/${exam.data.slug}`);
    return exam.data;
});

export async function generateMetadata({ params }: Props): Promise<Metadata> {
    const { locale, slug } = await params;
    const exam = await fetchExam(slug);
    const meta = await pageMetadata(locale, 'exam', `/exams/${slug}`, { name: exam?.name ?? slug, count: exam?.problem_count ?? 0 });
    // Nothing of the exam in the server HTML (hidden from guests, or the API failed): keep it out of the index.
    return exam ? meta : { ...meta, robots: { index: false, follow: true } };
}

export default async function ExamPage({ params }: Props) {
    const { locale, slug } = await params;
    const [messages, exam] = await Promise.all([messagesFor(locale), fetchExam(slug)]);
    return (
        <NextIntlClientProvider locale={locale} messages={messages}>
            <ExamPageContent slug={slug} initial={exam} />
        </NextIntlClientProvider>
    );
}
