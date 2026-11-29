import { cookies } from 'next/headers';
import { notFound } from 'next/navigation';
import api from '@/lib/api';

/** data is the API body; missing is true only when the API answered 404. */
export type Fetched<T> = { data: T | null; missing: boolean };

// Anonymous SSR fetch for a public page. Any failure other than a 404 (outage,
// 5xx) must leave missing false: a 404 here would deindex a real page.
export async function fetchPublic<T>(path: string): Promise<Fetched<T>> {
  try {
    const res = await api.get(path);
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