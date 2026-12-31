import { cache } from 'react';
import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { getTranslations } from 'next-intl/server';
import { ArrowLeft } from 'lucide-react';
import { UpdateEntry } from '@/components/updates/UpdateEntry';
import { pageMetadata } from '@/lib/seo';
import { fetchPublic } from '@/lib/serverFetch';
import { updateIn, type SiteUpdate } from '@/lib/updates';
import { Link } from '@/navigation';

type Props = { params: Promise<{ locale: string; id: string }> };

const fetchUpdate = cache((id: string) =>
    (/^\d+$/.test(id) ? fetchPublic<SiteUpdate>(`/updates/${id}`) : Promise.resolve({ data: null, missing: true })));

export async function generateMetadata({ params }: Props): Promise<Metadata> {
    const { locale, id } = await params;
    const { data } = await fetchUpdate(id);
    return data ? pageMetadata(locale, 'update', `/updates/${id}`, { title: updateIn(data, locale).title }) : pageMetadata(locale, 'notFound');
}

export default async function UpdatePage({ params }: Props) {
    const { locale, id } = await params;
    const { data, missing } = await fetchUpdate(id);
    if (missing) notFound();
    if (!data) throw new Error('the update could not be loaded');
    const t = await getTranslations({ locale, namespace: 'Updates' });
    return (
        <div className="mx-auto max-w-3xl space-y-4">
            <Link href="/updates" className="inline-flex min-h-10 items-center gap-2 text-sm font-medium text-primary hover:underline"><ArrowLeft size={16} aria-hidden />{t('all')}</Link>
            <UpdateEntry update={data} />
        </div>
    );
}
