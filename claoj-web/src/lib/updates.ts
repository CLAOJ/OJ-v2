import api from './api';
import type { PaginatedList } from '@/types';

/** A "What's new" entry. */
export interface SiteUpdate {
    id: number;
    title_vi: string;
    title_en: string;
    text_vi: string;
    text_en: string;
    published_at: string | null;
    created_at: string;
    updated_at: string;
}

export type SiteUpdateInput = Pick<SiteUpdate, 'title_vi' | 'title_en' | 'text_vi' | 'text_en'> & { published: boolean };

export const updatesApi = {
    list: (page: number, size: number) => api.get<PaginatedList<SiteUpdate>>(`/updates?page=${page}&page_size=${size}`).then(r => r.data),
    all: (page: number, size: number) => api.get<PaginatedList<SiteUpdate>>(`/admin/updates?page=${page}&page_size=${size}`).then(r => r.data),
    save: (id: number | null, data: SiteUpdateInput) => (id ? api.patch(`/admin/update/${id}`, data) : api.post('/admin/updates', data)),
    remove: (id: number) => api.delete(`/admin/update/${id}`),
};

export const updateIn = (u: SiteUpdate, locale: string) =>
    (locale === 'en' ? { title: u.title_en, text: u.text_en } : { title: u.title_vi, text: u.text_vi });
