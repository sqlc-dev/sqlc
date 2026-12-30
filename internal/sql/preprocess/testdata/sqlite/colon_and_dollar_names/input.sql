SELECT id FROM users WHERE name = :name AND bio = $bio AND note <> ':skip $skip';
SELECT id FROM users WHERE name = :name OR bio = @name OR note = $name;
