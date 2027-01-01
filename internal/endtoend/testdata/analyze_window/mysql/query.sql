-- name: Ranks :many
SELECT row_number() OVER w AS row_num, rank() OVER w AS rnk, dense_rank() OVER w AS dense, ntile(4) OVER w AS quartile, percent_rank() OVER w AS pct, cume_dist() OVER w AS cume FROM worker WINDOW w AS (PARTITION BY n ORDER BY id);

-- name: Neighbors :many
SELECT lag(url) OVER w AS prev, lead(started_at, 1) OVER w AS next, first_value(url) OVER w AS first_url, last_value(url) OVER w AS last_url, nth_value(url, 2) OVER w AS second_url FROM worker WINDOW w AS (ORDER BY id);

-- name: Counts :many
SELECT count(*) OVER () AS total, count(id) OVER (PARTITION BY n) AS bucket, max(url) OVER (ORDER BY id ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING) AS recent FROM worker;
