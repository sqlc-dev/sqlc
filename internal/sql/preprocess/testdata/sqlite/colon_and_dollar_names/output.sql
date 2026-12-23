SELECT id FROM users WHERE name = ?1 AND bio = ?2 AND note <> ':skip $skip';
SELECT id FROM users WHERE name = ?1 OR bio = ?1 OR note = ?1;
