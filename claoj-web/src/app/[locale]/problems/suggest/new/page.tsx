import { NextIntlClientProvider } from 'next-intl';
import { getLocale } from 'next-intl/server';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';
import SuggestProblemForm from '@/components/problems/SuggestProblemForm';

export async function generateMetadata(): Promise<Metadata> {
  const locale = await getLocale();
  return {
    ...(await pageMetadata(locale, 'problemSuggest', '/problems/suggest/new')),
    robots: { index: false, follow: false },
  };
}

export default async function SuggestProblemNewPage() {
  const locale = await getLocale();
  const messages = await messagesFor(locale, ["Admin.problemForm"]);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <div className="max-w-4xl mx-auto space-y-6 mt-4">
        <SuggestProblemForm />
      </div>
    </NextIntlClientProvider>
  );
}