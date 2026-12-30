-- name: NullableArgs :many
SELECT
  length(bio) AS bio_length,
  instr(bio, 'a') AS bio_instr,
  printf(bio) AS bio_printf,
  format(bio) AS bio_format
FROM users;
