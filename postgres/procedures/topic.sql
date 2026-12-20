CREATE OR REPLACE PROCEDURE create_topic(
    topic_name TEXT, topic_type TEXT
    )
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO topics(name, type) VALUES (topic_name, topic_type);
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