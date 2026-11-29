import { NextIntlClientProvider } from 'next-intl';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';
import LicensePageContent from './LicensePageContent';

const SITE_URL = process.env.SITE_URL || 'https://claoj.edu.vn';

async function fetchLicense(key: string) {
  try {
    const api = (await import('@/lib/api')).default;
    const res = await api.get(`/license/${key}`);
    return res.data as { name?: string; text?: string };
  } catch {
    return null;
  }
}

export async function generateMetadata({ params }: { params: Promise<{ locale: string; key: string }> }): Promise<Metadata> {
  const { locale, key } = await params;
  const license = await fetchLicense(key);
  if (!license) {
    return pageMetadata(locale, 'license', `/license/${key}`, { key });
  }
  const title = license.name || key;
  const description = license.text?.slice(0, 160);
  const url = `${SITE_URL}/license/${key}`;
  return {
    title,
    description,
    alternates: { canonical: url },
    openGraph: {
      title,
      description,
      type: 'website',
      locale: locale === 'vi' ? 'vi_VN' : 'en_US',
      url,
      siteName: 'CLAOJ',
    },
  };
}

export default async function LicensePage({ params }: { params: Promise<{ locale: string; key: string }> }) {
  const { locale } = await params;
  const messages = await messagesFor(locale);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <LicensePageContent params={params} />
    </NextIntlClientProvider>
  );
}