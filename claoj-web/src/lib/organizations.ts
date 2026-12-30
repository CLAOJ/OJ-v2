import api from '@/lib/api';
import type { SuggestionRow } from '@/lib/suggestions';

export type OrganizationRole = 'admin' | 'deputy' | 'member';

/** An organization of the signed-in person (GET /user/me). */
export interface OwnOrganization {
    id: number;
    name: string;
    slug: string;
    role: OrganizationRole;
    can_post: boolean;
}

// The JSON of claoj/api/v2/organization_people.go, organization_posting.go and organization_dissolve.go.
export interface Invitation {
    id: number;
    username: string;
    invited_by: string;
    state: 'waiting' | 'accepted' | 'declined' | 'withdrawn' | 'expired';
    sent_at: string;
    expires_at: string;
    answered_at: string | null;
}

export interface PendingOrganization {
    id: number;
    name: string;
    slug: string;
}

/** What is under way between the reader and organizations (claoj/api/v2/organization_pending.go). */
export interface Pending {
    invitations: { organization: PendingOrganization; invited_by: string; sent_at: string; expires_at: string }[];
    /** To create an organization, or for the right of one to create problems. */
    requests: SuggestionRow[];
    join_requests: { organization: PendingOrganization; sent_at: string }[];
    /** Requests that are over. */
    earlier: SuggestionRow[];
}

export const PENDING_KEY = ['pending-organizations'];

export interface InviteResult {
    invited: string[];
    /** They had asked to join, so they are members now. */
    joined: string[];
    refused: { username: string; code: string }[];
}

export interface Posting {
    members_post: boolean;
    banned: string[];
}

export interface Loss {
    name: string;
    problems: number;
    contests: number;
    members: number;
    posts: number;
    running: number;
    last_admin: boolean;
}

export interface Dissolved {
    id: number;
    name: string;
    dissolved_by: string;
    dissolved_at: string;
    erase_at: string;
    erasing: boolean;
}

const at = (id: number | string, rest: string) => `/organization/${id}${rest}`;

export const organizationApi = {
    setRole: (id: number, username: string, role: OrganizationRole) => api.put(at(id, '/role'), { username, role }),
    invitations: async (id: number) => (await api.get<{ data: Invitation[] }>(at(id, '/invitations'))).data.data,
    invite: async (id: number, usernames: string[]) => (await api.post<InviteResult>(at(id, '/invitations'), { usernames })).data,
    withdrawInvitation: (id: number, invitation: number) => api.delete(at(id, `/invitation/${invitation}`)),
    pending: async () => (await api.get<Pending>('/me/organizations/pending')).data,
    answer: (id: number, accept: boolean) => api.post(at(id, '/invitation'), { accept }),
    withdrawRequest: (id: number) => api.delete(at(id, '/request')),
    posting: async (id: number) => (await api.get<Posting>(at(id, '/posting'))).data,
    setPosting: async (id: number, change: { members_post?: boolean; ban?: string[]; unban?: string[] }) => (await api.patch<Posting>(at(id, '/posting'), change)).data,
    loss: async (id: number) => (await api.get<Loss>(at(id, '/dissolve'))).data,
    dissolve: (id: number, name: string) => api.post(at(id, '/dissolve'), { name }),
    dissolved: async () => (await api.get<{ data: Dissolved[] }>('/admin/organizations/dissolved')).data.data,
    restore: async (id: number) => (await api.post<{ without_admin?: boolean }>(`/admin/organization/${id}/restore`)).data,
};

/** How many people one call may invite. */
export const MAX_INVITED = 50;

/** Usernames typed or pasted in any separation, each once. */
export const usernamesIn = (text: string) => [...new Set(text.split(/[\s,;]+/).map(n => n.replace(/^@/, '')).filter(Boolean))];

type Translate = { (key: string): string; has(key: string): boolean };

/** Why the server refused, in the reader's language where the code is known. */
export function organizationError(error: unknown, t: Translate, fallback: string): string {
    const code = (error as { response?: { data?: { code?: string } } })?.response?.data?.code;
    return code && t.has(`errors.${code}`) ? t(`errors.${code}`) : fallback;
}
