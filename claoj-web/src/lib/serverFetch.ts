import { cookies } from 'next/headers';
import { notFound } from 'next/navigation';
import { cache } from 'react';
import api from '@/lib/api';
import { parseLeadingId } from '@/utils/route';
import type { OrganizationContestRow, OrganizationDetail, PaginatedList } from '@/types';

/** data is the API body; missing is true only when the API answered 404. */
export type Fetched<T> = { data: T | null; missing: boolean };

// Anonymous SSR fetch for a public page. Any failure other than a 404 (outage,
// 5xx, timeout) must leave missing false: a 404 here would deindex a real page.
// The timeout bounds TTFB when the API hangs; the client then fetches as before.
export async function fetchPublic<T>(path: string): Promise<Fetched<T>> {
  try {
    const res = await api.get(path, { timeout: 5000 });
    return { data: res.data, missing: false };
  } catch (error) {
    const status = (error as { response?: { status?: number } })?.response?.status;
    return { data: null, missing: status === 404 };
  }
}

// Only a guest gets a 404 for a page the anonymous fetch cannot see: a signed-in
// member may still be allowed (org-private content) and refetches on the client.
export async function notFoundForGuest(missing: boolean): Promise<void> {
  if (!missing) return;
  const jar = await cookies();
  if (jar.has('access_token') || jar.has('refresh_token')) return;
  notFound();
}

// Names for page titles. cache(): nested layouts (an organization and its blog)
// share one call per request. The route segment is "<id>-<slug>"; the API takes the id.
export const fetchOrganizationName = cache((id: string) =>
  fetchPublic<OrganizationDetail>(`/organization/${parseLeadingId(id)}`),
);
// Past contests the anonymous viewer may see (public ones only), shared by the
// organization page's metadata (noindex check) and its server-rendered list.
export const fetchOrganizationContests = cache((id: string) =>
  fetchPublic<PaginatedList<OrganizationContestRow>>(
    `/organization/${parseLeadingId(id)}/contests?page=1&page_size=50`,
  ),
);
export const fetchContestName = cache((key: string) =>
  fetchPublic<{ name: string }>(`/contest/${key}`),
);