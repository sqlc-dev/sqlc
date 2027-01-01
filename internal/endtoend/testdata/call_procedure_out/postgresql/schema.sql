CREATE TABLE todos (id serial PRIMARY KEY, task text);

CREATE PROCEDURE create_todo(IN p_task text, OUT p_id int)
LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO todos (task) VALUES (p_task) RETURNING id INTO p_id;
END;
$$;

-- An overload told apart by the number of its parameters.
CREATE PROCEDURE create_todo(p_task text, INOUT p_count bigint, OUT p_tags text[], p_note text DEFAULT 'none')
LANGUAGE plpgsql AS $$
BEGIN
    p_count := p_count + 1;
    p_tags := ARRAY[p_task, p_note];
END;
$$;

CREATE PROCEDURE add_tags(p_ids int[], VARIADIC p_tags text[])
LANGUAGE plpgsql AS $$
BEGIN
END;
$$;

CREATE PROCEDURE unnamed_out(OUT int, OUT text)
LANGUAGE plpgsql AS $$
BEGIN
    $1 := 1;
END;
$$;

CREATE SCHEMA app;

CREATE PROCEDURE app.create_todo(p_task text, OUT p_done boolean)
LANGUAGE plpgsql AS $$
BEGIN
    p_done := true;
END;
$$;
