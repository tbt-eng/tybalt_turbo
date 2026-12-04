-- One row per division proposal, with the names that the list, the job page
-- and the editors show. A person's name comes from their profile, or from
-- their user record when they have no profile. The caller adds WHERE and
-- ORDER BY.
SELECT
  p.id,
  p.job,
  p.division,
  p.proposer,
  p.status,
  COALESCE(p.decider, '') AS decider,
  COALESCE(p.decided, '') AS decided,
  COALESCE(p.decline_reason, '') AS decline_reason,
  p.created,
  j.number AS job_number,
  COALESCE(j.description, '') AS job_description,
  j.status AS job_status,
  COALESCE(j.manager, '') AS manager,
  COALESCE(j.alternate_manager, '') AS alternate_manager,
  d.code AS division_code,
  d.name AS division_name,
  COALESCE(
    (SELECT NULLIF(TRIM(COALESCE(given_name, '') || ' ' || COALESCE(surname, '')), '') FROM profiles WHERE uid = p.proposer LIMIT 1),
    (SELECT NULLIF(name, '') FROM users WHERE id = p.proposer),
    ''
  ) AS proposer_name,
  COALESCE(
    (SELECT NULLIF(TRIM(COALESCE(given_name, '') || ' ' || COALESCE(surname, '')), '') FROM profiles WHERE uid = p.decider LIMIT 1),
    (SELECT NULLIF(name, '') FROM users WHERE id = p.decider),
    ''
  ) AS decider_name,
  COALESCE(
    (SELECT NULLIF(TRIM(COALESCE(given_name, '') || ' ' || COALESCE(surname, '')), '') FROM profiles WHERE uid = j.manager LIMIT 1),
    (SELECT NULLIF(name, '') FROM users WHERE id = j.manager),
    ''
  ) AS manager_name,
  COALESCE(
    (SELECT NULLIF(TRIM(COALESCE(given_name, '') || ' ' || COALESCE(surname, '')), '') FROM profiles WHERE uid = j.alternate_manager LIMIT 1),
    (SELECT NULLIF(name, '') FROM users WHERE id = j.alternate_manager),
    ''
  ) AS alternate_manager_name
FROM job_division_proposals p
JOIN jobs j ON j.id = p.job
JOIN divisions d ON d.id = p.division
