// Picker sources for the organization create pages. The admin search helpers
// hit staff-only endpoints, so a permitted non-staff org admin gets these
// instead: the org's own problem list (member-gated) and the public user list.
import api from '@/lib/api';
import type { EntityOption } from '@/components/admin/EntityPicker';
import type { AdminLicense } from '@/types';

const LIMIT = 20;

/** Problems of one organization, for the org contest form's problem picker. */
export function searchOrganizationProblems(orgId: number) {
    return async (term: string): Promise<EntityOption[]> => {
        const res = await api.get(`/organization/${orgId}/problems`, {
            params: { search: term, page_size: LIMIT },
        });
        const rows = res.data.data as { id: number; code: string; name: string }[];
        return rows.map(p => ({ id: p.id, label: p.code, detail: p.name }));
    };
}

/**
 * Public problems, for the lesson editor. Sent without cookies: the list shows
 * a signed-in setter private problems too, and a lesson cannot publish those.
 */
export async function searchPublicProblems(term: string): Promise<EntityOption[]> {
    const res = await api.get('/problems', {
        params: { search: term, page_size: LIMIT },
        // Only the fetch adapter can leave same-origin cookies out.
        adapter: 'fetch',
        withCredentials: false,
    });
    const rows = res.data.data as { id: number; code: string; name: string }[];
    return rows.map(p => ({ id: p.id, label: p.code, detail: p.name }));
}

/** What a contest of an organization may have: its own problems first, then public ones. */
export function searchOrganizationContestProblems(orgId: number) {
    const own = searchOrganizationProblems(orgId);
    return async (term: string): Promise<EntityOption[]> => {
        const [ofOrganization, ofSite] = await Promise.all([own(term), searchPublicProblems(term)]);
        return [...ofOrganization, ...ofSite.filter(p => !ofOrganization.some(o => o.id === p.id))];
    };
}

/** Problems the user may see, for the exam editor: it takes hidden ones too, and is open to non-staff. */
export async function searchVisibleProblems(term: string): Promise<EntityOption[]> {
    const res = await api.get('/problems', { params: { search: term, page_size: LIMIT } });
    const rows = res.data.data as { id: number; code: string; name: string }[];
    return rows.map(p => ({ id: p.id, label: p.code, detail: p.name }));
}

/** Public user list search (excludes unlisted profiles), for staff pickers. */
export async function searchPublicUsers(term: string): Promise<EntityOption[]> {
    const res = await api.get('/users', {
        params: { search: term, page_size: LIMIT },
    });
    const rows = res.data.data as { id: number; username: string }[];
    return rows.map(u => ({ id: u.id, label: u.username }));
}

/** Public license metadata for the shared problem form's license select. */
export async function fetchPublicLicenses(): Promise<{ data: AdminLicense[] }> {
    const res = await api.get('/licenses');
    return res.data;
}
/** Public organization list search, for non-staff contest editors' access pickers. */
export async function searchPublicOrganizations(term: string): Promise<EntityOption[]> {
    const res = await api.get('/organizations', {
        params: { search: term, page_size: LIMIT },
    });
    const rows = res.data.data as { id: number; name: string; short_name: string }[];
    return rows.map(o => ({ id: o.id, label: o.short_name || o.name, detail: o.name }));
}

/** One organization as the pickers show it. */
export async function organizationOf(id: number): Promise<{ id: number; name: string; short_name: string }> {
    const { name } = (await api.get(`/organization/${id}`)).data;
    return { id, name, short_name: name };
}
