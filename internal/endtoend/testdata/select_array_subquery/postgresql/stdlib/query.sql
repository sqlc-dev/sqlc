-- name: ListSingerAlbums :many
SELECT
  id,
  ARRAY(
	SELECT album_id
	FROM albums
	WHERE albums.singer_id = singers.id
  )
FROM singers;

-- name: ListSingerAlbumsWithAlias :many
SELECT
  id,
  ARRAY(
	SELECT album_id
	FROM albums
	WHERE albums.singer_id = singers.id
  ) AS titles
FROM singers;
