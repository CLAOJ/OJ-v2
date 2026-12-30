'use client';

import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { PenLine } from 'lucide-react';
import api from '@/lib/api';
import { formatDate } from '@/lib/date';
import type { BlogPost, OrganizationDetail } from '@/types';
import { Link } from '@/navigation';

const SHOWN = 3;

/** The newest posts on the organization's page, and the way to all of them. */
export function OrganizationPosts({ organization, base }: { organization: OrganizationDetail; base: string }) {
    const t = useTranslations('Organization');
    const { data } = useQuery({
        queryKey: ['organization-blog', String(organization.id), SHOWN, !!organization.viewer_is_member],
        queryFn: async () => (await api.get<{ data: BlogPost[]; total: number }>(`/blogs?organization=${organization.id}&page_size=${SHOWN}`)).data,
    });
    const posts = data?.data ?? [];
    // An empty section helps only who can fill it, or was told that they may not.
    const why = organization.viewer_is_member && organization.viewer_post_reason === 'banned';
    if (!data || (posts.length === 0 && !organization.viewer_can_post)) return why ? <p className="text-sm text-muted-foreground">{t('posting.youAreBanned')}</p> : null;
    return (
        <section aria-labelledby="posts" className="space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 id="posts" className="text-xl font-semibold">{t('posts')}</h2>
                {organization.viewer_can_post && (
                    <Link href={`${base}/blog/new`} className="inline-flex min-h-10 items-center gap-2 rounded-md border bg-card px-3 text-sm font-medium hover:bg-muted"><PenLine size={16} aria-hidden />{t('newBlogPost')}</Link>
                )}
            </div>
            {posts.length === 0 ? <p className="rounded-md border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">{t('noPosts')}</p> : (
                <ul className="divide-y rounded-md border bg-card">
                    {posts.map(p => (
                        <li key={p.id} className="relative px-4 py-3 transition-colors hover:bg-muted/40">
                            <Link href={`/post/${p.id}-${p.slug}`} className="font-medium [overflow-wrap:anywhere] after:absolute after:inset-0 after:content-['']">{p.title}</Link>
                            <p className="text-sm text-muted-foreground">{p.authors.map(a => a.username).join(', ')} · {formatDate(p.publish_on)}</p>
                        </li>
                    ))}
                </ul>
            )}
            {(data.total ?? 0) > SHOWN && <Link href={`${base}/blog`} className="inline-flex min-h-10 items-center text-sm font-medium text-primary hover:underline">{t('allPosts', { count: data.total })}</Link>}
            {why && <p className="text-sm text-muted-foreground">{t('posting.youAreBanned')}</p>}
        </section>
    );
}
