import type { Metadata } from 'next';
import { getTranslations } from 'next-intl/server';
import { Link } from '@/navigation';
import { fetchOrganizationContests, fetchOrganizationName, notFoundForGuest } from '@/lib/serverFetch';
import OrganizationPageContent from './OrganizationPageContent';

// An organization with no about text and no public contest leaves guests nothing
// but a member table, which Search Console flags as a soft 404. Set here, not in
// the layout, so its blog stays indexable; a failed fetch never hides the page.
export async function generateMetadata({ params }: { params: Promise<{ id: string }> }): Promise<Metadata> {
  const { id } = await params;
  const [{ data: org }, { data: contests }] = await Promise.all([
    fetchOrganizationName(id),
    fetchOrganizationContests(id),
  ]);
  const empty = org && contests && !org.about?.trim() && !contests.data.length;
  return empty ? { robots: { index: false, follow: true } } : {};
}

export default async function OrganizationPage({
  params,
}: {
  params: Promise<{ locale: string; id: string }>;
}) {
  const { locale, id } = await params;
  // Anonymous fetches shared with generateMetadata (cache()). The
  // client refetches the viewer's own view on mount.
  const [{ data: org, missing }, { data: contests }] = await Promise.all([
    fetchOrganizationName(id),
    fetchOrganizationContests(id),
  ]);
  await notFoundForGuest(missing);

  const t = await getTranslations({ locale, namespace: 'Organization' });
  const publicContests = contests?.data ?? [];
  const dateFormat = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'Asia/Ho_Chi_Minh' });

  return (
    <OrganizationPageContent params={params} initial={org}>
      {publicContests.length > 0 && (
        <section>
          <h2 className="text-xl font-semibold mb-4">{t('publicContests')}</h2>
          <ul className="bg-card border rounded-md divide-y divide-muted/50">
            {publicContests.map(c => (
              <li key={c.key} className="px-6 py-4 flex items-center justify-between gap-4">
                <Link href={`/contest/${c.key}`} className="font-medium text-sm hover:text-primary transition-colors">
                  {c.name}
                </Link>
                <span className="text-xs text-muted-foreground whitespace-nowrap">
                  {dateFormat.format(new Date(c.start_time))}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </OrganizationPageContent>
  );
}
