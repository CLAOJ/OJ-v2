import { useQuery, type QueryClient } from '@tanstack/react-query';
import { adminGroupsApi } from '@/lib/adminApi';

/*
 * The only places that read permission groups and permissions. A query key has
 * one shape for the whole site: two pages that stored different ones under the
 * same key made each other's lists empty.
 */

/** Permission groups, the highest first. */
export function useAdminGroups(enabled = true) {
    return useQuery({
        queryKey: ['admin-groups'],
        queryFn: async () => (await adminGroupsApi.list()).data.data,
        enabled,
    });
}

/** All permissions, and the rows of the picker in order. */
export function useAdminPermissions(enabled = true) {
    return useQuery({
        queryKey: ['admin-permissions'],
        queryFn: async () => {
            const { data, objects } = (await adminGroupsApi.permissions()).data;
            return { permissions: data, objects: objects ?? [] };
        },
        enabled,
    });
}

/** After a change of groups, members or their access. */
export function invalidateAccess(queryClient: QueryClient) {
    for (const key of ['admin-groups', 'admin-group', 'admin-group-members', 'admin-users', 'admin-user-detail', 'name-styles']) {
        queryClient.invalidateQueries({ queryKey: [key] });
    }
}
