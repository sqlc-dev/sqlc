CREATE FUNCTION split(a int, OUT hi int, OUT lo int) AS $$ SELECT a / 10, a % 10 $$ LANGUAGE sql;
