-- name: ColdCities :many
SELECT city
FROM weather
GROUP BY city
HAVING max(temp_lo) < ?;

-- name: TemperaturesByCityCount :many
SELECT temp_lo
FROM weather
GROUP BY temp_lo
HAVING COUNT(city) >= sqlc.arg(min_count)
   AND sqlc.narg(max_count) > COUNT(DISTINCT city);
