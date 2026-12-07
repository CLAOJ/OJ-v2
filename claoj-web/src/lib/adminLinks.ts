// Where an entity link inside the admin panel goes: its admin page, never the
// public one. Users and organizations are edited in a modal on their list page,
// so they land on that list filtered to the one entity.
// Public pages stay reachable through the explicit "view on site" buttons.
const q = encodeURIComponent;

export const adminHref = {
    user: (username: string) => `/admin/users?search=${q(username)}`,
    submission: (id: number | string) => `/admin/submissions/${id}`,
    problem: (code: string) => `/admin/problems/${q(code)}/edit`,
    contest: (key: string) => `/admin/contests/${q(key)}/edit`,
    organization: (name: string) => `/admin/organizations?search=${q(name)}`,
};
