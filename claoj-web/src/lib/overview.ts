import api from '@/lib/api';

// The JSON of claoj/api/v2/overview.go. Kinds the viewer may not handle are left out.
export interface OverviewItem {
    title: string;
    sender: string;
    since: string;
    link: string;
}

export interface OverviewGroup {
    kind: string;
    count: number;
    items: OverviewItem[];
    link: string;
}

export interface Trend {
    now: number;
    before: number;
}

export interface Trends {
    days: number;
    submissions: Trend;
    active: Trend;
}

export interface AdminOverview {
    waiting: OverviewGroup[];
    reminders?: OverviewGroup[];
    trends?: Trends;
    failed_notices?: { kind: string; title: string; link: string; error: string; created_at: string }[];
}

export interface OrganizationOverview {
    name: string;
    /** What the viewer may create in it. */
    rights: { problems: boolean; contests: boolean };
    trends: Trends;
    waiting: OverviewGroup[];
}

export const overviewApi = {
    admin: async (days: number) => (await api.get<AdminOverview>(`/admin/overview?days=${days}`)).data,
    organization: async (id: number, days: number) => (await api.get<OrganizationOverview>(`/organization/${id}/overview?days=${days}`)).data,
};

/** Whole percent against the period before; null when there was nothing to compare with. */
export const change = ({ now, before }: Trend): number | null => (before === 0 ? (now === 0 ? 0 : null) : Math.round(((now - before) * 100) / before));
