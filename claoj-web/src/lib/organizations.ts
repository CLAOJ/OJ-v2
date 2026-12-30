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
    join_requests: { organization: PendingOrganization & { /** False once it became private. */ reachable?: boolean }; sent_at: string }[];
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

/** The settings "Private group" and "Do not accept requests to join" (claoj/api/v2/organization_privacy.go). */
export interface OrganizationPrivacy {
    is_private: boolean;
    /** This and the next two are the organization's own values, also while it is private. */
    requests_paused: boolean;
    is_open: boolean;
    is_unlisted: boolean;
    /** Requests to join that nobody decided or ignored. */
    waiting: number;
    /** What turning is_private on would show to members only. */
    closing: { problems: { code: string; name: string }[]; contests: { key: string; name: string }[]; virtual_runs: number; confirm: string };
    /** The contests for which it cannot be turned on yet. */
    blocked: { key: string; name: string; start_time: string; end_time: string; running: boolean }[];
    /** How many turning it off would open again. */
    reopening: { problems: number; contests: number };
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
    privacy: async (id: number) => (await api.get<OrganizationPrivacy>(at(id, '/privacy'))).data,
    setPrivacy: async (id: number, change: { is_private?: boolean; requests_paused?: boolean; confirm?: string }) => (await api.patch<OrganizationPrivacy>(at(id, '/privacy'), change)).data,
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

type Failure = { response?: { status?: number; data?: { code?: string } } } | null | undefined;

export const errorCode = (error: unknown) => (error as Failure)?.response?.data?.code;

/** The server knows no such thing, or does not tell this reader of it. */
export const isUnknown = (error: unknown) => (error as Failure)?.response?.status === 404;

/** Why the server refused, in the reader's language where the code is known. */
export function organizationError(error: unknown, t: Translate, fallback: string): string {
    const code = errorCode(error);
    return code && t.has(`errors.${code}`) ? t(`errors.${code}`) : fallback;
}
