CREATE OR REPLACE PROCEDURE create_topic(
    topic_name TEXT, topic_type TEXT, OUT topic_id INTEGER DEFAULT NULL
    )
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO topics(name, type) VALUES (topic_name, topic_type);
    SELECT id INTO topic_id FROM topics WHERE name = topic_name AND type = topic_type;
END;
$$;

CREATE OR REPLACE PROCEDURE update_topic(
    topic_id INTEGER, topic_name TEXT, topic_type TEXT
    )
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE topics SET name = topic_name, type = topic_type WHERE id = topic_id;
END; 
$$;


CREATE OR REPLACE PROCEDURE delete_topic(
    topic_id INTEGER
    )
LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM topics WHERE id = topic_id;
END;

CREATE OR REPLACE PROCEDURE get_topic(
    topic_id INTEGER, OUT topic_name TEXT, OUT topic_type TEXT
    )
LANGUAGE plpgsql
AS $$
BEGIN
    SELECT name, type INTO topic_name, topic_type FROM topics WHERE id = topic_id;
END;
$$;

CREATE OR REPLACE PROCEDURE get_all_topics(
    OUT topic_id INTEGER, OUT topic_name TEXT, OUT topic_type TEXT
    )
LANGUAGE plpgsql
AS $$
BEGIN
    FOR topic_id, topic_name, topic_type IN SELECT id, name, type FROM topics LOOP
        RETURN NEXT;
    END LOOP;
END;
$$;

CREATE OR REPLACE PROCEDURE is_topic_exist(
    topic_id INTEGER, OUT exists BOOLEAN
    )
LANGUAGE plpgsql
AS $$
BEGIN
    SELECT EXISTS(SELECT 1 FROM topics WHERE id = topic_id) INTO exists;
END;
$$;