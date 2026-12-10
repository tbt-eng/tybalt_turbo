-- People who may receive the submissions of a blocked manager: active,
-- holding tapr, not blocked themselves, and not the manager.
SELECT p.uid AS id, p.given_name AS given_name, p.surname AS surname
FROM profiles p
JOIN admin_profiles ap ON ap.uid = p.uid
WHERE ap.active = 1
  AND COALESCE(p.do_not_accept_submissions, 0) = 0
  AND p.uid != {:uid}
  AND EXISTS (
    SELECT 1
    FROM user_claims uc
    JOIN claims c ON c.id = uc.cid
    WHERE uc.uid = p.uid AND c.name = 'tapr'
  )
ORDER BY p.surname, p.given_name, p.uid
