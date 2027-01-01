CREATE PROCEDURE create_todo(p_task text, OUT p_id int)
LANGUAGE plpgsql AS $$
BEGIN
    p_id := 1;
END;
$$;
