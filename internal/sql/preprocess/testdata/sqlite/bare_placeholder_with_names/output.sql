SELECT id FROM users WHERE name = ? AND bio = ?;
SELECT id FROM users WHERE name = ? OR bio = ? OR id = ?;
SELECT id FROM users WHERE id IN (/*SLICE:ids*/?) AND name = ? AND bio = ?;
