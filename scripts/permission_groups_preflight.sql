-- Before the release in which permissions of languages, licences, problem types
-- and problem groups take effect: who is not a superuser and holds one of them,
-- so gains what it says. Reads only. "enters admin area" 0 means that it has no
-- effect until that person gets admin area access.
SELECT au.username,
       au.is_staff AS `enters admin area`,
       GROUP_CONCAT(DISTINCT held.codename ORDER BY held.codename SEPARATOR ', ') AS gains,
       GROUP_CONCAT(DISTINCT held.via ORDER BY held.via SEPARATOR ', ') AS `from`
FROM auth_user au
JOIN (
    SELECT ug.user_id, p.codename, g.name AS via
    FROM auth_user_groups ug
    JOIN auth_group g ON g.id = ug.group_id
    JOIN auth_group_permissions gp ON gp.group_id = ug.group_id
    JOIN auth_permission p ON p.id = gp.permission_id
    UNION ALL
    SELECT up.user_id, p.codename, '(direct)'
    FROM auth_user_user_permissions up
    JOIN auth_permission p ON p.id = up.permission_id
) held ON held.user_id = au.id
WHERE au.is_active = 1 AND au.is_superuser = 0
  AND held.codename IN (
    'add_language',
    'add_license', 'change_license', 'delete_license',
    'add_problemtype', 'change_problemtype', 'delete_problemtype',
    'add_problemgroup', 'change_problemgroup', 'delete_problemgroup'
  )
GROUP BY au.id, au.username, au.is_staff
ORDER BY au.is_staff DESC, au.username;

-- The other way round: staff who can read the list of pages (flat pages) in the
-- admin area today and will not any more, because it now needs a permission.
-- Give them Pages "View" if they need it.
SELECT au.username AS `loses the list of pages`
FROM auth_user au
WHERE au.is_active = 1 AND au.is_staff = 1 AND au.is_superuser = 0
  AND NOT EXISTS (
    SELECT 1 FROM auth_permission p
    JOIN django_content_type ct ON ct.id = p.content_type_id AND ct.app_label = 'flatpages'
    WHERE p.codename IN ('view_flatpage', 'change_flatpage')
      AND (EXISTS (SELECT 1 FROM auth_user_user_permissions up WHERE up.user_id = au.id AND up.permission_id = p.id)
        OR EXISTS (SELECT 1 FROM auth_user_groups ug JOIN auth_group_permissions gp ON gp.group_id = ug.group_id
                   WHERE ug.user_id = au.id AND gp.permission_id = p.id))
  )
ORDER BY au.username;
